package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	cases := map[string]int{
		"":                     0,
		"one two three":        3,
		"supercalifragilistic": 4,
	}
	for text, want := range cases {
		if got := estimateTokens(text); got != want {
			t.Fatalf("estimateTokens(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestPackRespectsBudget(t *testing.T) {
	snippets := []Snippet{
		newSnippet("a.md", "alpha beta"),
		newSnippet("b.md", strings.Repeat("padding ", 200)),
		newSnippet("c.md", "gamma"),
	}
	result := pack(snippets, 10)
	if result.Used > 10 {
		t.Fatalf("used %d exceeds the budget", result.Used)
	}
	if len(result.Snippets) != 2 {
		t.Fatalf("kept %d snippets, want 2", len(result.Snippets))
	}
	if result.Omitted != 1 {
		t.Fatalf("omitted = %d, want 1", result.Omitted)
	}
}

func TestLoadDirSortsAndFilters(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"b.md": "beta", "a.txt": "alpha", "skip.json": "{}"}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	snippets, err := loadDir(dir)
	if err != nil {
		t.Fatalf("loadDir: %v", err)
	}
	if len(snippets) != 2 {
		t.Fatalf("got %d snippets, want 2", len(snippets))
	}
	if snippets[0].Path != "a.txt" || snippets[1].Path != "b.md" {
		t.Fatalf("unexpected order: %s, %s", snippets[0].Path, snippets[1].Path)
	}
}

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("hello there"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"--budget", "50", "--format", "json", dir}, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "\"budget\": 50") {
		t.Fatalf("missing budget in output: %s", out.String())
	}
}

func TestFetchSnippet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("remote snippet body"))
	}))
	defer server.Close()
	snippet, err := fetchSnippet(server.URL)
	if err != nil {
		t.Fatalf("fetchSnippet: %v", err)
	}
	if snippet.Path != server.URL {
		t.Fatalf("path = %q, want %q", snippet.Path, server.URL)
	}
	if snippet.Tokens == 0 {
		t.Fatal("expected a non-zero token estimate")
	}
}
