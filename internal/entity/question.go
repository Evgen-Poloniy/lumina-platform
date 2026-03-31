package entity

// Question represents a user prompt sent to the LLM API
// swagger:model Question
type Question struct {
	Question string `json:"question" binding:"required"`
}
