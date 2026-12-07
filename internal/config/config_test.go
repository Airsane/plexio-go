package config

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestDecodeAddonConfig(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"accessToken": "token", "discoveryUrl": "http://plex", "streamingUrl": "http://plex",
		"serverName": "Home", "sections": []any{},
	})
	cfg, err := DecodeAddonConfig(base64.RawURLEncoding.EncodeToString(raw))
	if err != nil || cfg.AccessToken != "token" || cfg.ServerName != "Home" {
		t.Fatalf("DecodeAddonConfig() = %#v, %v", cfg, err)
	}
}

func TestDecodeAddonConfigRejectsBadInput(t *testing.T) {
	for _, input := range []string{"!not-base64", base64.RawStdEncoding.EncodeToString([]byte("{}"))} {
		if _, err := DecodeAddonConfig(input); err == nil {
			t.Errorf("DecodeAddonConfig(%q) accepted invalid input", input)
		}
	}
}

func TestParseCatalogExtra(t *testing.T) {
	got, err := ParseCatalogExtra("search=Star%20Wars&skip=20&sort=Year%20(desc)")
	if err != nil || got.Search != "Star Wars" || got.Skip != 20 || got.Sort != "Year (desc)" {
		t.Fatalf("ParseCatalogExtra() = %#v, %v", got, err)
	}
	if _, err := ParseCatalogExtra("skip=-1"); err == nil {
		t.Fatal("negative skip accepted")
	}
}
