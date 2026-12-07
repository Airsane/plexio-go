package stremio

import (
	"testing"

	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/plex"
)

func TestStreamsAddsPlexTVLinkOncePerItem(t *testing.T) {
	m := plex.Media{GUID: "plex://movie/abc", Key: "/library/metadata/1", Media: []plex.MediaPart{
		{VideoResolution: "1080", Part: []plex.Part{{Key: "/library/parts/1/a.mkv", File: "/a.mkv"}}},
		{VideoResolution: "720", Part: []plex.Part{{Key: "/library/parts/2/b.mkv", File: "/b.mkv"}}},
	}}
	c := config.AddonConfig{AccessToken: "t", StreamingURL: "http://plex.test", ServerName: "Home", IncludePlexTV: true}
	external := 0
	for _, s := range Streams(m, c) {
		if s.ExternalURL != "" {
			external++
		}
	}
	if external != 1 {
		t.Fatalf("plex.tv links = %d, want 1", external)
	}
}
