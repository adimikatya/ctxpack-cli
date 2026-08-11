package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const separator = "\n\n---\n\n"

// Snippet is one retrieved chunk plus its rough token estimate.
type Snippet struct {
	Path   string `json:"path"`
	Text   string `json:"text"`
	Tokens int    `json:"tokens"`
}

// PackResult is the bounded block and the bookkeeping around it.
type PackResult struct {
	Budget   int       `json:"budget"`
	Used     int       `json:"used"`
	Omitted  int       `json:"omitted"`
	Snippets []Snippet `json:"snippets"`
}

// estimateTokens counts one token per word plus one per six runes of that word.
func estimateTokens(text string) int {
	total := 0
	for _, field := range strings.Fields(text) {
		total += 1 + len([]rune(field))/6
	}
	return total
}

func newSnippet(path, text string) Snippet {
	trimmed := strings.TrimSpace(text)
	return Snippet{Path: path, Text: trimmed, Tokens: estimateTokens(trimmed)}
}

// loadDir walks dir and keeps only .md and .txt files, sorted by relative path.
func loadDir(dir string) ([]Snippet, error) {
	var snippets []Snippet
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".md" && ext != ".txt" {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, relErr := filepath.Rel(dir, path)
		if relErr != nil {
			return relErr
		}
		snippets = append(snippets, newSnippet(filepath.ToSlash(rel), string(data)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(snippets, func(i, j int) bool { return snippets[i].Path < snippets[j].Path })
	return snippets, nil
}

// pack keeps snippets in source order and skips any that would break the budget.
func pack(snippets []Snippet, budget int) PackResult {
	result := PackResult{Budget: budget, Snippets: []Snippet{}}
	for _, snippet := range snippets {
		if snippet.Tokens == 0 {
			continue
		}
		if result.Used+snippet.Tokens > budget {
			result.Omitted++
			continue
		}
		result.Snippets = append(result.Snippets, snippet)
		result.Used += snippet.Tokens
	}
	return result
}

func renderText(result PackResult) string {
	var b strings.Builder
	for i, snippet := range result.Snippets {
		if i > 0 {
			b.WriteString(separator)
		}
		fmt.Fprintf(&b, "## %s (%d tokens)\n\n%s\n", snippet.Path, snippet.Tokens, snippet.Text)
	}
	fmt.Fprintf(&b, "\nused %d of %d tokens, %d snippets omitted\n", result.Used, result.Budget, result.Omitted)
	return b.String()
}

func renderJSON(result PackResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
