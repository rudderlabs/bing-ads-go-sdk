package bingads

import "testing"

func TestNewBulkService(t *testing.T) {
	session := &Session{}
	if got := NewBulkService(session).transport(); got.session != session || got.baseURL != defaultRESTBaseURL {
		t.Fatalf("unexpected default transport: %+v", got)
	}
	if got := NewBulkService(session, WithRESTBaseURL("https://example.test")).transport(); got.baseURL != "https://example.test" {
		t.Fatalf("unexpected REST base URL: %s", got.baseURL)
	}
}
