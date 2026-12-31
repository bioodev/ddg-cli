package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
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

// errReported marks a usage error that has already been printed.
var errReported = errors.New("usage error already reported")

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
	filter      *Filter
	dateFilter  string
	query       string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, nil))
}

// run is main without os.Exit, so tests can drive it. configure, when not nil,
// adjusts the Searcher before the search (tests use it to point at a fake
// endpoint).
func run(args []string, stdout, stderr io.Writer, configure func(*Searcher)) int {
	opts, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		// errReported means the flag package already printed the problem.
		if !errors.Is(err, errReported) {
			fmt.Fprintf(stderr, "error: %v\n", err)
		}
		return exitUsage
	}

	if opts.showVersion {
		fmt.Fprintf(stdout, "ddg-cli %s (fork: bioodev)\n", version())
		return exitOK
	}

	searcher := NewSearcher(opts.region, opts.safeSearch, opts.timeout)
	searcher.MaxPages = opts.pages
	searcher.NoDedupe = opts.noDedupe
	searcher.Filter = opts.filter
	searcher.DateFilter = opts.dateFilter
	if configure != nil {
		configure(searcher)
	}

	results, searchErr := searcher.Search(opts.query, opts.limit)

	// A later page may fail after we already have usable results. Print what
	// we have, then report the failure, rather than discarding everything.
	if len(results) > 0 {
		if err := writeResults(stdout, results, opts, colorEnabled(opts)); err != nil {
			fmt.Fprintf(stderr, "error: encode JSON: %v\n", err)
			return exitError
		}
	}

	if searchErr != nil {
		fmt.Fprintf(stderr, "error: %v\n", searchErr)
		if errors.Is(searchErr, ErrBlocked) {
			fmt.Fprintln(stderr, "hint: wait a minute and retry, or lower -pages / -limit")
			return exitBlocked
		}
		return exitError
	}

	if len(results) == 0 {
		fmt.Fprintln(stderr, "No results found.")
	}
	return exitOK
}

func parseFlags(args []string, output io.Writer) (options, error) {
	var opts options
	var timeoutSeconds int
	var flags = flag.NewFlagSet("ddg-cli", flag.ContinueOnError)
	flags.SetOutput(output)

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

	var (
		onlyDomains    string
		excludeDomains string
		includePattern string
		excludePattern string
	)
	flags.StringVar(&onlyDomains, "d", "", "keep only these domains (comma separated)")
	flags.StringVar(&onlyDomains, "only-domain", "", "alias for -d")
	flags.StringVar(&excludeDomains, "x", "", "drop these domains (comma separated)")
	flags.StringVar(&excludeDomains, "exclude-domain", "", "alias for -x")
	flags.StringVar(&includePattern, "g", "", "keep results whose title or description matches this regex")
	flags.StringVar(&includePattern, "grep", "", "alias for -g")
	flags.StringVar(&excludePattern, "G", "", "drop results whose title or description matches this regex")
	flags.StringVar(&excludePattern, "exclude-grep", "", "alias for -G")

	var (
		datePreset string
		sinceDate  string
		untilDate  string
	)
	flags.StringVar(&datePreset, "df", "", "restrict by date: d, w, m, y or YYYY-MM-DD..YYYY-MM-DD")
	flags.StringVar(&datePreset, "date", "", "alias for -df")
	flags.StringVar(&sinceDate, "since", "", "earliest date, YYYY-MM-DD")
	flags.StringVar(&untilDate, "until", "", "latest date, YYYY-MM-DD")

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
		fmt.Fprint(out, "  ddg-cli -j open source licenses | jq '.[].url'\n")
		fmt.Fprint(out, "  ddg-cli -n 10 rust async -x github.com,reddit.com\n")
		fmt.Fprint(out, "  ddg-cli -u golang spec -d go.dev,pkg.go.dev\n")
		fmt.Fprint(out, "  ddg-cli -n 20 python typing -g 'mypy|typeshed'\n")
		fmt.Fprint(out, "  ddg-cli -n 10 go release -df y\n")
		fmt.Fprint(out, "  ddg-cli -n 10 golang generics -since 2023-01-01 -until 2023-12-31\n\n")
		fmt.Fprint(out, "Options:\n")
		flags.PrintDefaults()
		fmt.Fprint(out, "\nNotes:\n")
		fmt.Fprint(out, "  - Flags may appear before or after the query.\n")
		fmt.Fprint(out, "  - Remaining arguments are joined into a single query.\n")
		fmt.Fprint(out, "  - -limit above 10 is honoured by walking several result pages.\n")
	}

	// Let flags appear before or after the query. The standard flag package
	// stops parsing at the first positional argument, which silently turned
	// `ddg-cli rust -x github.com` into a search for "rust -x github.com".
	takesValue := make(map[string]bool)
	flags.VisitAll(func(f *flag.Flag) {
		_, isBool := f.Value.(interface{ IsBoolFlag() bool })
		takesValue[f.Name] = !isBool
	})

	if err := flags.Parse(splitArgs(args, takesValue)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return opts, err
		}
		// The flag package already printed the message and the usage text.
		return opts, errReported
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

	filter, err := buildFilter(onlyDomains, excludeDomains, includePattern, excludePattern)
	if err != nil {
		return opts, err
	}
	opts.filter = filter

	dateFilter, err := buildDateFilter(datePreset, sinceDate, untilDate)
	if err != nil {
		return opts, err
	}
	opts.dateFilter = dateFilter

	return opts, nil
}

// splitArgs reorders arguments so every flag comes before the query, while
// leaving anything that is not a registered flag in the query itself. That
// keeps query operators like `-site:example.com` working.
func splitArgs(args []string, takesValue map[string]bool) []string {
	flagsPart := make([]string, 0, len(args))
	positional := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}

		if len(arg) < 2 || arg[0] != '-' {
			positional = append(positional, arg)
			continue
		}

		name := strings.TrimLeft(arg, "-")

		if eq := strings.Index(name, "="); eq >= 0 {
			if _, ok := takesValue[name[:eq]]; ok {
				flagsPart = append(flagsPart, arg)
				continue
			}
			positional = append(positional, arg)
			continue
		}

		wantsValue, ok := takesValue[name]
		if !ok {
			// Unknown flag: it belongs to the query, e.g. "-site:example.com".
			positional = append(positional, arg)
			continue
		}

		flagsPart = append(flagsPart, arg)
		if wantsValue && i+1 < len(args) {
			flagsPart = append(flagsPart, args[i+1])
			i++
		}
	}

	// The explicit "--" stops the flag package from reading positional tokens
	// that look like flags ("-site:x.com", or anything after a user's "--").
	flagsPart = append(flagsPart, "--")
	return append(flagsPart, positional...)
}

// writeResults renders results in the requested format.
func writeResults(w io.Writer, results []SearchResult, opts options, useColor bool) error {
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

func writeJSON(w io.Writer, results []SearchResult) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(data))
	return nil
}

func writeMinimal(w io.Writer, results []SearchResult, useColor bool) {
	for _, r := range results {
		title := paint(r.Title, ansiBold, useColor)
		fmt.Fprintf(w, "%d.\t%s\n", r.Index, title)
		fmt.Fprintf(w, "\t%s: %s\n\n", paint("URL", ansiDim, useColor), paint(r.URL, ansiCyan, useColor))
	}
}

func writeFull(w io.Writer, results []SearchResult, useColor bool) {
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

func writeMarkdown(w io.Writer, results []SearchResult, opts options) {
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

// forkVersion is this fork's own version. buildVersion can override it at
// build time with -ldflags "-X main.buildVersion=v1.0.0".
const forkVersion = "v0.6.0"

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
