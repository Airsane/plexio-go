package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"github.com/Airsane/plexio-go/internal/cache"
	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/plex"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testAPI() *API {
	return New(plex.NewClient(time.Second, ""), cache.NewMemory(time.Hour), config.Settings{}, slog.Default())
}
func TestHealthz(t *testing.T) {
	r := httptest.NewRecorder()
	testAPI().Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if r.Code != 200 || !strings.Contains(r.Body.String(), "ok") {
		t.Fatalf("health=%d %s", r.Code, r.Body.String())
	}
}
func TestManifestWithoutConfigRequiresConfiguration(t *testing.T) {
	r := httptest.NewRecorder()
	testAPI().Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/manifest.json", nil))
	if r.Code != 200 || !strings.Contains(r.Body.String(), "configurationRequired") {
		t.Fatalf("manifest=%d %s", r.Code, r.Body.String())
	}
}
func TestInvalidConfiguredManifestIsRejected(t *testing.T) {
	r := httptest.NewRecorder()
	testAPI().Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/install/not-base64/manifest.json", nil))
	if r.Code != 400 {
		t.Fatalf("manifest=%d", r.Code)
	}
}

func TestMetaResolvesIMDBSeriesIDAndReturnsEpisodes(t *testing.T) {
	api := testAPI()
	api.Plex.HTTP.Transport = fixtureTransport{}
	cfg := config.AddonConfig{AccessToken: "token", DiscoveryURL: "http://plex.test", StreamingURL: "http://plex.test", ServerName: "Home", Sections: []config.PlexSection{{Key: "2", Title: "Seriály", Type: "show"}}}
	raw, _ := json.Marshal(cfg)
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	r := httptest.NewRecorder()
	api.Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/install/"+encoded+"/meta/series/tt1234567.json", nil))
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), "Výměna manželek") || !strings.Contains(r.Body.String(), "1. díl") {
		t.Fatalf("meta=%d %s", r.Code, r.Body.String())
	}
}

type fixtureTransport struct{}

func (fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := `{"MediaContainer":{"Metadata":[]}}`
	switch r.URL.Path {
	case "/library/metadata/matches":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://show/1","ratingKey":"1"}]}}`
	case "/library/all":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://show/1","type":"show","title":"Výměna manželek","ratingKey":"1","key":"/library/metadata/1/children"}]}}`
	case "/library/metadata/1":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://show/1","type":"show","title":"Výměna manželek","ratingKey":"1","key":"/library/metadata/1/children"}]}}`
	case "/library/metadata/1/allLeaves":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://episode/1","type":"episode","title":"1. díl","key":"/library/metadata/2","index":1,"parentIndex":1}]}}`
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func TestStreamResolvesIMDBEpisodeID(t *testing.T) {
	api := testAPI()
	api.Plex.HTTP.Transport = episodeTransport{}
	cfg := config.AddonConfig{AccessToken: "token", DiscoveryURL: "http://plex.test", StreamingURL: "http://plex.test", ServerName: "Home", Sections: []config.PlexSection{{Key: "2", Title: "Seriály", Type: "show"}}}
	raw, _ := json.Marshal(cfg)
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	r := httptest.NewRecorder()
	api.Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/install/"+encoded+"/stream/series/tt1234567:1:2.json", nil))
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), "/library/parts/12/file.mkv") || strings.Contains(r.Body.String(), "/library/parts/11/") {
		t.Fatalf("stream=%d %s", r.Code, r.Body.String())
	}
}

type episodeTransport struct{}

func (episodeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := `{"MediaContainer":{"Metadata":[]}}`
	switch r.URL.Path {
	case "/library/metadata/matches":
		if r.URL.Query().Get("title") == "imdb-tt1234567" {
			body = `{"MediaContainer":{"Metadata":[{"guid":"plex://show/1"}]}}`
		}
	case "/library/all":
		switch r.URL.Query().Get("guid") {
		case "plex://show/1":
			body = `{"MediaContainer":{"Metadata":[{"guid":"plex://show/1","type":"show","ratingKey":"1"}]}}`
		case "plex://episode/2":
			body = `{"MediaContainer":{"Metadata":[{"guid":"plex://episode/2","type":"episode","ratingKey":"12"}]}}`
		}
	case "/library/metadata/1":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://show/1","type":"show","title":"Výměna manželek","ratingKey":"1","key":"/library/metadata/1/children"}]}}`
	case "/library/metadata/1/allLeaves":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://episode/1","type":"episode","ratingKey":"11","index":1,"parentIndex":1},{"guid":"plex://episode/2","type":"episode","ratingKey":"12","index":2,"parentIndex":1}]}}`
	case "/library/metadata/12":
		body = `{"MediaContainer":{"Metadata":[{"guid":"plex://episode/2","type":"episode","key":"/library/metadata/12","ratingKey":"12","Media":[{"videoResolution":"1080","Part":[{"key":"/library/parts/12/file.mkv","file":"/data/s01e02.mkv"}]}]}]}}`
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func TestStreamCachesIMDBEpisodeLookup(t *testing.T) {
	api := testAPI()
	leaves := 0
	api.Plex.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/library/metadata/1/allLeaves" {
			leaves++
		}
		return episodeTransport{}.RoundTrip(r)
	})
	cfg := config.AddonConfig{AccessToken: "token", DiscoveryURL: "http://plex.test", StreamingURL: "http://plex.test", ServerName: "Home"}
	raw, _ := json.Marshal(cfg)
	path := "/install/" + base64.RawURLEncoding.EncodeToString(raw) + "/stream/series/tt1234567:1:2.json"
	for i := 0; i < 2; i++ {
		r := httptest.NewRecorder()
		api.Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
		if !strings.Contains(r.Body.String(), "/library/parts/12/file.mkv") {
			t.Fatalf("request %d: %s", i, r.Body.String())
		}
	}
	if leaves != 1 {
		t.Fatalf("allLeaves fetched %d times, want 1", leaves)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestManifestAcceptsURLSafeConfigWithNonASCII(t *testing.T) {
	// An "o" before a Czech letter (e.g. "oř") can encode to "/" in standard base64, splitting the path.
	var raw []byte
	for i := 0; i < 16 && raw == nil; i++ {
		cfg := config.AddonConfig{AccessToken: "token", DiscoveryURL: "http://plex.test", StreamingURL: "http://plex.test", ServerName: "Holík " + strings.Repeat(" ", i) + "oř", Sections: []config.PlexSection{{Key: "2", Title: "Seriály", Type: "show"}}}
		b, _ := json.Marshal(cfg)
		if strings.Contains(base64.StdEncoding.EncodeToString(b), "/") {
			raw = b
		}
	}
	if raw == nil {
		t.Fatal("no fixture produces a slash in standard base64")
	}
	r := httptest.NewRecorder()
	testAPI().Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/install/"+base64.RawURLEncoding.EncodeToString(raw)+"/manifest.json", nil))
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), "Holík") {
		t.Fatalf("url-safe manifest=%d %s", r.Code, r.Body.String())
	}
	r = httptest.NewRecorder()
	testAPI().Handler("").ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/install/"+base64.StdEncoding.EncodeToString(raw)+"/manifest.json", nil))
	if r.Code == http.StatusOK {
		t.Fatalf("standard base64 with a slash unexpectedly worked; the frontend change would be unnecessary")
	}
}
