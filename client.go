package hashi

import (
	"net/http",
	"net/url"
)

type Client struct {
	baseUrl  *url.URL 
	httpClient *http.Client  
	tenant string 
	database string 
}

