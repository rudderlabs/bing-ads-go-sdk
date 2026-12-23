package bingads

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// maxBodyInError caps how much of an undecoded response body APIError.Error includes.
const maxBodyInError = 2048

// APIError describes a failed REST bulk API request.
type APIError struct {
	Operation  string
	StatusCode int
	TrackingID string
	Errors     ErrorsType
	Body       string
}

func (e *APIError) Error() string {
	message := e.Errors.Error()
	if strings.TrimSpace(message) == "" {
		message = e.Body
		if len(message) > maxBodyInError {
			cut := maxBodyInError
			for cut > 0 && !utf8.RuneStart(message[cut]) {
				cut-- // don't split a multi-byte character
			}
			message = message[:cut]
		}
		if message == "" {
			message = "empty response body"
		}
	}
	if e.TrackingID != "" {
		return fmt.Sprintf("%s: HTTP %d (tracking ID %s): %s", e.Operation, e.StatusCode, e.TrackingID, message)
	}
	return fmt.Sprintf("%s: HTTP %d: %s", e.Operation, e.StatusCode, message)
}

type baseError struct {
	code    string
	origErr error
}

func (b baseError) Error() string {
	return b.origErr.Error()
}

func (b baseError) String() string {
	return b.Error()
}

func (b baseError) Code() string {
	return b.code
}

func (b baseError) OrigErr() error {
	return b.origErr
}

type AdApiError struct {
	Code      int64
	Details   string
	ErrorCode string
	Message   string
}

type OperationError struct {
	Code      int64  `json:"Code"`
	Details   string `json:"Details"`
	ErrorCode string `json:"ErrorCode"`
	Message   string `json:"Message"`
}

type ErrorsType struct {
	TrackingId      string
	AdApiErrors     []AdApiError
	OperationErrors []OperationError
}

func (f *ErrorsType) Error() string {
	errors := []string{}
	for _, e := range f.AdApiErrors {
		errors = append(errors, e.Message)
	}

	for _, e := range f.OperationErrors {
		errors = append(errors, e.Message)
	}
	return strings.Join(errors, "\n")
}
