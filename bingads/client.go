package bingads

import (
	"os"

	"golang.org/x/oauth2"
)

var debug = os.Getenv("BING_SDK_DEBUG")

type SessionConfig struct {
	OAuth2Config   *oauth2.Config
	OAuth2Token    *oauth2.Token
	AccountId      string
	CustomerId     string
	DeveloperToken string
	HTTPClient     HttpClient
	TokenSource    oauth2.TokenSource
}

func NewSession(config SessionConfig) *Session {
	return &Session{
		AccountId:      config.AccountId,
		CustomerId:     config.CustomerId,
		DeveloperToken: config.DeveloperToken,
		HTTPClient:     config.HTTPClient,
		TokenSource:    config.TokenSource,
	}
}
