package middleware

// SuccessResponse represents a successful API response
// @Description Standard success response structure
type SuccessResponse struct {
	Status  int    `json:"status" example:"200"`
	Message string `json:"message" example:"Operation completed successfully"`
	Data    any    `json:"data,omitempty"`
}
