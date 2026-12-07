package stremio

import (
	"fmt"
	"github.com/Airsane/plexio-go/internal/config"
	"github.com/Airsane/plexio-go/internal/plex"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

func mediaType(v string) string {
	if v == "show" {
		return "series"
	}
	return "movie"
}
func asset(base, key, token string) string {
	if key == "" {
		return ""
	}
	u, err := url.Parse(strings.TrimRight(base, "/") + "/" + strings.TrimLeft(key, "/"))
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set("X-Plex-Token", token)
	u.RawQuery = q.Encode()
	return u.String()
}
func Genres(tags []plex.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		if t.Tag != "" {
			out = append(out, t.Tag)
		}
	}
	return out
}
func Preview(m plex.Media, c config.AddonConfig) MetaPreview {
	return MetaPreview{ID: previewID(m), Type: mediaType(m.Type), Name: m.Title, Poster: asset(c.StreamingURL, m.Thumb, c.AccessToken), IMDBRating: m.AudienceRating, ReleaseInfo: year(m), Description: string(m.Summary), Genres: Genres(m.Genre)}
}
func previewID(m plex.Media) string {
	for _, g := range m.Guids {
		id, ok := g.ID.(string)
		if ok && strings.HasPrefix(id, "imdb://") {
			return strings.TrimPrefix(id, "imdb://")
		}
	}
	if strings.Contains(m.GUID, "://") {
		return GUIDToID(m.GUID)
	}
	return m.GUID
}
func year(m plex.Media) string {
	if m.Year != nil {
		return strconv.Itoa(*m.Year)
	}
	if m.AddedAt > 0 {
		return time.Unix(m.AddedAt, 0).Format("2006")
	}
	return ""
}
func MetaFor(m plex.Media, c config.AddonConfig) Meta {
	return Meta{ID: GUIDToID(m.GUID), Type: mediaType(m.Type), Name: m.Title, Poster: asset(c.StreamingURL, m.Thumb, c.AccessToken), Background: asset(c.StreamingURL, m.Art, c.AccessToken), Description: string(m.Summary), ReleaseInfo: year(m), IMDBRating: m.AudienceRating, Genres: Genres(m.Genre)}
}
func Videos(items []plex.Media, c config.AddonConfig) []Video {
	out := make([]Video, 0, len(items))
	for _, m := range items {
		released := m.OriginallyAvailableAt
		if released != "" {
			released += "T00:00:00.000Z"
		} else {
			released = time.Unix(m.AddedAt, 0).UTC().Format("2006-01-02T15:04:05.000Z")
		}
		out = append(out, Video{ID: GUIDToID(m.GUID), Title: m.Title, Released: released, Thumbnail: asset(c.StreamingURL, m.Thumb, c.AccessToken), Episode: m.Index, Season: m.ParentIndex, Overview: string(m.Summary)})
	}
	return out
}
func Streams(m plex.Media, c config.AddonConfig) []Stream {
	out := []Stream{}
	name := fmt.Sprintf("%s %s", c.ServerName, m.LibrarySectionTitle)
	for i, medium := range m.Media {
		if len(medium.Part) == 0 {
			continue
		}
		part := medium.Part[0]
		if part.Key == "" {
			continue
		}
		filename := path.Base(part.File)
		langs := []string{}
		subs := []Subtitle{}
		for _, s := range part.Stream {
			if s.StreamType == 2 && s.LanguageTag != "" {
				langs = append(langs, s.LanguageTag)
			}
			if s.StreamType == 3 && s.Key != "" {
				subs = append(subs, Subtitle{ID: strconv.Itoa(s.ID), Lang: s.DisplayTitle, URL: asset(c.StreamingURL, s.Key, c.AccessToken)})
			}
		}
		quality := "Direct Play " + medium.VideoResolution
		out = append(out, Stream{URL: asset(c.StreamingURL, part.Key, c.AccessToken), Name: name, Description: filename + "\n" + quality + "\n" + strings.Join(langs, "/"), Subtitles: subs, BehaviorHints: map[string]any{"bingeGroup": quality}})
		transcode := asset(c.StreamingURL, "video/:/transcode/universal/start.m3u8", c.AccessToken)
		if transcode != "" {
			u, _ := url.Parse(transcode)
			q := u.Query()
			q.Set("path", m.Key)
			q.Set("mediaIndex", strconv.Itoa(i))
			q.Set("protocol", "hls")
			q.Set("fastSeek", "1")
			q.Set("copyts", "1")
			q.Set("autoAdjustQuality", "0")
			q.Set("X-Plex-Platform", "Chrome")
			if c.IncludeTranscodeOriginal {
				q.Set("videoQuality", "100")
				q.Set("X-Plex-Token", c.AccessToken)
				u.RawQuery = q.Encode()
				out = append(out, Stream{URL: u.String(), Name: name, Description: filename + "\nTranscode original", Subtitles: subs, BehaviorHints: map[string]any{"bingeGroup": "Transcode original"}})
			}
			if c.IncludeTranscodeDown {
				qualities := map[string]struct {
					minWidth            int
					bitrate, resolution string
				}{
					"1080p": {minWidth: 1920, bitrate: "10", resolution: "1920x1080"},
					"720p":  {minWidth: 1280, bitrate: "6.5", resolution: "1280x720"},
					"480p":  {minWidth: 640, bitrate: "3.5", resolution: "640x480"},
				}
				for _, qualityName := range c.TranscodeDownQualities {
					params, exists := qualities[qualityName]
					if !exists || medium.Width <= params.minWidth {
						continue
					}
					qualityURL, _ := url.Parse(transcode)
					qualityQuery := qualityURL.Query()
					qualityQuery.Set("videoQuality", "100")
					qualityQuery.Set("maxVideoBitrate", params.bitrate)
					qualityQuery.Set("videoResolution", params.resolution)
					qualityQuery.Set("X-Plex-Token", c.AccessToken)
					qualityURL.RawQuery = qualityQuery.Encode()
					label := "Transcode " + qualityName
					out = append(out, Stream{URL: qualityURL.String(), Name: name, Description: filename + "\n" + label, Subtitles: subs, BehaviorHints: map[string]any{"bingeGroup": label}})
				}
			}
		}
		if c.IncludePlexTV && strings.HasPrefix(m.GUID, "plex:") {
			out = append(out, Stream{Name: name, Description: "Open on plex.tv (external)", ExternalURL: "https://app.plex.tv/#!/provider/tv.plex.provider.metadata/details?key=/library/metadata/" + path.Base(m.GUID)})
		}
	}
	return out
}
