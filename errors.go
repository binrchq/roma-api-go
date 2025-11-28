package roma_api_go

import "fmt"

// APIError represents an error returned by the API
type APIError struct {
	Code    int
	Message string
	URI     string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api error: code=%d msg=%s uri=%s", e.Code, e.Message, e.URI)
}

// IsAPIError checks if an error is an APIError
func IsAPIError(err error) bool {
	_, ok := err.(*APIError)
	return ok
}

// AsAPIError converts an error to APIError if possible
func AsAPIError(err error) (*APIError, bool) {
	apiErr, ok := err.(*APIError)
	return apiErr, ok
}

