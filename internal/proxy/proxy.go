package proxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"

	"cachify/internal/cache"
)

// CachingProxy holds the necessary components for the proxy server.
type CachingProxy struct {
	OriginURL    *url.URL
	Cache        *cache.Cache
	ReverseProxy *httputil.ReverseProxy
}

// NewCachingProxy creates and configures the reverse proxy with caching logic.
func NewCachingProxy(origin string, c *cache.Cache) (*CachingProxy, error) {
	originURL, err := url.Parse(origin)
	if err != nil {
		return nil, fmt.Errorf("invalid origin URL: %w", err)
	}

	p := httputil.NewSingleHostReverseProxy(originURL)
	
	proxy := &CachingProxy{
		OriginURL: originURL,
		Cache: c,
		ReverseProxy: p,
	}
	
	// 1. Customize the Director to correctly rewrite the request destined for the origin.
	p.Director = func(req *http.Request) {
		req.URL.Scheme = originURL.Scheme
		req.URL.Host = originURL.Host
		req.Host = originURL.Host 
		// Remove any existing X-Cache header to ensure a clean request to the origin
		req.Header.Del("X-Cache") 
	}
	
	// 2. Assign the custom response handler to cache the origin response.
	p.ModifyResponse = proxy.handleProxyResponse
	
	return proxy, nil
}

// ServeHTTP implements the http.Handler interface and handles the core cache logic.
func (p *CachingProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only cache and check cache for GET requests
	if r.Method != http.MethodGet {
		w.Header().Set("X-Cache", "PASS") // Indicate request bypasses the cache
		p.ReverseProxy.ServeHTTP(w, r)
		return
	}

	key := cache.Key(r)
	
	// --- 1. Try Cache HIT ---
	if cachedData, ok := p.Cache.Get(key); ok {
		w.Header().Set("X-Cache", "HIT")
		p.writeCachedResponse(w, cachedData)
		return
	}

	// --- 2. Cache MISS, Proceed to Origin ---
	w.Header().Set("X-Cache", "MISS")
	
	// The ReverseProxy will forward the request, and our ModifyResponse hook will handle the caching.
	p.ReverseProxy.ServeHTTP(w, r)
}

// handleProxyResponse intercepts the response from the origin and caches it.
func (p *CachingProxy) handleProxyResponse(resp *http.Response) error {
	// FIX: Remove any X-Cache header set by the origin server (e.g., Cloudflare)
	// to ensure the client sees only the proxy's X-Cache: MISS/HIT/PASS status.
	resp.Header.Del("X-Cache")
	
	// Only cache successful responses (2xx)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		key := cache.Key(resp.Request)
		
		// Read the body and capture it into a buffer simultaneously
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		resp.Body.Close() // Close the original body reader
		
		// Store data in cache
		p.Cache.Set(key, cache.ResponseData{
			Headers:    resp.Header,
			Body:       bodyBytes,
			StatusCode: resp.StatusCode,
		})
		
		// IMPORTANT: Reset the response body so the ReverseProxy can send it back to the client
		// We must create a new Body reader from the bytes we just captured.
		resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	}
	
	return nil
}

// writeCachedResponse writes the cached data back to the client.
func (p *CachingProxy) writeCachedResponse(w http.ResponseWriter, data cache.ResponseData) {
	// Copy headers from cache to the client response
	for k, vv := range data.Headers {
		// Skip headers that should not be replayed or that should be set by the proxy (like Content-Length or Connection)
		if k == "Content-Length" || k == "Connection" || k == "X-Cache" {
			continue
		}
		w.Header()[k] = vv
	}
	
	// Explicitly set Content-Length for the cached body
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data.Body)))

	// Write status code and body
	w.WriteHeader(data.StatusCode)
	w.Write(data.Body)
}