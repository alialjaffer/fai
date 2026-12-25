package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDownloadFileRejectsOversizedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", maxDownloadBytes+1)))
	}))
	defer server.Close()

	client := NewWithBaseURL("secret", server.URL)
	got, err := client.DownloadFile(context.Background(), "voice.oga")
	if err == nil {
		t.Fatalf("got %d bytes and no error, want an error for a body over %d bytes", len(got), maxDownloadBytes)
	}
}
