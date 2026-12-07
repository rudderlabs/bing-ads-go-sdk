package bingads

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

const defaultRESTBaseURL = "https://bulk.api.bingads.microsoft.com"

// BulkService calls the Bing Ads Bulk API over REST. Session.TokenSource (OAuth) is required.
type BulkService struct {
	Session     *Session
	restBaseURL string
}

type BulkServiceOption func(*BulkService)

// WithRESTBaseURL overrides the REST host, for example the sandbox or a test server.
func WithRESTBaseURL(u string) BulkServiceOption {
	return func(b *BulkService) { b.restBaseURL = u }
}

func NewBulkService(session *Session, opts ...BulkServiceOption) *BulkService {
	b := &BulkService{
		Session:     session,
		restBaseURL: defaultRESTBaseURL,
	}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

func (c *BulkService) transport() *restBulkTransport {
	return &restBulkTransport{session: c.Session, baseURL: c.restBaseURL}
}

type GetBulkUploadUrlRequest struct {
	AccountId    int64  `json:"AccountId"`
	ResponseMode string `json:"ResponseMode"`
}

type GetBulkUploadUrlResponse struct {
	UploadUrl string `json:"UploadUrl"`
	RequestId string `json:"RequestId"`
}

type GetBulkUploadStatusRequest struct {
	RequestId string `json:"RequestId"`
}

type GetBulkUploadStatusResponse struct {
	PercentComplete int64  `json:"PercentComplete"`
	RequestStatus   string `json:"RequestStatus"`
	ResultFileUrl   string `json:"ResultFileUrl"`
	// ProcessingErrors is the response's Errors: problems found while processing the uploaded file.
	ProcessingErrors []OperationError `json:"Errors"`
}

// GetBulkUploadUrl gets the URL and request ID for a bulk upload.
func (c *BulkService) GetBulkUploadUrl() (*GetBulkUploadUrlResponse, error) {
	accountID, _ := strconv.ParseInt(c.Session.AccountId, 10, 64)
	response, err := c.transport().getBulkUploadURL(accountID, "ErrorsOnly")
	if err != nil {
		return nil, err
	}
	if response.RequestId == "" || response.UploadUrl == "" {
		return nil, fmt.Errorf("unable to get bulk upload url, check your credentials")
	}
	return response, nil
}

// GetBulkUploadStatus gets the current status of a bulk upload.
func (c *BulkService) GetBulkUploadStatus(requestId string) (*GetBulkUploadStatusResponse, error) {
	return c.transport().getBulkUploadStatus(requestId)
}

type UploadBulkFileResponse struct {
	TrackingId string `json:"TrackingId"`
	RequestId  string `json:"RequestId"`
}

func (c *BulkService) UploadBulkFile(url, filename string) (*UploadBulkFileResponse, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	part1, err := writer.CreateFormFile("", filepath.Base(filename))
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(part1, file)
	if err != nil {
		return nil, err
	}

	if err = writer.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", url, payload)
	if err != nil {
		return nil, err
	}

	token, err := c.Session.TokenSource.Token()
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("AuthenticationToken", token.AccessToken)
	req.Header.Add("DeveloperToken", c.Session.DeveloperToken)
	req.Header.Add("CustomerId", c.Session.CustomerId)
	req.Header.Add("AccountId", c.Session.AccountId)

	resp, err := c.Session.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var uploadBulkFileResponse UploadBulkFileResponse

	if err = json.Unmarshal(body, &uploadBulkFileResponse); err != nil {
		return nil, err
	}

	if uploadBulkFileResponse.RequestId == "" || uploadBulkFileResponse.TrackingId == "" {
		return nil, fmt.Errorf("unable to upload bulk file, check your credentials")
	}
	return &uploadBulkFileResponse, nil
}
