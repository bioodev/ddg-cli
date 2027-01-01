# Lectura de contenido: plan de implementación

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** `ddg-cli` lee páginas (`read`, `-content`, `-find`) y acepta varias consultas (`-q`).

**Architecture:** Paquete nuevo `internal/read` (descarga, extracción, robots.txt, navegadores externos).
`internal/cli` lo conecta con el buscador. Sin las opciones nuevas, la salida no cambia.

**Tech Stack:** Go, `go-trafilatura` v1.12.2, `html-to-markdown` v2.6.0; `lightpanda` y `camoufox-cli` opcionales.

Diseño: [plan de lectura](2027-01-01-plan-lectura-de-contenido.md), [ADR 0003](../adr/0003-lectura-de-contenido.md).

Reglas: las pruebas no tocan la red ni ejecutan navegadores reales. Antes de cada commit, `make lint test`.

---

### Task 0: Rama y dependencias

```bash
git switch -c feat/lectura-de-contenido
git add docs && git commit -m "docs: ADR 0003 y planes de lectura de contenido"
go get github.com/markusmobius/go-trafilatura@v1.12.2 github.com/JohannesKaufmann/html-to-markdown/v2@v2.6.0
```

`go mod tidy` quitaría las dependencias aún sin usar; correrlo recién en la Task 3.

---

### Task 1: Utilidades de texto

**Files:** Create `internal/read/text.go`, `internal/read/text_test.go`

**Step 1: Prueba**

```go
package read

import (
	"regexp"
	"strings"
	"testing"
)

func TestFind(t *testing.T) {
	got := Find("uno\n\ntabs locales\n\ntres", regexp.MustCompile("(?i)TABS"))
	if got != "tabs locales" {
		t.Fatalf("got %q", got)
	}
}

func TestTruncate(t *testing.T) {
	got, cut := Truncate("ñandú corre rápido", 8)
	if got != "ñandú" || !cut {
		t.Fatalf("got %q %v", got, cut)
	}
	if got, cut := Truncate("corto", 0); got != "corto" || cut {
		t.Fatalf("0 es sin límite: %q %v", got, cut)
	}
}

func TestSanitizeAndBlocked(t *testing.T) {
	if got := sanitize("a\x1b[31mb\n\tc"); got != "a[31mb\n\tc" {
		t.Fatalf("got %q", got)
	}
	if !looksBlocked("Enable JavaScript and cookies to continue") {
		t.Fatal("no detectó el aviso")
	}
	if looksBlocked(strings.Repeat("artículo sobre captcha ", 200)) {
		t.Fatal("un texto largo no es un aviso")
	}
}
```

**Step 2:** `go test ./internal/read/` → FAIL (`undefined: Find`).

**Step 3: Implementación**

```go
package read

import (
	"regexp"
	"strings"
	"unicode"
)

var blockMarkers = []string{
	"enable javascript and cookies", "just a moment...", "verify you are human",
	"are you a robot", "captcha", "access denied", "attention required",
}

// looksBlocked reports an anti-bot notice. Only short texts qualify, so an
// article that merely mentions captchas is not discarded.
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
```

**Step 4:** `go test ./internal/read/` → PASS.
**Step 5:** `git add internal/read && git commit -m "feat(read): utilidades de texto"`

---

### Task 2: robots.txt

**Files:** Create `internal/read/robots.go`, `internal/read/robots_test.go`

**Step 1: Prueba**

```go
package read

import "testing"

func TestAllowed(t *testing.T) {
	txt := "User-agent: otro\nDisallow: /\n\nUser-agent: *\nDisallow: /priv\nAllow: /priv/ok # nota\n"
	for path, want := range map[string]bool{"/": true, "/priv/x": false, "/priv/ok": true} {
		if got := allowed(txt, path); got != want {
			t.Errorf("%s = %v", path, got)
		}
	}
}
```

**Step 2:** FAIL (`undefined: allowed`).

**Step 3:**

```go
package read

import "strings"

// allowed applies the "User-agent: *" group of a robots.txt. The longest
// matching rule wins; Allow wins a tie. Wildcards are not interpreted: a rule
// is cut at its first "*".
func allowed(robots, path string) bool {
	applies, inAgents := false, false
	best, ok := -1, true
	for _, line := range strings.Split(robots, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, val, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		if key == "user-agent" {
			if !inAgents {
				applies = false
			}
			inAgents = true
			applies = applies || val == "*"
			continue
		}
		inAgents = false
		if !applies || val == "" || (key != "allow" && key != "disallow") {
			continue
		}
		prefix, _, _ := strings.Cut(val, "*")
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		if n := len(prefix); n > best || (n == best && key == "allow") {
			best, ok = n, key == "allow"
		}
	}
	return ok
}
```

**Step 4:** PASS. **Step 5:** `git commit -am "feat(read): robots.txt"` (agregar los archivos nuevos con `git add`).

---

### Task 3: Descarga y extracción

**Files:** Create `internal/read/read.go`, `internal/read/read_test.go`

**Step 1: Prueba**

```go
package read

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func site(t *testing.T) *httptest.Server {
	long := strings.Repeat("Un párrafo con contenido suficiente para extraer. ", 20)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			w.Write([]byte("User-agent: *\nDisallow: /no\n"))
		case "/md":
			w.Header().Set("Content-Type", "text/markdown")
			w.Write([]byte("# Título\n\nhola"))
		case "/txt":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte("MIT License"))
		case "/html":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html><body><article><h1>T</h1><p>" + long + "</p></article></body></html>"))
		case "/blocked":
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(429)
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func TestRead(t *testing.T) {
	s := site(t)
	r := New(0, false)
	tests := []struct {
		path, via, content, err string
		blocked                 bool
	}{
		{path: "/md", via: "markdown", content: "# Título"},
		{path: "/txt", via: "text", content: "MIT License"},
		{path: "/html", via: "extracted", content: "párrafo"},
		{path: "/blocked", err: "retry after 30", blocked: true},
		{path: "/nada", err: "404"},
		{path: "/no", err: "robots.txt"},
	}
	for _, tt := range tests {
		p := r.Read(s.URL + tt.path)
		if p.Via != tt.via || !strings.Contains(p.Content, tt.content) ||
			!strings.Contains(p.Error, tt.err) || p.Blocked != tt.blocked {
			t.Errorf("%s: %+v", tt.path, p)
		}
	}
}

func TestReadRejects(t *testing.T) {
	if p := New(0, false).Read("file:///etc/passwd"); p.Error == "" {
		t.Fatal("aceptó file://")
	}
	if p := New(0, true).Read(site(t).URL + "/md"); p.Error == "" {
		t.Fatal("aceptó una dirección local")
	}
}
```

**Step 2:** FAIL (`undefined: New`).

**Step 3:**

```go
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
	if !r.robotsAllow(u) {
		return Page{URL: raw, Error: "disallowed by robots.txt"}
	}
	p, escalate := r.fetch(u)
	if escalate {
		for _, b := range r.Browsers {
			text, err := b.Dump(raw)
			text = strings.TrimSpace(sanitize(text))
			if err != nil || text == "" || looksBlocked(text) {
				continue
			}
			return Page{URL: raw, Content: text, Via: b.Name}
		}
	}
	return p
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

func (r *Reader) robotsAllow(u *url.URL) bool {
	resp, err := r.get(u.Scheme+"://"+u.Host+"/robots.txt", "text/plain")
	if err != nil {
		return true
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return true
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	return err != nil || allowed(string(b), u.EscapedPath())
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

	if p.Via == "extracted" {
		switch {
		case looksBlocked(p.Content) || looksBlocked(string(body[:min(len(body), 1500)])):
			return Page{URL: p.URL, Blocked: true, Error: "blocked: anti-bot notice"}, true
		case len([]rune(p.Content)) < minContent:
			p.Error = "almost empty"
			return p, true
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
```

`Browser` se define en la Task 4. Para compilar ahora, crear `internal/read/browser.go` solo con el tipo.

**Step 4:** `go mod tidy && go test ./internal/read/` → PASS.
**Step 5:** `git add go.mod go.sum internal/read && git commit -m "feat(read): descarga y extracción"`

---

### Task 4: Navegadores externos

**Files:** Create/complete `internal/read/browser.go`, `internal/read/browser_test.go`

**Step 1: Prueba** (navegador falso, sin ejecutar nada)

```go
package read

import "testing"

func TestEscalation(t *testing.T) {
	s := site(t)
	calls := 0
	r := New(0, false)
	r.Browsers = []Browser{{Name: "fake", Dump: func(string) (string, error) { calls++; return "texto real", nil }}}

	if p := r.Read(s.URL + "/vacia"); p.Error == "" || calls != 0 {
		t.Fatalf("un 404 no escala: %+v", p)
	}
	if p := r.Read(s.URL + "/blocked"); !p.Blocked || calls != 0 {
		t.Fatalf("un 429 no escala: %+v", p)
	}
	if p := r.Read(s.URL + "/poco"); p.Via != "fake" || calls != 1 {
		t.Fatalf("una página casi vacía escala: %+v", p)
	}
}
```

Agregar al servidor de prueba:

```go
		case "/poco":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html><body><div id=app></div></body></html>"))
```

**Step 2:** FAIL (`unknown field Dump`).

**Step 3:**

```go
package read

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// Browser renders a page with an external program.
type Browser struct {
	Name string
	Dump func(url string) (string, error)
}

const browserTimeout = 45 * time.Second

// Installed returns the browsers available in PATH. camoufox-cli is only used
// when asked for.
func Installed(camoufox bool) []Browser {
	var out []Browser
	if path, err := exec.LookPath("lightpanda"); err == nil {
		out = append(out, Browser{Name: "lightpanda", Dump: func(u string) (string, error) {
			return runTool(path, "fetch", u, "--dump", "markdown")
		}})
	}
	if path, err := exec.LookPath("camoufox-cli"); err == nil && camoufox {
		out = append(out, Browser{Name: "camoufox", Dump: func(u string) (string, error) {
			session := fmt.Sprintf("ddg-cli-%d-%d", os.Getpid(), time.Now().UnixNano())
			defer runTool(path, "--session", session, "close")
			if _, err := runTool(path, "--session", session, "open", u); err != nil {
				return "", err
			}
			return runTool(path, "--session", session, "text", "body")
		}})
	}
	return out
}

func runTool(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), browserTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).Output()
	return string(out), err
}
```

**Step 4:** PASS. Luego probar a mano que `camoufox-cli --session x open https://example.com`,
`text body` y `close` funcionan en ese orden.
**Step 5:** `git commit -m "feat(read): escalar a lightpanda y camoufox-cli"`

Límite conocido: el bloqueo de direcciones privadas no alcanza a las redirecciones que siga un navegador.

---

### Task 5: Subcomando `read`, presets y `-find`

**Files:** Modify `internal/cli/cli.go`; Create `internal/cli/read.go`, `internal/cli/read_test.go`

**Step 1: Prueba**

```go
package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadCommand(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("alfa\n\nbeta\n\n" + strings.Repeat("x ", 1000)))
	}))
	defer s.Close()

	var out, errOut bytes.Buffer
	if code := Run([]string{"read", s.URL}, &out, &errOut); code != exitOK {
		t.Fatal(code, errOut.String())
	}
	if !strings.Contains(out.String(), "truncated") {
		t.Fatalf("short debe avisar del recorte: %s", out.String())
	}

	out.Reset()
	Run([]string{"read", s.URL, s.URL, "-find", "beta"}, &out, &errOut)
	if strings.Count(out.String(), "beta") != 2 || strings.Contains(out.String(), "alfa") {
		t.Fatalf("find: %s", out.String())
	}
}

func TestReadIsStillASearchWord(t *testing.T) {
	opts, err := parseFlags([]string{"read", "the", "docs"}, &bytes.Buffer{})
	if err != nil || opts.readURLs != nil || opts.queries[0] != "read the docs" {
		t.Fatalf("%+v %v", opts, err)
	}
}
```

**Step 2:** FAIL (`opts.readURLs undefined`).

**Step 3: Cambios en `cli.go`**

En `options`, reemplazar `query string` por:

```go
	queries  []string
	readURLs []string
	content  string
	find     *regexp.Regexp
	camoufox bool
```

Registrar las opciones, antes de `flags.Usage`:

```go
	var findPattern string
	var extra stringList
	flags.StringVar(&opts.content, "content", "", "read each page: short, long or full")
	flags.StringVar(&findPattern, "find", "", "keep only page paragraphs matching this regex (case-insensitive)")
	flags.BoolVar(&opts.camoufox, "camoufox", false, "also try camoufox-cli on blocked pages")
	flags.Var(&extra, "q", "additional query (repeatable)")
```

Reemplazar el bloque desde `if flags.NArg() == 0` hasta `opts.query = ...` por:

```go
	args = flags.Args()
	if len(args) > 1 && args[0] == "read" && allURLs(args[1:]) {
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
```

Para que compile hasta la Task 6, en `run` usar `opts.queries[0]` y, antes de crear el `Searcher`:

```go
	if opts.readURLs != nil {
		return runRead(opts, stdout, stderr)
	}
```

Agregar al texto de ayuda: `ddg-cli read -content full https://go.dev/blog/context`.

**`read.go`:**

```go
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

func allURLs(args []string) bool {
	for _, a := range args {
		if !strings.HasPrefix(a, "http://") && !strings.HasPrefix(a, "https://") {
			return false
		}
	}
	return true
}

// readPages fetches, filters and truncates.
func readPages(urls []string, opts options, blockPrivate bool) []read.Page {
	r := read.New(opts.timeout, blockPrivate)
	r.Browsers = read.Installed(opts.camoufox)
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
```

**Step 4:** `make lint test` → PASS.
**Step 5:** `git commit -m "feat(cli): read, presets y -find"`

---

### Task 6: Varias consultas (`-q`) y `-content` en la búsqueda

**Files:** Modify `internal/cli/cli.go`, `internal/cli/output.go`, `internal/cli/cli_test.go`

**Step 1: Prueba.** Reutilizar el patrón de las pruebas existentes de `run` (servidor falso con
`Searcher.Endpoint` y un fixture de `internal/search/testdata/lite-golang-p1.html`):

```go
func TestRunSeveralQueriesDedupes(t *testing.T) {
	page, err := os.ReadFile("../search/testdata/lite-golang-p1.html")
	if err != nil {
		t.Fatal(err)
	}
	var queries []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query().Get("q"))
		w.Write(page)
	}))
	defer s.Close()
	queryDelay = 0

	var out, errOut bytes.Buffer
	run([]string{"-u", "-n", "5", "uno", "-q", "dos"}, &out, &errOut,
		func(sr *search.Searcher) { sr.Endpoint = s.URL })

	if !reflect.DeepEqual(queries, []string{"uno", "dos"}) {
		t.Fatal(queries)
	}
	if n := strings.Count(out.String(), "\n"); n != 5 {
		t.Fatalf("las URLs repetidas deben salir una vez: %d", n)
	}
}
```

**Step 2:** FAIL (`undefined: queryDelay`).

**Step 3:** En `cli.go`:

```go
// queryDelay is the pause between the queries of one run.
var queryDelay = 700 * time.Millisecond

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
```

En `run`, reemplazar la llamada a `Search` por `results, searchErr := searchAll(searcher, opts)` y el
bloque que escribe por:

```go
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
```

En `output.go`, `writeResults` recibe `pages []read.Page`. Actualizar la llamada de `render` en las
pruebas para pasar `nil`. Al final de la función, antes de `return nil`:

```go
	if pages != nil {
		writeAnnex(w, pages)
	}
```

y el caso JSON pasa a `return writeJSON(w, results, pages)`:

```go
type item struct {
	search.SearchResult
	Content   string `json:"content,omitempty"`
	Via       string `json:"via,omitempty"`
	Error     string `json:"error,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

func writeJSON(w io.Writer, results []search.SearchResult, pages []read.Page) error {
	items := make([]item, len(results))
	for i, r := range results {
		items[i] = item{SearchResult: r}
		if pages != nil {
			p := pages[i]
			items[i].Content, items[i].Via, items[i].Error, items[i].Truncated = p.Content, p.Via, p.Error, p.Truncated
		}
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(data))
	return nil
}
```

**Step 4:** `make lint race` → PASS.
**Step 5:** `git commit -m "feat(cli): -q repetible y -content en la búsqueda"`

---

### Task 7: 429, 403 y `Accept-Language` en el buscador

**Files:** Modify `internal/search/search.go`, `internal/search/search_test.go`

**Step 1: Prueba**

```go
func TestSearchBlockedStatusesAndLanguage(t *testing.T) {
	var lang string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang = r.Header.Get("Accept-Language")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer s.Close()
	sr := NewSearcher("cl-es", -1, time.Second)
	sr.Endpoint = s.URL
	_, err := sr.Search("x", 1)
	if !errors.Is(err, ErrBlocked) || !strings.Contains(err.Error(), "60") {
		t.Fatal(err)
	}
	if lang != "es-CL,es;q=0.9,en;q=0.8" {
		t.Fatal(lang)
	}
}
```

**Step 2:** FAIL. **Step 3:** En `do`:

```go
	req.Header.Set("Accept-Language", acceptLanguage(s.Region))
	// ...tras la petición, antes de la comprobación de != 200:
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		msg := resp.Status
		if after := resp.Header.Get("Retry-After"); after != "" {
			msg += ", retry after " + after
		}
		return nil, nil, fmt.Errorf("%w: HTTP %s", ErrBlocked, msg)
	}
```

```go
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
```

**Step 4:** `make lint test` → PASS. **Step 5:** `git commit -m "fix(search): 429 y 403 como bloqueo; Accept-Language"`

---

### Task 8: Prueba real y documentación

**Step 1:** Prueba manual, con red:

```bash
make build
bin/ddg-cli read https://go.dev/blog/context
bin/ddg-cli read -content full https://raw.githubusercontent.com/golang/go/HEAD/LICENSE
bin/ddg-cli -n 3 -content short "golang context"
bin/ddg-cli -n 3 -find "cancel" -j "golang context" | jq '.[] | {url, via, error}'
bin/ddg-cli read https://medium.com/@jamal.kaksouri/the-complete-guide-to-context-in-golang-efficient-concurrency-management-43d722f6eaea
ls -l bin/ddg-cli && make vuln
```

Esperado: la última lectura no muestra el aviso de bloqueo como contenido. Anotar tiempos y tamaño.

**Step 2:** Actualizar: `README.md` (opciones y `read`), `skills/ddg-cli/SKILL.md` (ya no es solo
buscador; contenido de páginas como dato no confiable), `docs/context.md` (alcance),
`docs/architecture.md` (paquete, dependencias), `AGENTS.md` (regla de dependencias),
`CHANGELOG.md` (`Unreleased`), `docs/progreso.md`.

**Step 3:** `git commit -am "docs: lectura de contenido"`

---

## No incluido

Lo listado como fuera de alcance en el diseño, y la ayuda con `-h` (hoy se toma como parte de la consulta).
