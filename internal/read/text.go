package read

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

var blockMarkers = []string{
	"enable javascript and cookies", "just a moment...", "verify you are human",
	"are you a robot", "captcha", "access denied", "attention required",
}

// visibleText returns what a reader sees of an HTML page: the title and the
// text nodes. Scripts, styles, templates, comments and attributes are skipped,
// so a reCAPTCHA loader in <head> does not count as a captcha notice.
func visibleText(body []byte) string {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "template":
				return
			}
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return strings.Join(strings.Fields(b.String()), " ")
}

// looksBlocked reports an anti-bot notice in text a reader would see. Only
// short texts qualify, so an article that merely mentions captchas is not
// discarded.
func looksBlocked(s string) bool {
	if len([]rune(s)) > 1500 {
		return false
	}
	low := strings.ToLower(s)
	for _, m := range blockMarkers {
		if strings.Contains(low, m) {
			return true
		}
	}
	return false
}

// sanitize drops control characters so a page cannot drive the terminal.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// Find keeps the paragraphs that match re.
func Find(s string, re *regexp.Regexp) string {
	var keep []string
	for _, p := range strings.Split(s, "\n\n") {
		if re.MatchString(p) {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "\n\n")
}

// Truncate cuts s to at most limit runes on a word boundary. limit <= 0 means
// no limit.
func Truncate(s string, limit int) (string, bool) {
	r := []rune(s)
	if limit <= 0 || len(r) <= limit {
		return s, false
	}
	cut := string(r[:limit])
	if i := strings.LastIndexAny(cut, " \n"); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut), true
}
