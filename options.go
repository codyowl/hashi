package hashi

import (
	"net/http"
)

type Option func(*Client)

// for gettig tenant
func WithTenant(tenant string) Option {
	return func(client *Client) {
		client.tenant = tenant
	}
}

// for getting database
func WithDatabase(database string) Option {
	return func(client *Client) {
		client.database = database
	}
}

// for configuration client optoins
func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		client.httpClient = httpClient
	}
}
