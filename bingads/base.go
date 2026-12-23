package bingads

//go:generate mockgen -destination=../mocks/bingads.go -package=mock_bulkservice github.com/rudderlabs/bing-ads-go-sdk/bingads BulkServiceI

import (
	"net/http"

	"golang.org/x/oauth2"
)

var (
	AuthEndpoint  = "https://login.microsoftonline.com/common/oauth2/v2.0/authorize"
	TokenEndpoint = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
)

type Session struct {
	AccountId      string
	CustomerId     string
	DeveloperToken string
	HTTPClient     HttpClient
	TokenSource    oauth2.TokenSource
}

type HttpClient interface {
	Do(*http.Request) (*http.Response, error)
}

type BulkServiceI interface {
	GetBulkUploadUrl() (*GetBulkUploadUrlResponse, error)
	GetBulkUploadStatus(requestId string) (*GetBulkUploadStatusResponse, error)
	UploadBulkFile(url, filename string) (*UploadBulkFileResponse, error)
}
