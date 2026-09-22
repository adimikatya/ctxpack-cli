package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	budget := fs.Int("budget", 2048, "token budget for the packed block")
	format := fs.String("format", "text", "output format: text or json")
	fetch := fs.Bool("fetch", false, "treat http(s) arguments as remote snippets")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *budget <= 0 {
		return errors.New("budget must be greater than zero")
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("unknown format %q, want text or json", *format)
	}
	sources := fs.Args()
	if len(sources) == 0 {
		return errors.New("no snippet sources given")
	}
	var snippets []Snippet
	for _, source := range sources {
		if *fetch && (strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://")) {
			snippet, err := fetchSnippet(source)
			if err != nil {
				return err
			}
			snippets = append(snippets, snippet)
			continue
		}
		loaded, err := loadDir(source)
		if err != nil {
			return fmt.Errorf("load %s: %w", source, err)
		}
		snippets = append(snippets, loaded...)
	}
	result := pack(snippets, *budget)
	if *format == "json" {
		text, err := renderJSON(result)
		if err != nil {
			return err
		}
		fmt.Fprint(out, text)
		return nil
	}
	fmt.Fprint(out, renderText(result))
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ctxpack:", err)
		os.Exit(1)
	}
}
