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
