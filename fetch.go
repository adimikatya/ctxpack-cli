package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxSnippetBytes = 1 << 20

var httpClient = &http.Client{Timeout: 10 * time.Second}

// fetchSnippet reads one remote text body and turns it into a snippet.
func fetchSnippet(rawURL string) (Snippet, error) {
	resp, err := httpClient.Get(rawURL)
	if err != nil {
		return Snippet{}, fmt.Errorf("fetch %s: %w", rawURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Snippet{}, fmt.Errorf("fetch %s: %s", rawURL, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSnippetBytes))
	if err != nil {
		return Snippet{}, fmt.Errorf("read %s: %w", rawURL, err)
	}
	return newSnippet(rawURL, string(body)), nil
}
