package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	liteEndpoint = "https://lite.duckduckgo.com/lite/"
	userAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36"

	// pageSize is how many results the Lite endpoint returns per page.
	pageSize = 10
	// defaultMaxPages caps how many pages we are willing to walk. Ten pages
	// gives 100 results, far more than a terminal user wants, and keeps us
	// from hammering DuckDuckGo.
	defaultMaxPages = 10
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
		MaxPages:   defaultMaxPages,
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

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 202 is what the Lite endpoint returns for the anomaly/captcha page.
	if resp.StatusCode == http.StatusAccepted {
		return nil, nil, ErrBlocked
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	return parsePage(resp.Body)
}

// parsePage extracts the results and the next-page cursor from a Lite page. It
// returns ErrBlocked when the page is the anti-bot challenge.
func parsePage(r io.Reader) ([]SearchResult, url.Values, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, nil, fmt.Errorf("parse response: %w", err)
	}

	rows := findResultRows(doc)
	if len(rows) == 0 && hasAnomaly(doc) {
		return nil, nil, ErrBlocked
	}

	return parseRows(rows), findNextCursor(doc), nil
}

// findNextCursor reads the hidden inputs of the page's next_form. Returning nil
// means there is no further page.
func findNextCursor(n *html.Node) url.Values {
	form := findFormByClass(n, "next_form")
	if form == nil {
		return nil
	}

	values := url.Values{}
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur == nil {
			return
		}
		if cur.Type == html.ElementNode && cur.Data == "input" {
			if name, ok := getAttr(cur, "name"); ok && name != "" {
				value, _ := getAttr(cur, "value")
				values.Set(name, value)
			}
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(form)

	if len(values) == 0 {
		return nil
	}
	return values
}

// findFormByClass returns the first <form> carrying the given class.
func findFormByClass(n *html.Node, className string) *html.Node {
	var found *html.Node
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur == nil || found != nil {
			return
		}
		if cur.Type == html.ElementNode && cur.Data == "form" && hasClass(cur, className) {
			found = cur
			return
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return found
}

// hasAnomaly reports whether the document is DuckDuckGo's anti-bot page.
func hasAnomaly(n *html.Node) bool {
	var found bool
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur == nil || found {
			return
		}
		if cur.Type == html.ElementNode {
			if hasClass(cur, "anomaly-modal") || hasClass(cur, "anomaly-modal__box") {
				found = true
				return
			}
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return found
}

// parseRows turns result table rows into SearchResults, preserving order.
func parseRows(rows []*html.Node) []SearchResult {
	results := make([]SearchResult, 0, len(rows))
	index := 1

	for _, row := range rows {
		leftCell := firstChildElement(row, "td")
		if leftCell == nil {
			continue
		}

		linkContainer := nextSiblingElement(leftCell, "td")
		if linkContainer == nil {
			continue
		}

		link := firstChildElement(linkContainer, "a")
		if link == nil || !hasClass(link, "result-link") {
			continue
		}

		title := strings.TrimSpace(nodeText(link))
		href, _ := getAttr(link, "href")

		description := ""
		if snippetRow := nextSiblingElement(row, "tr"); snippetRow != nil {
			snippetLeft := firstChildElement(snippetRow, "td")
			if snippetLeft != nil {
				snippetCell := nextSiblingElement(snippetLeft, "td")
				if snippetCell != nil && hasClass(snippetCell, "result-snippet") {
					description = strings.TrimSpace(nodeText(snippetCell))
				}
			}
		}

		results = append(results, SearchResult{
			Index:       index,
			Title:       title,
			URL:         extractResultURL(href),
			Description: description,
		})
		index++
	}

	return results
}

// extractResultURL unwraps DuckDuckGo's /l/?uddg= redirect into the real link.
func extractResultURL(href string) string {
	u, err := url.Parse("https:" + href)
	if err != nil {
		return href
	}

	uddg := u.Query().Get("uddg")
	if uddg == "" {
		return href
	}

	decoded, err := url.QueryUnescape(uddg)
	if err != nil {
		return uddg
	}

	return decoded
}

func hasClass(n *html.Node, className string) bool {
	for _, attr := range n.Attr {
		if attr.Key != "class" {
			continue
		}
		for _, value := range strings.Fields(attr.Val) {
			if value == className {
				return true
			}
		}
	}
	return false
}

func getAttr(n *html.Node, key string) (string, bool) {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val, true
		}
	}
	return "", false
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	var f func(*html.Node)
	f = func(cur *html.Node) {
		if cur == nil {
			return
		}
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return b.String()
}

func firstChildElement(n *html.Node, tagName string) *html.Node {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == tagName {
			return child
		}
	}
	return nil
}

func nextSiblingElement(n *html.Node, tagName string) *html.Node {
	for sibling := n.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == html.ElementNode && sibling.Data == tagName {
			return sibling
		}
	}
	return nil
}

func findResultRows(n *html.Node) []*html.Node {
	var rows []*html.Node

	var f func(*html.Node)
	f = func(cur *html.Node) {
		if cur == nil {
			return
		}

		if cur.Type == html.ElementNode && cur.Data == "a" && hasClass(cur, "result-link") {
			row := cur.Parent
			for row != nil && !(row.Type == html.ElementNode && row.Data == "tr") {
				row = row.Parent
			}
			if row != nil {
				rows = append(rows, row)
			}
		}

		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}

	f(n)
	return rows
}
