package handler

// HTTPError represents a standard error response format for the API.
type HTTPError struct {
	Message string `json:"error" example:"An error message"`
}
