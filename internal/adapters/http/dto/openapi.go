package dto

// ErrorResponse is the standard JSON body for error responses.
type ErrorResponse struct {
	Error string `json:"error"`
}

// UserListResponse is the JSON body for listing users.
type UserListResponse struct {
	Items []UserResponse `json:"items"`
}

// HealthResponse is the JSON body for GET /health.
type HealthResponse struct {
	Status string `json:"status"`
}
