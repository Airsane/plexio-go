package plex

import "errors"

var ErrUnauthorized = errors.New("plex unauthorized")
var ErrUnavailable = errors.New("plex unavailable")
var ErrTimeout = errors.New("plex timeout")
var ErrMalformed = errors.New("malformed plex response")
