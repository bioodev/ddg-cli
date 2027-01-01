// Package search queries DuckDuckGo Lite: requests, real pagination through the
// next_form cursor, HTML parsing, anti-bot detection and result filters.
package search

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	liteEndpoint = "https://lite.duckduckgo.com/lite/"
	userAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36"

	// pageSize is how many results the Lite endpoint returns per page.
	pageSize = 10
	// DefaultMaxPages caps how many pages we are willing to walk. Ten pages
	// gives 100 results, far more than a terminal user wants, and keeps us
	// from hammering DuckDuckGo.
	DefaultMaxPages = 10
	// defaultPageDelay is the pause between page requests. DuckDuckGo answers
	// rapid-fire pagination with an anti-bot challenge, so we stay polite.
	defaultPageDelay = 700 * time.Millisecond
)

// ErrBlocked means DuckDuckGo answered with its anti-bot challenge instead of
// results. It is distinct from "the query matched nothing": retrying later
// usually works, while an empty result set will not change.
var ErrBlocked = errors.New("duckduckgo returned an anti-bot challenge (try again later)")

// SearchResult is one search hit. The json tags are lowercase on purpose: the
// upstream project exported the struct without tags, which produced "Title"
// and "URL" keys and made jq pipelines awkward.
type SearchResult struct {
	Index       int    `json:"index"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

// Searcher walks DuckDuckGo's Lite endpoint, one page at a time.
//
// Pagination is not done with the `s` query parameter: the endpoint accepts it
// and ignores it, always returning the same first page. Real pagination goes
// through a POST of the hidden fields of the page's `next_form` (q, s, dc, vqd,
// nextParams, ...), which carries DuckDuckGo's own cursor token.
type Searcher struct {
	Client *http.Client
	// Endpoint overrides the Lite URL; empty means the real DuckDuckGo
	// endpoint. Tests point it at an httptest server.
	Endpoint   string
	Region     string
	SafeSearch int
	Delay      time.Duration
	MaxPages   int
	// Filter, when set, drops results the engine returned. Filtering happens
	// before the count, so -limit counts matching results, not raw ones.
	Filter *Filter
	// DateFilter is passed to DuckDuckGo as `df`: a preset (d, w, m, y) or a
	// YYYY-MM-DD..YYYY-MM-DD range. DuckDuckGo echoes it in the pagination
	// cursor, so later pages keep the restriction.
	DateFilter string
	// NoDedupe keeps repeated URLs across pages, which DuckDuckGo sometimes
	// emits for very broad queries.
	NoDedupe bool
}

// endpoint returns the URL requests are sent to.
func (s *Searcher) endpoint() string {
	if s.Endpoint != "" {
		return s.Endpoint
	}
	return liteEndpoint
}

// NewSearcher builds a Searcher with a real HTTP timeout. Upstream used
// http.DefaultClient, which has no timeout at all: a silent connection could
// hang the process forever.
func NewSearcher(region string, safeSearch int, timeout time.Duration) *Searcher {
	return &Searcher{
		Client:     &http.Client{Timeout: timeout},
		Region:     region,
		SafeSearch: safeSearch,
		Delay:      defaultPageDelay,
		MaxPages:   DefaultMaxPages,
	}
}

// Search returns up to limit results, following pagination as needed and
// dropping duplicates. If a later page fails, whatever was already collected is
// returned together with the error, so a partial result is never discarded.
func (s *Searcher) Search(query string, limit int) ([]SearchResult, error) {
	seen := make(map[string]struct{}, limit)
	results := make([]SearchResult, 0, limit)

	// A nil cursor means "first page", which is a plain GET. Every later page
	// is a POST carrying the cursor parsed from the previous response.
	var cursor url.Values

	for page := 0; page < s.MaxPages && len(results) < limit; page++ {
		if page > 0 && s.Delay > 0 {
			time.Sleep(s.Delay)
		}

		var (
			rows []SearchResult
			next url.Values
			err  error
		)
		if cursor == nil {
			rows, next, err = s.fetchFirstPage(query)
		} else {
			rows, next, err = s.fetchNextPage(cursor)
		}
		if err != nil {
			return results, err
		}
		if len(rows) == 0 {
			break
		}

		added := 0
		for _, row := range rows {
			// The filter runs before the count: a dropped result must not use
			// up one of the requested slots, otherwise -limit would lie.
			if !s.Filter.Match(row) {
				continue
			}

			if !s.NoDedupe {
				if _, dup := seen[row.URL]; dup {
					continue
				}
				seen[row.URL] = struct{}{}
			}

			row.Index = len(results) + 1
			results = append(results, row)
			added++

			if len(results) >= limit {
				break
			}
		}

		if next == nil {
			break
		}
		// With a filter active, a page full of rejected results is normal: keep
		// walking until the limit is met or the pages run out.
		if added == 0 && !s.Filter.Active() {
			break
		}
		cursor = next
	}

	return results, nil
}

// fetchFirstPage performs the initial GET.
func (s *Searcher) fetchFirstPage(query string) ([]SearchResult, url.Values, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("kl", s.Region)
	params.Set("kp", fmt.Sprint(s.SafeSearch))
	if s.DateFilter != "" {
		params.Set("df", s.DateFilter)
	}

	req, err := http.NewRequest(http.MethodGet, s.endpoint()+"?"+params.Encode(), nil)
	if err != nil {
		return nil, nil, err
	}
	return s.do(req)
}

// fetchNextPage performs the pagination POST using the previous page's cursor.
func (s *Searcher) fetchNextPage(cursor url.Values) ([]SearchResult, url.Values, error) {
	req, err := http.NewRequest(http.MethodPost, s.endpoint(), strings.NewReader(cursor.Encode()))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return s.do(req)
}

// do sends the request and extracts both the results and the next-page cursor.
func (s *Searcher) do(req *http.Request) ([]SearchResult, url.Values, error) {
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", acceptLanguage(s.Region))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 202 is what the Lite endpoint returns for the anomaly/captcha page.
	if resp.StatusCode == http.StatusAccepted {
		return nil, nil, ErrBlocked
	}
	// 403 and 429 are refusals to serve us, not search failures: report them
	// as blocks, with Retry-After when the server gave one.
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		msg := resp.Status
		if after := resp.Header.Get("Retry-After"); after != "" {
			msg += ", retry after " + after
		}
		return nil, nil, fmt.Errorf("%w: HTTP %s", ErrBlocked, msg)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	return parsePage(resp.Body)
}

// acceptLanguage turns a region such as "cl-es" into a header value.
func acceptLanguage(region string) string {
	country, lang, ok := strings.Cut(region, "-")
	if !ok || country == "wt" {
		return "en"
	}
	v := lang + "-" + strings.ToUpper(country) + "," + lang + ";q=0.9"
	if lang != "en" {
		v += ",en;q=0.8"
	}
	return v
}
