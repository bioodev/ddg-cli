package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bioodev/ddg-cli/internal/search"
)

// ANSI styles. Only emitted when stdout is a terminal and NO_COLOR is unset.
const (
	ansiReset = "\x1b[0m"
	ansiBold  = "\x1b[1m"
	ansiDim   = "\x1b[2m"
	ansiCyan  = "\x1b[36m"
)

// writeResults renders results in the requested format.
func writeResults(w io.Writer, results []search.SearchResult, opts options, useColor bool) error {
	switch {
	case opts.jsonOutput:
		return writeJSON(w, results)
	case opts.urlsOnly:
		for _, r := range results {
			fmt.Fprintln(w, r.URL)
		}
	case opts.markdown:
		writeMarkdown(w, results, opts)
	case opts.minimal:
		writeMinimal(w, results, useColor)
	default:
		writeFull(w, results, useColor)
	}
	return nil
}

func writeJSON(w io.Writer, results []search.SearchResult) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(data))
	return nil
}

func writeMinimal(w io.Writer, results []search.SearchResult, useColor bool) {
	for _, r := range results {
		title := paint(r.Title, ansiBold, useColor)
		fmt.Fprintf(w, "%d.\t%s\n", r.Index, title)
		fmt.Fprintf(w, "\t%s: %s\n\n", paint("URL", ansiDim, useColor), paint(r.URL, ansiCyan, useColor))
	}
}

func writeFull(w io.Writer, results []search.SearchResult, useColor bool) {
	for _, r := range results {
		title := paint(r.Title, ansiBold, useColor)
		fmt.Fprintf(w, "%d.\t%s\n", r.Index, title)
		fmt.Fprintf(w, "\t%s: %s\n", paint("URL", ansiDim, useColor), paint(r.URL, ansiCyan, useColor))
		if r.Description != "" {
			fmt.Fprintf(w, "\t%s: %s\n", paint("Description", ansiDim, useColor), paint(r.Description, ansiDim, useColor))
		}
		fmt.Fprintln(w)
	}
}

func writeMarkdown(w io.Writer, results []search.SearchResult, opts options) {
	for _, r := range results {
		fmt.Fprintf(w, "%d. [%s](%s)\n", r.Index, escapeMarkdown(r.Title), r.URL)
		if !opts.minimal && r.Description != "" {
			fmt.Fprintf(w, "   %s\n", escapeMarkdown(r.Description))
		}
		fmt.Fprintln(w)
	}
}

// escapeMarkdown keeps brackets and pipes from breaking the list.
func escapeMarkdown(s string) string {
	replacer := strings.NewReplacer("[", "\\[", "]", "\\]", "|", "\\|")
	return replacer.Replace(s)
}

func paint(s, style string, useColor bool) string {
	if !useColor {
		return s
	}
	return style + s + ansiReset
}

// colorEnabled reports whether ANSI escapes should be written. Pipes, files
// and NO_COLOR all disable color, so `ddg-cli ... > out.txt` stays clean.
func colorEnabled(opts options) bool {
	if opts.noColor || os.Getenv("NO_COLOR") != "" {
		return false
	}
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
