// example.go
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/17ColinMiPerry/spotifygo"
)

func main() {
	// Use the default http.Client for testing against httpbin
	sc := spotifygo.NewClient(&http.Client{})

	req, err := http.NewRequest("GET", "https://httpbin.org/get?foo=bar", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("User-Agent", "testing/1.0")

	resp, err := sc.HTTP.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Status: %s\n\n", resp.Status)
	fmt.Printf("Body:\n%s\n", string(body))
}
