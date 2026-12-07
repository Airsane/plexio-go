package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/Airsane/plexio-go/internal/cache"
	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/plex"
	"github.com/Airsane/plexio-go/internal/stremio"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

type API struct {
	Plex     *plex.Client
	Cache    cache.Cache
	Settings config.Settings
	Logger   *slog.Logger
	ready    atomic.Bool
}

func New(p *plex.Client, c cache.Cache, s config.Settings, l *slog.Logger) *API {
	a := &API{Plex: p, Cache: c, Settings: s, Logger: l}
	a.ready.Store(true)
	return a
}
func (a *API) Handler(static string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			writeJSON(w, 200, map[string]string{"status": "ok"})
			return
		}
		if r.URL.Path == "/readyz" {
			if a.ready.Load() {
				writeJSON(w, 200, map[string]string{"status": "ready"})
			} else {
				writeJSON(w, 503, map[string]string{"status": "not_ready"})
			}
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
		w.Header().Set("Access-Control-Allow-Headers", "*")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/test-connection") {
			a.testConnection(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "manifest.json") {
			a.manifest(w, r)
			return
		}
		if strings.Contains(r.URL.Path, "/catalog/") {
			a.catalog(w, r)
			return
		}
		if strings.Contains(r.URL.Path, "/meta/") {
			a.meta(w, r)
			return
		}
		if strings.Contains(r.URL.Path, "/stream/") {
			a.stream(w, r)
			return
		}
		if static != "" {
			file := filepath.Join(static, filepath.Clean(r.URL.Path))
			if r.URL.Path == "/" || file == static+string(os.PathSeparator)+"." {
				file = filepath.Join(static, "index.html")
			}
			if info, err := os.Stat(file); err == nil && !info.IsDir() {
				http.ServeFile(w, r, file)
				return
			}
			http.ServeFile(w, r, filepath.Join(static, "index.html"))
			return
		}
		http.NotFound(w, r)
	})
}
func (a *API) testConnection(w http.ResponseWriter, r *http.Request) {
	err := a.Plex.Check(r.Context(), r.URL.Query().Get("url"), r.URL.Query().Get("token"))
	if err != nil {
		writeError(w, 502, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"success": true})
}
func (a *API) manifest(w http.ResponseWriter, r *http.Request) {
	cfg, installation, ok := a.configFromPath(r.URL.Path)
	if !ok {
		if r.URL.Path != "/manifest.json" {
			writeError(w, http.StatusBadRequest, errors.New("invalid configuration"))
			return
		}
		writeJSON(w, 200, stremio.Manifest{ID: "com.stremio.plexio", Version: "0.2.0", Description: "Play movies and series from plex.tv.", Name: "Plexio", Resources: []any{"stream", "catalog", map[string]any{"name": "meta", "types": []string{"movie", "series"}, "idPrefixes": []string{"plexio"}}}, Types: []string{"movie", "series"}, Catalogs: []stremio.CatalogManifest{}, IDPrefixes: []string{"tt", "plexio"}, BehaviorHints: map[string]any{"configurable": true, "configurationRequired": true}, ContactEmail: "support@plexio.stream"})
		return
	}
	catalogs := []stremio.CatalogManifest{}
	for _, s := range cfg.Sections {
		catalogs = append(catalogs, stremio.CatalogManifest{ID: s.Key, Name: s.Title + " | " + cfg.ServerName, Type: map[string]string{"show": "series", "movie": "movie"}[s.Type], Extra: []map[string]any{{"name": "skip", "isRequired": false}, {"name": "search", "isRequired": false}, {"name": "sort", "options": []string{"Title", "Title (desc)", "Year", "Year (desc)", "Randomly"}}}})
	}
	writeJSON(w, 200, stremio.Manifest{ID: "com.stremio.plexio", Version: "0.2.0", Description: "Play movies and series from plex.tv. Your installation ID: " + installation, Name: "Plexio (" + cfg.ServerName + ")", Resources: []any{"stream", "catalog", map[string]any{"name": "meta", "types": []string{"movie", "series"}, "idPrefixes": []string{"plexio"}}}, Types: []string{"movie", "series"}, Catalogs: catalogs, IDPrefixes: []string{"tt", "plexio"}, BehaviorHints: map[string]any{"configurable": true, "configurationRequired": false}, ContactEmail: "support@plexio.stream"})
}
func (a *API) catalog(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 {
		writeError(w, 400, errors.New("invalid catalog path"))
		return
	}
	cfg, _, ok := a.configFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, errors.New("invalid configuration"))
		return
	}
	extra := ""
	if len(parts) > 5 {
		extra = strings.Join(parts[5:], "/")
	}
	params, err := config.ParseCatalogExtra(extra)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	sectionID := strings.TrimSuffix(parts[4], ".json")
	items, err := a.Plex.SectionMedia(r.Context(), cfg.DiscoveryURL, cfg.AccessToken, sectionID, params.Search, params.Sort, params.Skip)
	if err != nil {
		a.plexError(w, err)
		return
	}
	metas := make([]stremio.MetaPreview, 0, len(items))
	for _, m := range items {
		metas = append(metas, stremio.Preview(m, cfg))
	}
	writeJSON(w, 200, stremio.Catalog{Metas: metas})
}
func (a *API) meta(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 {
		writeError(w, 400, errors.New("invalid meta path"))
		return
	}
	cfg, _, ok := a.configFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, errors.New("invalid configuration"))
		return
	}
	id := strings.TrimSuffix(strings.Join(parts[4:], "/"), ".json")
	guid := id
	if strings.HasPrefix(id, "plexio:") {
		var err error
		guid, err = stremio.IDToGUID(id)
		if err != nil {
			writeError(w, 404, err)
			return
		}
	} else if strings.HasPrefix(id, "tt") {
		mediaType := "movie"
		if parts[3] == "series" {
			mediaType = "show"
		}
		var err error
		guid, err = a.Plex.MatchIMDB(r.Context(), id, mediaType, cfg.AccessToken)
		if err != nil {
			a.plexError(w, err)
			return
		}
		if guid == "" {
			writeError(w, 404, errors.New("media not found"))
			return
		}
	} else {
		writeError(w, 404, errors.New("invalid media id"))
		return
	}
	items, err := a.Plex.MediaByGUID(r.Context(), cfg.DiscoveryURL, cfg.AccessToken, guid, true)
	if err != nil {
		a.plexError(w, err)
		return
	}
	if len(items) == 0 {
		writeError(w, 404, errors.New("media not found"))
		return
	}
	meta := stremio.MetaFor(items[0], cfg)
	if parts[3] == "series" {
		episodes, e := a.Plex.Episodes(r.Context(), cfg.DiscoveryURL, cfg.AccessToken, items[0].Key)
		if e != nil {
			a.plexError(w, e)
			return
		}
		meta.Videos = stremio.Videos(episodes, cfg)
	}
	writeJSON(w, 200, stremio.MetaResponse{Meta: meta})
}
func (a *API) stream(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 {
		writeError(w, 400, errors.New("invalid stream path"))
		return
	}
	cfg, _, ok := a.configFromPath(r.URL.Path)
	if !ok {
		writeError(w, 400, errors.New("invalid configuration"))
		return
	}
	id := strings.TrimSuffix(strings.Join(parts[4:], "/"), ".json")
	guid := id
	if strings.HasPrefix(id, "plexio:") {
		var e error
		guid, e = stremio.IDToGUID(id)
		if e != nil {
			writeJSON(w, 200, stremio.StreamsResponse{})
			return
		}
	} else if strings.HasPrefix(id, "tt") {
		mediaType := "movie"
		if parts[3] == "series" {
			mediaType = "show"
		}
		cached, hit, _ := a.Cache.Get(r.Context(), id)
		if hit {
			guid = cached
		} else {
			match, e := a.Plex.MatchIMDB(r.Context(), id, mediaType, cfg.AccessToken)
			if e != nil {
				a.plexError(w, e)
				return
			}
			if match == "" {
				writeJSON(w, 200, stremio.StreamsResponse{})
				return
			}
			guid = match
			_ = a.Cache.Set(r.Context(), id, guid)
		}
	}
	items, err := a.Plex.MediaByGUID(r.Context(), cfg.DiscoveryURL, cfg.AccessToken, guid, false)
	if err != nil {
		a.plexError(w, err)
		return
	}
	out := stremio.StreamsResponse{Streams: []stremio.Stream{}}
	for _, m := range items {
		out.Streams = append(out.Streams, stremio.Streams(m, cfg)...)
	}
	writeJSON(w, 200, out)
}
func (a *API) configFromPath(raw string) (config.AddonConfig, string, bool) {
	parts := strings.Split(strings.Trim(raw, "/"), "/")
	if len(parts) < 3 {
		return config.AddonConfig{}, "", false
	}
	installation := parts[0]
	cfg, err := config.DecodeAddonConfig(parts[1])
	return cfg, installation, err == nil
}
func (a *API) plexError(w http.ResponseWriter, err error) {
	a.Logger.Error("plex request failed", "error", err)
	if errors.Is(err, plex.ErrTimeout) {
		writeError(w, 504, errors.New("plex timeout"))
		return
	}
	writeError(w, 502, errors.New("plex server unavailable"))
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, err error) {
	code := "bad_request"
	if status == 404 {
		code = "not_found"
	}
	if status >= 500 {
		code = "upstream_error"
	}
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": err.Error()}})
}
