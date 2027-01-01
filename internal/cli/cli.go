// Package cli implements the ddg-cli command: flags, output formats and exit codes.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/bioodev/ddg-cli/internal/read"
	"github.com/bioodev/ddg-cli/internal/search"
)

const (
	exitOK      = 0
	exitError   = 1
	exitUsage   = 2
	exitBlocked = 3
)

// queryDelay is the pause between the queries of one run.
var queryDelay = 700 * time.Millisecond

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
	filter      *search.Filter
	dateFilter  string
	queries     []string
	readURLs    []string
	content     string
	find        *regexp.Regexp
	camoufox    bool
}

// Run executes the command with the given arguments (without the program
// name) and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr, nil)
}

// run is Run with a test hook, so tests can drive it. configure, when not nil,
// adjusts the Searcher before the search (tests use it to point at a fake
// endpoint).
func run(args []string, stdout, stderr io.Writer, configure func(*search.Searcher)) int {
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

	if opts.readURLs != nil {
		return runRead(opts, stdout, stderr)
	}

	searcher := search.NewSearcher(opts.region, opts.safeSearch, opts.timeout)
	searcher.MaxPages = opts.pages
	searcher.NoDedupe = opts.noDedupe
	searcher.Filter = opts.filter
	searcher.DateFilter = opts.dateFilter
	if configure != nil {
		configure(searcher)
	}

	results, searchErr := searchAll(searcher, opts)

	// A later page may fail after we already have usable results. Print what
	// we have, then report the failure, rather than discarding everything.
	if len(results) > 0 {
		var pages []read.Page
		if opts.content != "" {
			urls := make([]string, len(results))
			for i, r := range results {
				urls[i] = r.URL
			}
			pages = readPages(urls, opts, true)
		}
		if err := writeResults(stdout, results, pages, opts, colorEnabled(opts)); err != nil {
			fmt.Fprintf(stderr, "error: encode JSON: %v\n", err)
			return exitError
		}
	}

	if searchErr != nil {
		fmt.Fprintf(stderr, "error: %v\n", searchErr)
		if errors.Is(searchErr, search.ErrBlocked) {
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

// searchAll runs every query in order and merges the results. Repeated URLs
// are dropped across queries unless -no-dedupe is set.
func searchAll(s *search.Searcher, opts options) ([]search.SearchResult, error) {
	var all []search.SearchResult
	seen := map[string]bool{}
	for i, q := range opts.queries {
		if i > 0 {
			time.Sleep(queryDelay)
		}
		found, err := s.Search(q, opts.limit)
		for _, r := range found {
			if !opts.noDedupe && seen[r.URL] {
				continue
			}
			seen[r.URL] = true
			r.Index = len(all) + 1
			all = append(all, r)
		}
		if err != nil {
			return all, err
		}
	}
	return all, nil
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

	flags.IntVar(&opts.pages, "pages", search.DefaultMaxPages, "maximum pages to fetch of 10 results each")
	flags.IntVar(&opts.pages, "p", search.DefaultMaxPages, "alias for -pages")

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

	var findPattern string
	var extra stringList
	flags.StringVar(&opts.content, "content", "", "read each page: short, long or full")
	flags.StringVar(&findPattern, "find", "", "keep only page paragraphs matching this regex (case-insensitive)")
	flags.BoolVar(&opts.camoufox, "camoufox", false, "also try camoufox-cli on blocked pages")
	flags.Var(&extra, "q", "additional query (repeatable)")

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
		fmt.Fprint(out, "  ddg-cli -n 10 golang generics -since 2023-01-01 -until 2023-12-31\n")
		fmt.Fprint(out, "  ddg-cli read -content full https://go.dev/blog/context\n\n")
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

	args = flags.Args()
	if len(args) > 1 && args[0] == "read" && !allURLs(args[1:]) && anyURL(args[1:]) {
		return opts, errors.New("read takes only http or https URLs; read each URL separately or search without URLs")
	}
	if len(args) > 1 && args[0] == "read" && allURLs(args[1:]) {
		if opts.urlsOnly {
			return opts, errors.New("read does not take -u: read prints each page's text, and -u only prints search result URLs; drop -u, or use ddg-cli -u QUERY to list URLs")
		}
		opts.readURLs = args[1:]
		if opts.content == "" {
			opts.content = "short"
		}
	} else {
		if q := strings.TrimSpace(strings.Join(args, " ")); q != "" {
			opts.queries = append(opts.queries, q)
		}
		opts.queries = append(opts.queries, extra...)
		if len(opts.queries) == 0 {
			flags.Usage()
			return opts, errors.New("missing query")
		}
	}
	if findPattern != "" {
		re, err := regexp.Compile("(?i)" + findPattern)
		if err != nil {
			return opts, fmt.Errorf("-find: %w", err)
		}
		opts.find = re
		if opts.content == "" {
			opts.content = "short"
		}
	}
	if _, ok := presets[opts.content]; opts.content != "" && !ok {
		return opts, errors.New("-content must be short, long or full")
	}
	if opts.content != "" && opts.urlsOnly {
		return opts, errors.New("-u prints only URLs; it cannot be used with -content or -find")
	}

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

	filter, err := search.BuildFilter(onlyDomains, excludeDomains, includePattern, excludePattern)
	if err != nil {
		return opts, err
	}
	opts.filter = filter

	dateFilter, err := search.BuildDateFilter(datePreset, sinceDate, untilDate)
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
		if !ok && (name == "h" || name == "help") {
			// The flag package answers -h and -help itself, so they are not
			// registered flags. They must still count as flags, not as query.
			flagsPart = append(flagsPart, arg)
			continue
		}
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
