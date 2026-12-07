package stremio

import (
	"encoding/base64"
	"errors"
	"strings"
)

func GUIDToID(guid string) string {
	return "plexio:" + base64.RawURLEncoding.EncodeToString([]byte(guid))
}
func IDToGUID(id string) (string, error) {
	if !strings.HasPrefix(id, "plexio:") {
		return "", errors.New("invalid plexio id")
	}
	raw := strings.TrimPrefix(id, "plexio:")
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
