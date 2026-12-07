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
