package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

const (
	exitOK      = 0
	exitError   = 1
	exitUsage   = 2
	exitBlocked = 3
)

// ANSI styles. Only emitted when stdout is a terminal and NO_COLOR is unset.
const (
	ansiReset = "\x1b[0m"
	ansiBold  = "\x1b[1m"
	ansiDim   = "\x1b[2m"
	ansiCyan  = "\x1b[36m"
)

type options struct {
	limit       int
	pages       int
	region      string
	safeSearch  int
	timeout     time.Duration
	minimal     bool
	urlsOnly    bool
	jsonOutput  bool
	markdown    bool
	noColor     bool
	noDedupe    bool
	showVersion bool
	query       string
}

func main() {
	opts, err := parseFlags(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(exitOK)
		}
		os.Exit(exitUsage)
	}

	if opts.showVersion {
		fmt.Printf("ddg-cli %s (fork: bioodev)\n", version())
		return
	}

	searcher := NewSearcher(opts.region, opts.safeSearch, opts.timeout)
	searcher.MaxPages = opts.pages
	searcher.NoDedupe = opts.noDedupe

	results, searchErr := searcher.Search(opts.query, opts.limit)

	// A later page may fail after we already have usable results. Print what
	// we have, then report the failure, rather than discarding everything.
	if len(results) > 0 {
		writeResults(results, opts, colorEnabled(opts))
	}

	if searchErr != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", searchErr)
		if errors.Is(searchErr, ErrBlocked) {
			fmt.Fprintln(os.Stderr, "hint: wait a minute and retry, or lower -pages / -limit")
			os.Exit(exitBlocked)
		}
		os.Exit(exitError)
	}

	if len(results) == 0 {
		fmt.Fprintln(os.Stderr, "No results found.")
		return
	}
}

func parseFlags(args []string) (options, error) {
	var opts options
	var timeoutSeconds int
	var flags = flag.NewFlagSet("ddg-cli", flag.ContinueOnError)

	// Long names and the historical short aliases share the same variables, so
	// "-l 5", "-n 5" and "--limit 5" all behave identically.
	flags.IntVar(&opts.limit, "limit", 10, "maximum number of results")
	flags.IntVar(&opts.limit, "l", 10, "alias for -limit")
	flags.IntVar(&opts.limit, "n", 10, "alias for -limit")

	flags.IntVar(&opts.pages, "pages", defaultMaxPages, "maximum pages to fetch of 10 results each")
	flags.IntVar(&opts.pages, "p", defaultMaxPages, "alias for -pages")

	flags.StringVar(&opts.region, "region", "wt-wt", "DuckDuckGo region (e.g. wt-wt, us-en, cl-es)")
	flags.StringVar(&opts.region, "r", "wt-wt", "alias for -region")
	flags.StringVar(&opts.region, "kl", "wt-wt", "alias for -region")

	flags.IntVar(&opts.safeSearch, "safe-search", -1, "safe search: 1=on, -1=moderate, -2=off")
	flags.IntVar(&opts.safeSearch, "kp", -1, "alias for -safe-search")

	flags.IntVar(&timeoutSeconds, "timeout", 15, "HTTP timeout in seconds")

	flags.BoolVar(&opts.minimal, "minimal-output", false, "show only title and URL")
	flags.BoolVar(&opts.minimal, "m", false, "alias for -minimal-output")

	flags.BoolVar(&opts.urlsOnly, "urls", false, "print only URLs, one per line (pipe friendly)")
	flags.BoolVar(&opts.urlsOnly, "u", false, "alias for -urls")

	flags.BoolVar(&opts.markdown, "markdown", false, "print results as a markdown list")
	flags.BoolVar(&opts.markdown, "md", false, "alias for -markdown")

	flags.BoolVar(&opts.jsonOutput, "json", false, "print results as JSON")
	flags.BoolVar(&opts.jsonOutput, "j", false, "alias for -json")

	flags.BoolVar(&opts.noColor, "no-color", false, "disable ANSI colors")
	flags.BoolVar(&opts.noDedupe, "no-dedupe", false, "keep duplicate URLs")

	flags.BoolVar(&opts.showVersion, "version", false, "print version information and exit")
	flags.BoolVar(&opts.showVersion, "v", false, "alias for -version")

	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprint(out, "ddg-cli: search DuckDuckGo from your terminal\n\n")
		fmt.Fprintf(out, "Usage:\n  %s [options] <query>\n\n", "ddg-cli")
		fmt.Fprint(out, "Examples:\n")
		fmt.Fprint(out, "  ddg-cli golang\n")
		fmt.Fprint(out, "  ddg-cli -n 20 -m golang cli\n")
		fmt.Fprint(out, "  ddg-cli -u kubernetes helm\n")
		fmt.Fprint(out, "  ddg-cli -md -r cl-es trámite pase escolar\n")
		fmt.Fprint(out, "  ddg-cli -j open source licenses | jq '.[].url'\n\n")
		fmt.Fprint(out, "Options:\n")
		flags.PrintDefaults()
		fmt.Fprint(out, "\nNotes:\n")
		fmt.Fprint(out, "  - Put the query after the options.\n")
		fmt.Fprint(out, "  - Remaining arguments are joined into a single query.\n")
		fmt.Fprint(out, "  - -limit above 10 is honoured by walking several result pages.\n")
	}

	if err := flags.Parse(args); err != nil {
		return opts, err
	}

	// -v must work without a query, so it is resolved before the query check.
	if opts.showVersion {
		return opts, nil
	}

	if flags.NArg() == 0 {
		flags.Usage()
		return opts, errors.New("missing query")
	}

	opts.query = strings.TrimSpace(strings.Join(flags.Args(), " "))

	if opts.limit < 1 {
		return opts, errors.New("-limit must be a positive integer")
	}
	if opts.pages < 1 {
		return opts, errors.New("-pages must be a positive integer")
	}
	if timeoutSeconds < 1 {
		return opts, errors.New("-timeout must be a positive number of seconds")
	}
	opts.timeout = time.Duration(timeoutSeconds) * time.Second

	return opts, nil
}

// writeResults renders results in the requested format.
func writeResults(results []SearchResult, opts options, useColor bool) {
	switch {
	case opts.jsonOutput:
		writeJSON(results)
	case opts.urlsOnly:
		for _, r := range results {
			fmt.Println(r.URL)
		}
	case opts.markdown:
		writeMarkdown(results, opts)
	case opts.minimal:
		writeMinimal(results, useColor)
	default:
		writeFull(results, useColor)
	}
}

func writeJSON(results []SearchResult) {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: encode JSON: %v\n", err)
		os.Exit(exitError)
	}
	fmt.Println(string(data))
}

func writeMinimal(results []SearchResult, useColor bool) {
	for _, r := range results {
		title := paint(r.Title, ansiBold, useColor)
		fmt.Printf("%d.\t%s\n", r.Index, title)
		fmt.Printf("\t%s: %s\n\n", paint("URL", ansiDim, useColor), paint(r.URL, ansiCyan, useColor))
	}
}

func writeFull(results []SearchResult, useColor bool) {
	for _, r := range results {
		title := paint(r.Title, ansiBold, useColor)
		fmt.Printf("%d.\t%s\n", r.Index, title)
		fmt.Printf("\t%s: %s\n", paint("URL", ansiDim, useColor), paint(r.URL, ansiCyan, useColor))
		if r.Description != "" {
			fmt.Printf("\t%s: %s\n", paint("Description", ansiDim, useColor), paint(r.Description, ansiDim, useColor))
		}
		fmt.Println()
	}
}

func writeMarkdown(results []SearchResult, opts options) {
	for _, r := range results {
		fmt.Printf("%d. [%s](%s)\n", r.Index, escapeMarkdown(r.Title), r.URL)
		if !opts.minimal && r.Description != "" {
			fmt.Printf("   %s\n", escapeMarkdown(r.Description))
		}
		fmt.Println()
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

// forkVersion is this fork's own version. buildVersion can override it at
// build time with -ldflags "-X main.buildVersion=v1.0.0".
const forkVersion = "v0.3.0"

var buildVersion string

func version() string {
	v := buildVersion
	if v == "" {
		v = forkVersion
	}

	// Append the short git revision so a locally built binary is traceable.
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && len(setting.Value) >= 7 {
				return fmt.Sprintf("%s+%s", v, setting.Value[:7])
			}
		}
	}

	return v
}
