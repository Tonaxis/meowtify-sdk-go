package meowtify

import "fmt"

// APIError is returned when the Meowtify API responds with a non-2xx status.
//
// Body contains the decoded JSON response body when the API returned JSON, a
// string for non-JSON responses, or nil for empty responses.
type APIError struct {
	Status int
	Body   any
	Msg    string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}

	return fmt.Sprintf("meowtify API request failed with status %d", e.Status)
}
