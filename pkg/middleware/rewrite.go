package middleware

import (
	"net/http"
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

// PathRewriter modifies request URL paths by stripping or replacing prefixes.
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

// Middleware returns an HTTP handler modifying the request URL path.
func (pr *PathRewriter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if pr.stripPrefix != "" && len(path) >= len(pr.stripPrefix) && path[:len(pr.stripPrefix)] == pr.stripPrefix {
			path = path[len(pr.stripPrefix):]
			if len(path) == 0 || path[0] != '/' {
				path = "/" + path
			}
		}
		if pr.addPrefix != "" {
			path = pr.addPrefix + path
		}
		r.URL.Path = path
		next.ServeHTTP(w, r)
	})
}
