package pkce

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// GenerateVerifier creates a random string using ONLY spec-compliant characters(The "Secret Word")
func GenerateVerifier() (string, error) {
	// Create a 43-byte random seed
	b := make([]byte, 43)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	// Encode to Base64 Raw URL (no padding)
	// This creates a verifier that is guaranteed to be URL-safe and spec-compliant
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GenerateChallenge creates the SHA256 hash of the verifier (The "Locked Envelope")
func GenerateChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}
