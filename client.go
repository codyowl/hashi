package hashi

import (
	"errors"
	"net/http"
	"net/url"
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	tenant     string
	database   string
}

// function for main entry
func NewClient(chromaURL string) (*Client, error) {
	baseURL, err := url.Parse(chromaURL)

	if err != nil {
		return nil, err
	}

	// checkinf the baseURL url
	if baseURL.Scheme != "http" && baseURL.Scheme != "https" {
		err := errors.New("Error in your chroma url")
		return nil, err
	}

	// checking for empty host
	if baseURL.Host == "" {
		err := errors.New("invalid Chroma host")
		return nil, err
	}

	return &Client{
		baseURL:    baseURL,
		httpClient: http.DefaultClient,
		tenant:     "default_tenant",
		database:   "default_database",
	}, nil
}
