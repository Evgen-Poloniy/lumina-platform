package gateway

import "net/http"

type YandexAuthGateway struct {
	client *http.Client
}

func NewYandexAuthGateway(client *http.Client) *YandexAuthGateway {
	return &YandexAuthGateway{
		client: client,
	}
}
