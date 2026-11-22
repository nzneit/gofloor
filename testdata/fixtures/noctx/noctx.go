package noctx

import "net/http"

// NewPing builds a request for the health endpoint at url.
func NewPing(url string) (*http.Request, error) {
	return http.NewRequest(http.MethodGet, url, nil)
}
