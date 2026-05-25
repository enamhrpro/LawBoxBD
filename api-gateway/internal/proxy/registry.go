package proxy

import (
	"net/http/httputil"
	"strings"

	"api-gateway/internal/config"

	"go.uber.org/zap"
)

// Registry maps service names to their reverse proxies and resolves
// an incoming path to the correct upstream using segment-based routing.
type Registry struct {
	proxies map[string]*httputil.ReverseProxy
}

// NewRegistry builds one ReverseProxy per upstream and validates all URLs at startup.
func NewRegistry(cfg *config.Config, log *zap.Logger) (*Registry, error) {
	defs := map[string]string{
		"auth":         cfg.Upstream.Auth,
		"chamber":      cfg.Upstream.Chamber,
		"case":         cfg.Upstream.Case,
		"billing":      cfg.Upstream.Billing,
		"document":     cfg.Upstream.Document,
		"ai":           cfg.Upstream.AIAssistant,
		"knowledge":    cfg.Upstream.Knowledge,
		"rag":          cfg.Upstream.RAG,
		"search":       cfg.Upstream.Search,
		"ocr":          cfg.Upstream.OCR,
		"workflow":     cfg.Upstream.Workflow,
		"notification": cfg.Upstream.Notification,
		"analytics":    cfg.Upstream.Analytics,
		"audit":        cfg.Upstream.Audit,
	}

	proxies := make(map[string]*httputil.ReverseProxy, len(defs))
	for name, rawURL := range defs {
		p, err := New(rawURL, log)
		if err != nil {
			return nil, err
		}
		proxies[name] = p
		log.Info("upstream registered", zap.String("service", name), zap.String("url", rawURL))
	}
	return &Registry{proxies: proxies}, nil
}

// Resolve maps an incoming request path to the correct upstream proxy.
// Returns nil when no route matches (caller should return 404).
//
// Routing table (evaluated top-to-bottom; first match wins):
//
// EXISTING (unchanged):
//	/api/v1/auth/*                        → auth-service       :8080
//	/api/v1/chambers/:id/cases/**         → case-service       :8082
//	/api/v1/chambers/:id/hearings/**      → case-service       :8082
//	/api/v1/chambers/:id/documents/**     → document-service   :8084
//	/api/v1/chambers/**                   → chamber-service    :8081
//	/api/v1/invoices/**                   → billing-service    :8083
//	/api/v1/subscriptions/**              → billing-service    :8083
//	/api/v1/webhooks/**                   → billing-service    :8083
//	/api/v1/templates/**                  → document-service   :8084
//	/api/v1/ask                           → ai-service         :8085
//	/api/v1/search/**                     → ai-service         :8085
//	/api/v1/conversations/**              → ai-service         :8085
//
// NEW (Phase 4 additions):
//	/api/v1/knowledge/**                  → knowledge-service  :8086
//	/api/v1/rag/**                        → rag-service        :8087
//	/api/v1/legal-search/**               → search-service     :8088
//	/api/v1/ocr/**                        → ocr-service        :8089
//	/api/v1/workflows/**                  → workflow-service   :8090
//	/api/v1/tasks/**                      → workflow-service   :8090
//	/api/v1/notifications/**              → notification-svc   :8091
//	/api/v1/analytics/**                  → analytics-service  :8092
//	/api/v1/audit/**                      → audit-service      :8093
func (r *Registry) Resolve(path string) *httputil.ReverseProxy {
	svc := resolveService(path)
	if svc == "" {
		return nil
	}
	return r.proxies[svc]
}

// Get returns a named proxy directly (used when the Gin route has already matched).
func (r *Registry) Get(name string) *httputil.ReverseProxy {
	return r.proxies[name]
}

// resolveService converts a URL path into a service name using segment analysis.
// It handles the chamber sub-routing ambiguity without regex.
func resolveService(path string) string {
	// Strip the /api/v1 prefix — all services are mounted there.
	const apiPrefix = "/api/v1/"
	trimmed := strings.TrimPrefix(path, "/api/v1")
	segs := splitSegs(trimmed)

	if len(segs) == 0 {
		return ""
	}

	switch segs[0] {
	case "auth", "users":
		// "users" is an alias: user profile/account management lives in auth-service.
		return "auth"

	case "chambers":
		// /api/v1/chambers                         → chamber
		// /api/v1/chambers/:id                     → chamber
		// /api/v1/chambers/:id/users/**            → chamber
		// /api/v1/chambers/:id/cases/**            → case
		// /api/v1/chambers/:id/hearings/**         → case
		// /api/v1/chambers/:id/documents/**        → document
		if len(segs) >= 3 {
			switch segs[2] {
			case "cases", "hearings":
				return "case"
			case "documents":
				return "document"
			}
		}
		return "chamber"

	case "cases", "hearings":
		return "case"

	case "invoices", "subscriptions", "webhooks", "platform", "plans":
		return "billing"

	case "documents", "templates":
		return "document"

	case "ask", "conversations":
		return "ai"

	case "search":
		// /api/v1/search → ai-service (legacy)
		// /api/v1/legal-search → search-service (new)
		return "ai"

	// ── New services (Phase 4) ──────────────────────────────────────────────
	case "knowledge":
		return "knowledge"

	case "rag":
		return "rag"

	case "legal-search":
		return "search"

	case "ocr":
		return "ocr"

	case "workflows", "tasks", "sla":
		return "workflow"

	case "notifications":
		return "notification"

	case "analytics":
		return "analytics"

	case "audit":
		return "audit"
	}

	_ = apiPrefix // suppress unused warning (kept for documentation clarity)
	return ""
}

// splitSegs splits a URL path into non-empty segments.
// "/api/v1/chambers/abc/cases" → ["chambers","abc","cases"]
// Leading /api/v1 should already be stripped before calling.
func splitSegs(path string) []string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	out := parts[:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
