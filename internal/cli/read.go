package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/bioodev/ddg-cli/internal/read"
)

// presets maps -content to a size in runes; 0 means no limit.
var presets = map[string]int{"short": 800, "long": 4000, "full": 0}

type stringList []string

func (l *stringList) String() string     { return strings.Join(*l, ",") }
func (l *stringList) Set(v string) error { *l = append(*l, v); return nil }

func isURL(a string) bool {
	return strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://")
}

func allURLs(args []string) bool {
	for _, a := range args {
		if !isURL(a) {
			return false
		}
	}
	return true
}

func anyURL(args []string) bool {
	for _, a := range args {
		if isURL(a) {
			return true
		}
	}
	return false
}

// readPages fetches, filters and truncates.
func readPages(urls []string, opts options, blockPrivate bool) []read.Page {
	r := read.New(opts.timeout, blockPrivate)
	r.Browsers = read.Installed(opts.camoufox, blockPrivate)
	pages := r.ReadAll(urls)
	for i := range pages {
		p := &pages[i]
		if p.Content == "" {
			continue
		}
		if opts.find != nil {
			if p.Content = read.Find(p.Content, opts.find); p.Content == "" {
				p.Error = "no paragraph matches -find"
				continue
			}
		}
		p.Content, p.Truncated = read.Truncate(p.Content, presets[opts.content])
	}
	return pages
}

func writeAnnex(w io.Writer, pages []read.Page) {
	for i, p := range pages {
		fmt.Fprintf(w, "## [%d] %s\n", i+1, p.URL)
		if p.Via != "" {
			fmt.Fprintf(w, "via: %s\n", p.Via)
		}
		if p.Error != "" {
			fmt.Fprintf(w, "error: %s\n", p.Error)
		}
		if p.Content != "" {
			fmt.Fprintf(w, "\n%s\n", p.Content)
		}
		if p.Truncated {
			fmt.Fprintln(w, "\n[truncated: use -content long or full]")
		}
		fmt.Fprintln(w)
	}
}

// pagesExit is 0 if any page was read, 3 if the failures include a block.
func pagesExit(pages []read.Page) int {
	code := exitError
	for _, p := range pages {
		if p.Via != "" && !p.Blocked {
			return exitOK
		}
		if p.Blocked {
			code = exitBlocked
		}
	}
	return code
}

func runRead(opts options, stdout, stderr io.Writer) int {
	pages := readPages(opts.readURLs, opts, false)
	if opts.jsonOutput {
		data, err := json.MarshalIndent(pages, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "error: encode JSON: %v\n", err)
			return exitError
		}
		fmt.Fprintln(stdout, string(data))
	} else {
		writeAnnex(stdout, pages)
	}
	return pagesExit(pages)
}
