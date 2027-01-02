package search

import (
	"fmt"
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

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
		// Ads are ordinary result rows marked only by this class.
		if hasClass(row, "result-sponsored") {
			continue
		}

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
