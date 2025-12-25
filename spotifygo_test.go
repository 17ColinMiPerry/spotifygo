package spotifygo_test

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/17ColinMiPerry/spotifygo"
)

func main() {
	sc := spotifygo.Client{}
	req, err := http.NewRequest("GET", "https://httpbin.org/get?foo=bar", nil)
	if err != nil {
		log.Fatal(err)
	}

	resp, _ := sc.HTTP.Do(req)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}
