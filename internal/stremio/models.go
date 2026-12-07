package stremio

type Manifest struct {
	ID            string            `json:"id"`
	Version       string            `json:"version"`
	Description   string            `json:"description"`
	Name          string            `json:"name"`
	Resources     []any             `json:"resources"`
	Types         []string          `json:"types"`
	Catalogs      []CatalogManifest `json:"catalogs"`
	IDPrefixes    []string          `json:"idPrefixes"`
	BehaviorHints map[string]any    `json:"behaviorHints"`
	ContactEmail  string            `json:"contactEmail"`
}
type CatalogManifest struct {
	ID    string           `json:"id"`
	Name  string           `json:"name"`
	Type  string           `json:"type"`
	Extra []map[string]any `json:"extra"`
}
type Catalog struct {
	Metas []MetaPreview `json:"metas"`
}
type MetaPreview struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Poster      string   `json:"poster,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	IMDBRating  *float64 `json:"imdbRating,omitempty"`
	ReleaseInfo string   `json:"releaseInfo,omitempty"`
	Description string   `json:"description,omitempty"`
}
type MetaResponse struct {
	Meta Meta `json:"meta"`
}
type Meta struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Genres      []string `json:"genres,omitempty"`
	Poster      string   `json:"poster,omitempty"`
	Background  string   `json:"background,omitempty"`
	Description string   `json:"description,omitempty"`
	ReleaseInfo string   `json:"releaseInfo,omitempty"`
	IMDBRating  *float64 `json:"imdbRating,omitempty"`
	Videos      []Video  `json:"videos,omitempty"`
}
type Video struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Released  string `json:"released"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Episode   int    `json:"episode,omitempty"`
	Season    int    `json:"season,omitempty"`
	Overview  string `json:"overview,omitempty"`
}
type StreamsResponse struct {
	Streams []Stream `json:"streams"`
}
type Stream struct {
	URL           string         `json:"url,omitempty"`
	ExternalURL   string         `json:"externalUrl,omitempty"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Subtitles     []Subtitle     `json:"subtitles,omitempty"`
	BehaviorHints map[string]any `json:"behaviorHints,omitempty"`
}
type Subtitle struct {
	ID   string `json:"id"`
	Lang string `json:"lang"`
	URL  string `json:"url"`
}
