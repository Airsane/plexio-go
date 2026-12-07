package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const MaxConfigBytes = 64 * 1024

type PlexSection struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"`
}
type AddonConfig struct {
	AccessToken              string        `json:"accessToken"`
	DiscoveryURL             string        `json:"discoveryUrl"`
	StreamingURL             string        `json:"streamingUrl"`
	ServerName               string        `json:"serverName"`
	Version                  string        `json:"version,omitempty"`
	Sections                 []PlexSection `json:"sections"`
	IncludeTranscodeOriginal bool          `json:"includeTranscodeOriginal"`
	IncludeTranscodeDown     bool          `json:"includeTranscodeDown"`
	TranscodeDownQualities   []string      `json:"transcodeDownQualities"`
	IncludePlexTV            bool          `json:"includePlexTv"`
}

func (c AddonConfig) Validate() error {
	if strings.TrimSpace(c.AccessToken) == "" || strings.TrimSpace(c.ServerName) == "" {
		return errors.New("accessToken and serverName are required")
	}
	for name, raw := range map[string]string{"discoveryUrl": c.DiscoveryURL, "streamingUrl": c.StreamingURL} {
		u, err := url.ParseRequestURI(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("invalid %s", name)
		}
	}
	for _, section := range c.Sections {
		if section.Key == "" || (section.Type != "movie" && section.Type != "show") {
			return errors.New("invalid section")
		}
	}
	return nil
}

func DecodeAddonConfig(encoded string) (AddonConfig, error) {
	if encoded == "" || len(encoded) > MaxConfigBytes*2 {
		return AddonConfig{}, errors.New("invalid config size")
	}
	decoders := []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.StdEncoding}
	var data []byte
	var err error
	for _, decoder := range decoders {
		data, err = decoder.DecodeString(encoded)
		if err == nil {
			break
		}
	}
	if err != nil || len(data) > MaxConfigBytes {
		return AddonConfig{}, errors.New("invalid base64 config")
	}
	var cfg AddonConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return AddonConfig{}, errors.New("invalid JSON config")
	}
	if err := cfg.Validate(); err != nil {
		return AddonConfig{}, err
	}
	return cfg, nil
}

type CatalogExtra struct {
	Search, Sort string
	Skip         int
}

var sortOptions = map[string]bool{"Title": true, "Title (desc)": true, "Year": true, "Year (desc)": true, "Release Date": true, "Release Date (desc)": true, "Critic Rating": true, "Critic Rating (desc)": true, "Audience Rating": true, "Audience Rating (desc)": true, "Rating": true, "Rating (desc)": true, "Content Rating": true, "Content Rating (desc)": true, "Duration": true, "Duration (desc)": true, "Progress": true, "Progress (desc)": true, "Plays": true, "Plays (desc)": true, "Date Added": true, "Date Added (desc)": true, "Date Viewed": true, "Date Viewed (desc)": true, "ResolutionSelected": true, "ResolutionSelected (desc)": true, "Bitrate": true, "Bitrate (desc)": true, "Randomly": true}

func ParseCatalogExtra(raw string) (CatalogExtra, error) {
	result := CatalogExtra{Sort: "Title"}
	if raw == "" {
		return result, nil
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return result, errors.New("invalid catalog extra")
	}
	result.Search = values.Get("search")
	if len(result.Search) > 200 {
		return result, errors.New("search is too long")
	}
	if value := values.Get("skip"); value != "" {
		result.Skip, err = strconv.Atoi(value)
		if err != nil || result.Skip < 0 || result.Skip > 1000000 {
			return result, errors.New("invalid skip")
		}
	}
	if value := values.Get("sort"); value != "" {
		if !sortOptions[value] {
			return result, errors.New("invalid sort")
		}
		result.Sort = value
	}
	return result, nil
}

type Settings struct {
	CORSOriginRegex                               string
	PlexTimeout                                   time.Duration
	CacheType, RedisURL, MatchingToken, StaticDir string
}

func LoadSettings() (Settings, error) {
	timeout := 20
	if raw := os.Getenv("PLEX_REQUESTS_TIMEOUT"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 300 {
			return Settings{}, errors.New("invalid PLEX_REQUESTS_TIMEOUT")
		}
		timeout = value
	}
	pattern := os.Getenv("CORS_ORIGIN_REGEX")
	if pattern == "" {
		pattern = `https?:\/\/localhost:\d+|.*plexio.stream|.*strem.io|.*stremio.com`
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return Settings{}, errors.New("invalid CORS_ORIGIN_REGEX")
	}
	cacheType := os.Getenv("CACHE_TYPE")
	if cacheType == "" {
		cacheType = "memory"
	}
	if cacheType != "memory" && cacheType != "redis" {
		return Settings{}, errors.New("invalid CACHE_TYPE")
	}
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://redis:6399/0"
	}
	return Settings{CORSOriginRegex: pattern, PlexTimeout: time.Duration(timeout) * time.Second, CacheType: cacheType, RedisURL: redisURL, MatchingToken: os.Getenv("PLEX_MATCHING_TOKEN"), StaticDir: os.Getenv("STATIC_DIR")}, nil
}
