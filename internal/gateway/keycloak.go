package gateway

import "net/http"

type KeycloakGateway struct {
	client *http.Client
}

func NewKeyCloakGateway(client *http.Client) *KeycloakGateway {
	return &KeycloakGateway{
		client: client,
	}
}
