// Package read fetches web pages and turns them into readable text.
package read

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	md "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/markusmobius/go-trafilatura"
)

const (
	maxBody    = 4 << 20
	minContent = 200 // fewer runes of extracted HTML count as "almost empty"
	parallel   = 4
	userAgent  = "ddg-cli (+https://github.com/bioodev/ddg-cli)"
)

// Page is the outcome of reading one URL.
type Page struct {
	URL       string `json:"url"`
	Content   string `json:"content,omitempty"`
	Via       string `json:"via,omitempty"`
	Error     string `json:"error,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	Blocked   bool   `json:"blocked,omitempty"`
}

// Reader downloads pages. The browsers run only when plain HTTP is blocked or
// returns almost nothing.
type Reader struct {
	Client   *http.Client
	Browsers []Browser
}

// New builds a Reader. blockPrivate refuses loopback and private addresses, for
// URLs that come from search results rather than from the user.
func New(timeout time.Duration, blockPrivate bool) *Reader {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if blockPrivate {
		d := &net.Dialer{Timeout: timeout, Control: publicOnly}
		tr.DialContext = d.DialContext
		tr.Proxy = nil
	}
	return &Reader{Client: &http.Client{Timeout: timeout, Transport: tr}}
}

func publicOnly(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return errors.New("refusing a non-public address")
	}
	return nil
}

// ReadAll reads several URLs at once and keeps their order.
func (r *Reader) ReadAll(urls []string) []Page {
	pages := make([]Page, len(urls))
	slots := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			pages[i] = r.Read(u)
		}()
	}
	wg.Wait()
	return pages
}

// Read fetches one URL. It never returns an anti-bot notice as content.
func (r *Reader) Read(raw string) Page {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Page{URL: raw, Error: "only http and https URLs"}
	}
	if reason := r.robotsBlock(u); reason != "" {
		return Page{URL: raw, Error: reason}
	}
	p, escalate := r.fetch(u)
	if escalate {
		if len(r.Browsers) == 0 {
			p.Error += "; needs a browser: install lightpanda to retry (https://lightpanda.io)"
			return p
		}
		for _, b := range r.Browsers {
			dump, err := b.Dump(raw)
			if err != nil {
				continue
			}
			text := browserText(b, dump, u)
			if text == "" || looksBlocked(text) {
				continue
			}
			return Page{URL: raw, Content: text, Via: b.Name}
		}
		// No browser gave content: keep the plain HTTP result, which says why.
	}
	return p
}

// browserText turns a browser dump into page text. Rendered HTML goes through
// extract, the same as a plain HTTP page, and counts as nothing when extraction
// leaves almost nothing. Text from a browser is used as it is.
func browserText(b Browser, dump string, u *url.URL) string {
	if !b.HTML {
		return strings.TrimSpace(sanitize(dump))
	}
	text := strings.TrimSpace(sanitize(extract([]byte(dump), u)))
	if len([]rune(text)) < minContent {
		return ""
	}
	return text
}

func (r *Reader) get(target, accept string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)
	return r.Client.Do(req)
}

// robotsBlock returns why robots.txt forbids u, or "" if the page may be read.
// Per RFC 9309 a 4xx robots.txt means no restrictions; a 5xx, a 429 or a host
// that cannot be reached means the site must not be read.
func (r *Reader) robotsBlock(u *url.URL) string {
	const unavailable = "not read: robots.txt unavailable"
	resp, err := r.get(u.Scheme+"://"+u.Host+"/robots.txt", "text/plain")
	if err != nil {
		return unavailable + ": " + err.Error()
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
	case resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests:
		return ""
	default:
		return unavailable + ": HTTP " + resp.Status
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return unavailable + ": " + err.Error()
	}
	if !allowed(string(b), u.RequestURI()) {
		return "disallowed by robots.txt"
	}
	return ""
}

// fetch does the plain HTTP read. The bool asks for a browser.
func (r *Reader) fetch(u *url.URL) (Page, bool) {
	p := Page{URL: u.String()}
	resp, err := r.get(p.URL, "text/markdown, text/html;q=0.9, */*;q=0.8")
	if err != nil {
		p.Error = err.Error()
		return p, false
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusAccepted, http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		p.Blocked = true
		p.Error = "blocked: HTTP " + resp.Status
		if after := resp.Header.Get("Retry-After"); after != "" {
			p.Error += ", retry after " + after
		}
		// A 429 asks us to slow down, not to try another way in.
		return p, resp.StatusCode != http.StatusTooManyRequests
	default:
		p.Error = "HTTP " + resp.Status
		return p, false
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		p.Error = err.Error()
		return p, false
	}

	kind, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	switch {
	case kind == "text/markdown":
		p.Content, p.Via = string(body), "markdown"
	case kind == "text/html" || kind == "application/xhtml+xml":
		p.Content, p.Via = extract(body, resp.Request.URL), "extracted"
	case strings.HasPrefix(kind, "text/") || strings.HasSuffix(kind, "json") || strings.HasSuffix(kind, "xml"):
		p.Content, p.Via = string(body), "text"
	default:
		p.Error = fmt.Sprintf("unsupported content type %q", kind)
		return p, false
	}
	p.Content = strings.TrimSpace(sanitize(p.Content))

	// Short text can be a notice instead of the page. JSON and XML are data,
	// so the marker check does not apply to them.
	switch p.Via {
	case "extracted":
		if looksBlocked(p.Content) || looksBlocked(string(body[:min(len(body), 1500)])) {
			return Page{URL: p.URL, Blocked: true, Error: "blocked: anti-bot notice"}, true
		}
		if len([]rune(p.Content)) < minContent {
			p.Error = "almost empty"
			return p, true
		}
	case "markdown", "text":
		if looksBlocked(p.Content) && (kind == "text/markdown" || kind == "text/plain") {
			return Page{URL: p.URL, Blocked: true, Error: "blocked: anti-bot notice"}, true
		}
	}
	return p, false
}

func extract(body []byte, u *url.URL) string {
	res, err := trafilatura.Extract(bytes.NewReader(body), trafilatura.Options{
		OriginalURL: u, EnableFallback: true, IncludeLinks: true, ExcludeComments: true,
	})
	if err != nil || res == nil {
		return ""
	}
	if res.ContentNode != nil {
		if out, err := md.ConvertNode(res.ContentNode); err == nil {
			return string(out)
		}
	}
	return res.ContentText
}
