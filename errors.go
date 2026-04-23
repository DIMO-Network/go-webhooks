package webhooks

import (
	"fmt"
	"net/http"
)

// APIError is returned for any non-2xx response from the API.
// Body contains the raw response body for callers that need to inspect it.
type APIError struct {
	StatusCode int
	Status     string
	Method     string
	URL        string
	Body       []byte
}

func (e *APIError) Error() string {
	if len(e.Body) == 0 {
		return fmt.Sprintf("webhooks: %s %s: %s", e.Method, e.URL, e.Status)
	}
	return fmt.Sprintf("webhooks: %s %s: %s: %s", e.Method, e.URL, e.Status, e.Body)
}

// IsNotFound reports whether err is an APIError with status 404.
func IsNotFound(err error) bool {
	if ae, ok := err.(*APIError); ok {
		return ae.StatusCode == http.StatusNotFound
	}
	return false
}

// IsUnauthorized reports whether err is an APIError with status 401.
func IsUnauthorized(err error) bool {
	if ae, ok := err.(*APIError); ok {
		return ae.StatusCode == http.StatusUnauthorized
	}
	return false
}
