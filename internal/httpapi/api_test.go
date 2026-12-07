package httpapi

import (
	"github.com/Airsane/plexio-go/internal/cache"
	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/plex"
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
