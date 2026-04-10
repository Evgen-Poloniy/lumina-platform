package errs

import "errors"

// Error type
type AppError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

// Authentication errors
var (
	ErrMissingAPIKey = errors.New("missing API key")
	ErrInvalidAPIKey = errors.New("invalid API key")
)

// Rate limit error
var ErrRatelimit = errors.New("rate limit exceeded")
