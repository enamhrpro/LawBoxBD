package proxy

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"go.uber.org/zap"
)

// transport is shared across all proxies for connection pooling.
var sharedTransport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	MaxIdleConns:          200,
	MaxIdleConnsPerHost:   20,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
}

func New(targetURL string, log *zap.Logger) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("proxy: parse url %q: %w", targetURL, err)
	}

	p := &httputil.ReverseProxy{
		Director:       director(target),
		ModifyResponse: modifyResponse,
		ErrorHandler:   errorHandler(log, targetURL),
		Transport:      sharedTransport,
	}
	return p, nil
}

// director rewrites each request to point at the upstream and injects gateway headers.
func director(target *url.URL) func(*http.Request) {
	return func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host

		// Resolve real client IP (supports load-balancer chains).
		clientIP := req.Header.Get("X-Real-IP")
		if clientIP == "" {
			clientIP, _, _ = net.SplitHostPort(req.RemoteAddr)
		}
		// Append to existing X-Forwarded-For chain.
		if prior := req.Header.Get("X-Forwarded-For"); prior != "" {
			clientIP = prior + ", " + clientIP
		}
		req.Header.Set("X-Forwarded-For", clientIP)
		req.Header.Set("X-Real-IP", clientIP)
		req.Header.Set("X-Forwarded-Proto", scheme(req))
		req.Header.Set("X-Gateway", "LawBox-Gateway/1.0")

		// Remove hop-by-hop headers that must not be forwarded.
		for _, h := range hopByHop {
			req.Header.Del(h)
		}
	}
}

// modifyResponse adds the request-ID to the response so clients can correlate logs.
func modifyResponse(resp *http.Response) error {
	reqID := resp.Request.Header.Get("X-Request-ID")
	if reqID != "" {
		resp.Header.Set("X-Request-ID", reqID)
	}
	return nil
}

func errorHandler(log *zap.Logger, upstreamURL string) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		log.Error("upstream error",
			zap.String("upstream", upstreamURL),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("request_id", r.Header.Get("X-Request-ID")),
			zap.Error(err),
		)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":      "upstream service unavailable",
			"request_id": r.Header.Get("X-Request-ID"),
		})
	}
}

func scheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return proto
	}
	return "http"
}

var hopByHop = []string{
	"Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization",
	"Te", "Trailers", "Transfer-Encoding", "Upgrade",
}
