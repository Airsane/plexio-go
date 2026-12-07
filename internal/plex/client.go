package plex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	HTTP          *http.Client
	Timeout       time.Duration
	MatchingToken string
}

func NewClient(timeout time.Duration, matchingToken string) *Client {
	return &Client{HTTP: &http.Client{Timeout: timeout}, Timeout: timeout, MatchingToken: matchingToken}
}
func (c *Client) request(ctx context.Context, base string, path string, token string, params url.Values, out any) error {
	u, err := url.Parse(strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/"))
	if err != nil {
		return ErrUnavailable
	}
	if params == nil {
		params = url.Values{}
	}
	params.Set("X-Plex-Token", token)
	u.RawQuery = params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, http.ErrHandlerTimeout) {
			return ErrTimeout
		}
		// url.Error embeds the request URL, which carries the Plex token: keep only the cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return ErrUnauthorized
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return ErrUnavailable
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return nil
}
func (c *Client) Check(ctx context.Context, base, token string) error {
	var out json.RawMessage
	return c.request(ctx, base, "", token, nil, &out)
}
func (c *Client) SectionMedia(ctx context.Context, base, token, section, search, sort string, skip int) ([]Media, error) {
	p := url.Values{"includeGuids": {"1"}, "X-Plex-Container-Start": {strconv.Itoa(skip)}, "X-Plex-Container-Size": {"100"}}
	if search != "" {
		p.Set("title", search)
	}
	if sort != "" {
		p.Set("sort", plexSort(sort))
	}
	var out Envelope
	if err := c.request(ctx, base, "library/sections/"+url.PathEscape(section)+"/all", token, p, &out); err != nil {
		return nil, err
	}
	return out.MediaContainer.Metadata, nil
}
func plexSort(sort string) string {
	m := map[string]string{"Title": "title", "Title (desc)": "title:desc", "Year": "year", "Year (desc)": "year:desc", "Release Date": "originallyAvailableAt", "Release Date (desc)": "originallyAvailableAt:desc", "Audience Rating": "audienceRating", "Audience Rating (desc)": "audienceRating:desc"}
	if v := m[sort]; v != "" {
		return v
	}
	return "title"
}
func (c *Client) MediaByGUID(ctx context.Context, base, token, guid string, first bool) ([]Media, error) {
	var out Envelope
	if err := c.request(ctx, base, "library/all", token, url.Values{"guid": {guid}}, &out); err != nil {
		return nil, err
	}
	result := make([]Media, 0)
	for _, item := range out.MediaContainer.Metadata {
		if item.Type != "show" && item.Type != "movie" && item.Type != "episode" {
			continue
		}
		var detail Envelope
		if item.RatingKey == "" {
			continue
		}
		if err := c.request(ctx, base, "library/metadata/"+url.PathEscape(item.RatingKey), token, url.Values{"includeElements": {"Stream"}}, &detail); err != nil {
			return nil, err
		}
		if len(detail.MediaContainer.Metadata) == 0 {
			continue
		}
		result = append(result, detail.MediaContainer.Metadata[0])
		if first {
			break
		}
	}
	return result, nil
}
func (c *Client) Episodes(ctx context.Context, base, token, key string) ([]Media, error) {
	var out Envelope
	path := strings.Replace(strings.TrimLeft(key, "/"), "/children", "/allLeaves", 1)
	if err := c.request(ctx, base, path, token, nil, &out); err != nil {
		return nil, err
	}
	for i := range out.MediaContainer.Metadata {
		if out.MediaContainer.Metadata[i].Index == 0 {
			out.MediaContainer.Metadata[i].Index = i
		}
	}
	return out.MediaContainer.Metadata, nil
}
func (c *Client) MatchIMDB(ctx context.Context, imdb, mediaType, token string) (string, error) {
	if c.MatchingToken != "" {
		token = c.MatchingToken
	}
	typ := "2"
	if mediaType == "movie" {
		typ = "1"
	}
	p := url.Values{"type": {typ}, "title": {"imdb-" + imdb}, "guid": {"com.plexapp.agents.imdb://" + imdb + "?lang=en"}}
	var out Envelope
	if err := c.request(ctx, "https://metadata.provider.plex.tv", "library/metadata/matches", token, p, &out); err != nil {
		return "", err
	}
	if len(out.MediaContainer.Metadata) == 0 {
		return "", nil
	}
	return out.MediaContainer.Metadata[0].GUID, nil
}
