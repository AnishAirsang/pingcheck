
package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

var client = http.Client{
	Timeout: 5 * time.Second,
}

func checkURL(url string) {
	start := time.Now()

	resp, err := client.Get(url)

	if err != nil {
		fmt.Println("DOWN", url, "-", err)
		return
	}

	defer resp.Body.Close()

	_, err = io.Copy(io.Discard, resp.Body)
	if err != nil {
		fmt.Println("READ ERROR", url, "-", err)
		return
	}

	elapsed := time.Since(start)

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		fmt.Println("UP", resp.StatusCode, elapsed, url)
	} else {
		fmt.Println("DOWN", resp.StatusCode, elapsed, url)
	}
}

func main() {
	urls := []string{
		// Popular websites
		"https://google.com",
		"https://github.com",
		"https://youtube.com",
		"https://wikipedia.org",
		"https://stackoverflow.com",
		"https://reddit.com",
		"https://amazon.com",
		"https://microsoft.com",
		"https://apple.com",
		"https://cloudflare.com",

		// Developer websites
		"https://go.dev",
		"https://pkg.go.dev",
		"https://developer.mozilla.org",
		"https://leetcode.com",
		"https://vercel.com",

		// HTTP status testing
		"https://httpbin.org/status/200",
		"https://httpbin.org/status/301",
		"https://httpbin.org/status/404",
		"https://httpbin.org/status/500",

		// Deliberately invalid domain
		"https://this-domain-definitely-does-not-exist-123456.com",
	}

	totalStart := time.Now()

	for _, url := range urls {
		checkURL(url)
	}

	fmt.Println("\nTotal time:", time.Since(totalStart))
}
