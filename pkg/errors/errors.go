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
	ErrMissingAPIKey         = errors.New("missing API key")
	ErrInvalidAPIKey         = errors.New("invalid API key")
	ErrQueryCode             = errors.New("query parameter 'code' is required")
	ErrQueryState            = errors.New("query parameter 'state' is required")
	ErrFailedToExchangeToken = errors.New("failed to exchange token")
	ErrFailedToRefreshToken  = errors.New("failed to refresh token")
	ErrStateMismatch         = errors.New("state mismatch")
	ErrMissingAuthHeader     = errors.New("authorization header is required")
	ErrWrongAuthHeaderFormat = errors.New("authorization header format must be Bearer")
	ErrInvalidToken          = errors.New("invalid token")
	ErrInvalidTokenClaims    = errors.New("invalid token claims")
	ErrForbidden             = errors.New("access forbidden")
)

// Rate limit errors
var ErrRateLimitInternal = errors.New("rate limit error")
var ErrRateLimit = errors.New("rate limit exceeded")

// Cache errors
var ErrCacheMiss = errors.New("cache does not contain required value")
