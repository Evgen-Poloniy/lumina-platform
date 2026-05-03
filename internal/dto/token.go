package dto

import "time"

// OAuth2Token represents Authentication IdP service response from OAuth v2
// swagger:model OAuth2Token
type OAuth2Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
	ExpiresIn    int64     `json:"expires_in"`
}
