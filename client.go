package hashi

import (
	"net/http"
	"net/url"
)

type Client struct {
	baseUrl  *url.URL 
	httpClient *http.Client  
	tenant string 
	database string 
}

// function for main entry 
func NewClient(chromaURL string)(*Client, error){
	baseURL, err := url.Parse(chromaURL)

	if err != nil {
		return nil, err 
	}

	return &Client{
		baseUrl: baseURL,
		httpClient: http.DefaultClient,
		tenant: "default_tenant",
		database: "default_database",
	}, nil 
}
