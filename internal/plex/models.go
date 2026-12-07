package plex

import (
	"encoding/json"
	"fmt"
	"strings"
)

type StringValue string

func (s *StringValue) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err == nil {
		*s = StringValue(value)
		return nil
	}
	var valueAny any
	if err := json.Unmarshal(data, &valueAny); err != nil {
		return err
	}
	*s = StringValue(stringValue(valueAny))
	return nil
}

func stringValue(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case []any:
		parts := make([]string, 0, len(value))
		for _, part := range value {
			if text := stringValue(part); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		for _, key := range []string{"value", "text", "summary"} {
			if nested, ok := value[key]; ok {
				return stringValue(nested)
			}
		}
	}
	return fmt.Sprint(value)
}

func (s StringValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

type Section struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Type  string `json:"type"`
}
type Container struct {
	Metadata  []Media `json:"Metadata"`
	TotalSize int     `json:"totalSize"`
}
type Envelope struct {
	MediaContainer Container `json:"MediaContainer"`
}
type Media struct {
	GUID                  string      `json:"guid"`
	Type                  string      `json:"type"`
	Title                 string      `json:"title"`
	AddedAt               int64       `json:"addedAt"`
	Key                   string      `json:"key"`
	RatingKey             string      `json:"ratingKey"`
	LibrarySectionTitle   string      `json:"librarySectionTitle"`
	Summary               StringValue `json:"summary"`
	AudienceRating        *float64    `json:"audienceRating"`
	Year                  *int        `json:"year"`
	Thumb                 string      `json:"thumb"`
	Art                   string      `json:"art"`
	OriginallyAvailableAt string      `json:"originallyAvailableAt"`
	Media                 []MediaPart `json:"Media"`
	Genre                 []Tag       `json:"Genre"`
	Guids                 []Tag       `json:"Guid"`
	Width                 int         `json:"width"`
	Index                 int         `json:"index"`
	ParentIndex           int         `json:"parentIndex"`
	Duration              int         `json:"duration"`
}
type MediaPart struct {
	VideoResolution string `json:"videoResolution"`
	Width           int    `json:"width"`
	Part            []Part `json:"Part"`
}
type Part struct {
	File   string   `json:"file"`
	Key    string   `json:"key"`
	Stream []Stream `json:"Stream"`
}
type Stream struct {
	ID           int    `json:"id"`
	StreamType   int    `json:"streamType"`
	LanguageTag  string `json:"languageTag"`
	DisplayTitle string `json:"displayTitle"`
	Key          string `json:"key"`
}
type Tag struct {
	Tag string `json:"tag"`
	ID  any    `json:"id"`
}
