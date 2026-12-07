package plex

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSectionMediaRequestsJSONFromPlex(t *testing.T) {
	var gotAccept string
	client := NewClient(time.Second, "")
	client.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotAccept = r.Header.Get("Accept")
		body := `{"MediaContainer":{"size":0,"Metadata":[]}}`
		if gotAccept != "application/json" {
			body = `<MediaContainer size="0"/>`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})

	if _, err := client.SectionMedia(context.Background(), "http://plex.test", "token", "2", "", "Title", 0); err != nil {
		t.Fatalf("SectionMedia() error = %v", err)
	}
	if gotAccept != "application/json" {
		t.Fatalf("Accept header = %q, want application/json", gotAccept)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRequestErrorKeepsCauseWithoutToken(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	client := NewClient(time.Second, "")
	err := client.Check(context.Background(), server.URL, "secret-token")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
	if !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("error %q does not include the TLS cause", err)
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("error %q leaks the token", err)
	}
}
