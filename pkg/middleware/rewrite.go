package middleware

import (
	"net/http"
	"path"
	"strings"
)

// HeaderModifier mutates request and response headers.
// Struct fields are ordered from largest byte size to smallest.
type HeaderModifier struct {
	reqHeadersToAdd    map[string]string
	respHeadersToAdd   map[string]string
	reqHeadersToRemove []string
}

// NewHeaderModifier constructs a new HeaderModifier instance.
func NewHeaderModifier(reqAdd, respAdd map[string]string, reqRemove []string) *HeaderModifier {
	return &HeaderModifier{
		reqHeadersToAdd:    reqAdd,
		respHeadersToAdd:   respAdd,
		reqHeadersToRemove: reqRemove,
	}
}

// Middleware returns an HTTP middleware wrapping request and response headers.
func (hm *HeaderModifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, h := range hm.reqHeadersToRemove {
			r.Header.Del(h)
		}
		for k, v := range hm.reqHeadersToAdd {
			r.Header.Set(k, v)
		}
		for k, v := range hm.respHeadersToAdd {
			w.Header().Set(k, v)
		}
		next.ServeHTTP(w, r)
	})
}

// PathRewriter modifies request URL paths by stripping or replacing prefixes with path cleansing.
// Struct fields are ordered from largest byte size to smallest.
type PathRewriter struct {
	stripPrefix string
	addPrefix   string
}

// NewPathRewriter creates a new PathRewriter instance.
func NewPathRewriter(stripPrefix, addPrefix string) *PathRewriter {
	return &PathRewriter{
		stripPrefix: stripPrefix,
		addPrefix:   addPrefix,
	}
}

// Middleware returns an HTTP handler modifying the request URL path safely.
func (pr *PathRewriter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqPath := path.Clean(r.URL.Path)
		if pr.stripPrefix != "" && strings.HasPrefix(reqPath, pr.stripPrefix) {
			reqPath = strings.TrimPrefix(reqPath, pr.stripPrefix)
			if !strings.HasPrefix(reqPath, "/") {
				reqPath = "/" + reqPath
			}
		}
		if pr.addPrefix != "" {
			reqPath = path.Join(pr.addPrefix, reqPath)
		}
		r.URL.Path = path.Clean(reqPath)
		next.ServeHTTP(w, r)
	})
}
