package plex

import (
	"encoding/json"
	"testing"
)

func TestMediaAcceptsNumericGenreID(t *testing.T) {
	var media Media
	if err := json.Unmarshal([]byte(`{"Genre":[{"tag":"Drama","id":123}]}`), &media); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if len(media.Genre) != 1 || media.Genre[0].Tag != "Drama" {
		t.Fatalf("genre = %#v", media.Genre)
	}
}

func TestMediaAcceptsArraySummary(t *testing.T) {
	var media Media
	if err := json.Unmarshal([]byte(`{"summary":["Part one","Part two"]}`), &media); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if media.Summary != "Part one\nPart two" {
		t.Fatalf("summary = %q", media.Summary)
	}
}

func TestMediaAcceptsObjectSummary(t *testing.T) {
	var media Media
	if err := json.Unmarshal([]byte(`{"summary":{"value":"Object summary"}}`), &media); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if media.Summary != "Object summary" {
		t.Fatalf("summary = %q", media.Summary)
	}
}
