package stremio

import (
	"strings"
	"testing"

	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/plex"
)

func TestGUIDRoundTrip(t *testing.T) {
	in := "com.plexapp.agents.imdb://tt123?lang=en"
	out, err := IDToGUID(GUIDToID(in))
	if err != nil || out != in {
		t.Fatalf("round trip = %q, %v", out, err)
	}
}

func TestStreamsIncludeRequestedLowerQuality(t *testing.T) {
	m := plex.Media{GUID: "plex://movie/1", Title: "Movie", Media: []plex.MediaPart{{Width: 1920, VideoResolution: "1080p", Part: []plex.Part{{File: "movie.mkv", Key: "/library/parts/1"}}}}}
	c := config.AddonConfig{AccessToken: "token", StreamingURL: "http://plex", ServerName: "Home", IncludeTranscodeDown: true, TranscodeDownQualities: []string{"720p"}}
	streams := Streams(m, c)
	if len(streams) != 2 || !strings.Contains(streams[1].URL, "videoResolution=1280x720") {
		t.Fatalf("streams=%#v", streams)
	}
}
