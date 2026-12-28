package main

import (
	"fmt"
	"net/http"
	"time"
)
var client = http.Client{Timeout: 3 * time.Second}
func checkURL(url string) {
	start := time.Now()
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("DOWN", url, "-", err)
		return
	}
	defer resp.Body.Close()

	elapsed := time.Since(start)
	fmt.Println("UP", resp.StatusCode, elapsed, url)
}

func main() {
	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://anishairsang.github.io",
		"https://bulldogbulldog.bulldog.in",
	}

	totalStart := time.Now()
	for _, url := range urls {
		checkURL(url)
	}
	fmt.Println("Total time:", time.Since(totalStart))
}