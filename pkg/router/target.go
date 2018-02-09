package router

import "net/url"

// Target represents a backend upstream destination endpoint.
// Struct fields are ordered from largest byte size to smallest for optimal memory alignment.
type Target struct {
	URL     *url.URL
	RawURL  string
	Weight  int64
	Healthy bool
}

// NewTarget constructs a new Target given a valid URL string.
// Usage example: target, err := NewTarget("http://127.0.0.1:8080", 1)
func NewTarget(rawURL string, weight int64) (*Target, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	return &Target{
		URL:     parsed,
		RawURL:  rawURL,
		Weight:  weight,
		Healthy: true,
	}, nil
}
