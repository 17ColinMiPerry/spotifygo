// Package spotifygo does things
package spotifygo

import "net/http"

type Client struct {
	HTTP    *http.Client
	baseURL string
}
