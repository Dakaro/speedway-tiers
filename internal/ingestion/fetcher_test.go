package ingestion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetcher_Fetch(t *testing.T) {
	t.Run("returns body on 200 OK and sends expected headers", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get("User-Agent"); got != "speedway-stats-test/1.0" {
				t.Errorf("unexpected User-Agent: got %q", got)
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<html><body>ok</body></html>"))
		}))
		defer srv.Close()

		f := NewFetcher(2*time.Second, "speedway-stats-test/1.0", 1024)
		body, err := f.Fetch(context.Background(), srv.URL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(body) != "<html><body>ok</body></html>" {
			t.Errorf("unexpected body: got %q", string(body))
		}
	})

	t.Run("returns error on non-200 status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()

		f := NewFetcher(2*time.Second, "test-agent", 1024)
		_, err := f.Fetch(context.Background(), srv.URL)
		if err == nil {
			t.Fatal("expected error for 404 status, got nil")
		}
	})

	t.Run("respects maxBytes limit", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("abcdefghij"))
		}))
		defer srv.Close()

		f := NewFetcher(2*time.Second, "test-agent", 4)
		body, err := f.Fetch(context.Background(), srv.URL)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(body) != "abcd" {
			t.Errorf("expected truncated body 'abcd', got %q", string(body))
		}
	})

	t.Run("returns error when context times out", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(150 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("slow"))
		}))
		defer srv.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()

		f := NewFetcher(2*time.Second, "test-agent", 1024)
		_, err := f.Fetch(ctx, srv.URL)
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}
		if !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Errorf("expected deadline exceeded error, got: %v", err)
		}
	})
}