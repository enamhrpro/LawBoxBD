package llm

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"
)

// RoutingStrategy determines how the router selects a provider.
type RoutingStrategy string

const (
	StrategyPrimary  RoutingStrategy = "primary"   // always use primary
	StrategyCost     RoutingStrategy = "cost"       // cheapest capable model
	StrategyFallback RoutingStrategy = "fallback"   // primary with automatic fallback
)

// Router manages multiple LLM providers and routes requests intelligently.
type Router struct {
	providers map[Provider]LLMClient
	primary   Provider
	strategy  RoutingStrategy
	log       *zap.Logger
}

func NewRouter(primary Provider, strategy RoutingStrategy, log *zap.Logger) *Router {
	return &Router{
		providers: map[Provider]LLMClient{},
		primary:   primary,
		strategy:  strategy,
		log:       log,
	}
}

func (r *Router) Register(client LLMClient) {
	r.providers[client.Provider()] = client
	r.log.Info("LLM provider registered", zap.String("provider", string(client.Provider())))
}

// Complete routes the request to the appropriate provider.
func (r *Router) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	provider := r.selectProvider(req)

	client, ok := r.providers[provider]
	if !ok {
		// Fallback to primary
		client, ok = r.providers[r.primary]
		if !ok {
			return nil, fmt.Errorf("no LLM providers registered")
		}
		provider = r.primary
	}

	r.log.Debug("routing LLM request",
		zap.String("provider", string(provider)),
		zap.String("model", req.Model),
	)

	resp, err := client.Complete(ctx, req)
	if err != nil {
		r.log.Error("LLM request failed", zap.String("provider", string(provider)), zap.Error(err))

		// Automatic fallback: try next available provider
		if r.strategy == StrategyFallback {
			for p, c := range r.providers {
				if p == provider {
					continue
				}
				r.log.Warn("falling back to provider", zap.String("provider", string(p)))
				resp, err = c.Complete(ctx, req)
				if err == nil {
					return resp, nil
				}
			}
		}
		return nil, fmt.Errorf("all providers failed: %w", err)
	}

	return resp, nil
}

// selectProvider chooses the best provider for this request.
func (r *Router) selectProvider(req *CompletionRequest) Provider {
	// Explicit provider in model string: "gemini:gemini-1.5-pro"
	if strings.Contains(req.Model, ":") {
		parts := strings.SplitN(req.Model, ":", 2)
		p := Provider(parts[0])
		req.Model = parts[1]
		if _, ok := r.providers[p]; ok {
			return p
		}
	}

	switch r.strategy {
	case StrategyCost:
		// Route to cheapest provider that has a registered client
		for _, p := range []Provider{ProviderGemini, ProviderOpenAI, ProviderClaude} {
			if _, ok := r.providers[p]; ok {
				return p
			}
		}
	}

	return r.primary
}

// Providers returns a list of registered provider names.
func (r *Router) Providers() []string {
	names := make([]string, 0, len(r.providers))
	for p := range r.providers {
		names = append(names, string(p))
	}
	return names
}
