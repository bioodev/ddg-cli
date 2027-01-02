package search

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func openFixture(t *testing.T, name string) io.Reader {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReader(string(data))
}

func TestParsePage(t *testing.T) {
	tests := []struct {
		name        string
		fixture     string
		wantRows    int
		wantFirst   SearchResult
		wantErr     error
		wantCursorS string // expected "s" field of the cursor; "" means no cursor
	}{
		{
			name:     "resultado normal",
			fixture:  "lite-golang-p1.html",
			wantRows: 10,
			wantFirst: SearchResult{
				Index:       1,
				Title:       "The Go Programming Language",
				URL:         "https://go.dev/",
				Description: "Go is an open source programming language that makes it simple to build secure, scalable systems.",
			},
			wantCursorS: "10",
		},
		{
			name:        "segunda pagina con prev_form antes de next_form",
			fixture:     "lite-golang-p2.html",
			wantRows:    15,
			wantFirst:   SearchResult{Index: 1, URL: "https://golang.google.cn/"},
			wantCursorS: "25",
		},
		{
			name:    "challenge anti-bot",
			fixture: "lite-challenge.html",
			wantErr: ErrBlocked,
		},
		{
			name:     "sin resultados",
			fixture:  "lite-empty.html",
			wantRows: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, cursor, err := parsePage(openFixture(t, tt.fixture))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if len(rows) != tt.wantRows {
				t.Fatalf("rows = %d, want %d", len(rows), tt.wantRows)
			}
			if tt.wantRows > 0 {
				got := rows[0]
				if got.Index != tt.wantFirst.Index || got.URL != tt.wantFirst.URL {
					t.Errorf("first = %+v, want %+v", got, tt.wantFirst)
				}
				if tt.wantFirst.Title != "" && got.Title != tt.wantFirst.Title {
					t.Errorf("title = %q, want %q", got.Title, tt.wantFirst.Title)
				}
				if tt.wantFirst.Description != "" && got.Description != tt.wantFirst.Description {
					t.Errorf("description = %q, want %q", got.Description, tt.wantFirst.Description)
				}
				for i, r := range rows {
					if r.Index != i+1 {
						t.Errorf("rows[%d].Index = %d, want %d", i, r.Index, i+1)
					}
					if r.Title == "" || !strings.HasPrefix(r.URL, "http") {
						t.Errorf("rows[%d] incompleta: %+v", i, r)
					}
				}
			}
			if tt.wantCursorS == "" {
				if cursor != nil {
					t.Errorf("cursor = %v, want nil", cursor)
				}
				return
			}
			if got := cursor.Get("s"); got != tt.wantCursorS {
				t.Errorf("cursor s = %q, want %q", got, tt.wantCursorS)
			}
			if got := cursor.Get("q"); got != "golang" {
				t.Errorf("cursor q = %q, want golang", got)
			}
			if !strings.HasPrefix(cursor.Get("vqd"), "4-") {
				t.Errorf("cursor vqd = %q, want a 4-... token", cursor.Get("vqd"))
			}
		})
	}
}

func TestExtractResultURL(t *testing.T) {
	tests := []struct {
		name string
		href string
		want string
	}{
		{"redireccion uddg", "//duckduckgo.com/l/?uddg=https%3A%2F%2Fgo.dev%2Fdoc&rut=abc", "https://go.dev/doc"},
		{"enlace directo", "https://example.com/a", "https://example.com/a"},
		{"vacio", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractResultURL(tt.href); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// fakeDDG serves the fixtures: GET gives page 1, POST gives page 2 and records
// the cursor it received.
func fakeDDG(t *testing.T, gets, posts *atomic.Int32, cursor *url.Values, statusFirst int, firstFixture string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := firstFixture
		switch r.Method {
		case http.MethodGet:
			gets.Add(1)
			if statusFirst != http.StatusOK {
				w.WriteHeader(statusFirst)
			}
		case http.MethodPost:
			posts.Add(1)
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			*cursor = r.PostForm
			file = "lite-golang-p2.html"
		}
		data, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Error(err)
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTestSearcher(endpoint string) *Searcher {
	s := NewSearcher("wt-wt", -1, 0)
	s.Client = http.DefaultClient
	s.Endpoint = endpoint
	s.Delay = 0
	return s
}

func TestSearchPagination(t *testing.T) {
	var gets, posts atomic.Int32
	var cursor url.Values
	srv := fakeDDG(t, &gets, &posts, &cursor, http.StatusOK, "lite-golang-p1.html")

	s := newTestSearcher(srv.URL)
	results, err := s.Search("golang", 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 12 {
		t.Fatalf("results = %d, want 12", len(results))
	}
	if gets.Load() != 1 || posts.Load() != 1 {
		t.Errorf("GET=%d POST=%d, want 1 and 1", gets.Load(), posts.Load())
	}
	if cursor.Get("vqd") == "" || cursor.Get("s") != "10" || cursor.Get("q") != "golang" {
		t.Errorf("la segunda pagina no envio el cursor de next_form: %v", cursor)
	}
	for i, r := range results {
		if r.Index != i+1 {
			t.Errorf("results[%d].Index = %d, want %d", i, r.Index, i+1)
		}
	}
}

func TestSearchLimitStopsEarly(t *testing.T) {
	var gets, posts atomic.Int32
	var cursor url.Values
	srv := fakeDDG(t, &gets, &posts, &cursor, http.StatusOK, "lite-golang-p1.html")

	results, err := newTestSearcher(srv.URL).Search("golang", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 || posts.Load() != 0 {
		t.Errorf("results=%d POST=%d, want 3 and 0", len(results), posts.Load())
	}
}

func TestSearchFilterWalksPages(t *testing.T) {
	var gets, posts atomic.Int32
	var cursor url.Values
	srv := fakeDDG(t, &gets, &posts, &cursor, http.StatusOK, "lite-golang-p1.html")

	s := newTestSearcher(srv.URL)
	// Only the second fixture page has go.dev/ref/spec and go.dev/tour.
	f, err := BuildFilter("", "", "spec|tour", "")
	if err != nil {
		t.Fatal(err)
	}
	s.Filter = f
	results, err := s.Search("golang", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || posts.Load() != 1 {
		t.Fatalf("results=%d POST=%d, want 2 and 1", len(results), posts.Load())
	}
	if results[0].Index != 1 || results[1].Index != 2 {
		t.Errorf("indices = %d,%d, want 1,2", results[0].Index, results[1].Index)
	}
}

func TestSearchDedupe(t *testing.T) {
	// Both pages come from the same fixture, so every URL repeats.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := os.ReadFile("testdata/lite-golang-p1.html")
		w.Write(data)
	}))
	t.Cleanup(srv.Close)

	s := newTestSearcher(srv.URL)
	s.MaxPages = 3
	results, err := s.Search("golang", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 10 {
		t.Errorf("con dedupe: %d resultados, want 10", len(results))
	}

	s.NoDedupe = true
	results, err = s.Search("golang", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 30 {
		t.Errorf("sin dedupe: %d resultados, want 30", len(results))
	}
}

func TestSearchDateFilterSentAsDF(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query().Get("df")
		data, _ := os.ReadFile("testdata/lite-empty.html")
		w.Write(data)
	}))
	t.Cleanup(srv.Close)

	s := newTestSearcher(srv.URL)
	s.DateFilter = "2023-01-01..2023-12-31"
	if _, err := s.Search("x", 1); err != nil {
		t.Fatal(err)
	}
	if got != "2023-01-01..2023-12-31" {
		t.Errorf("df = %q", got)
	}
}

func TestSearchErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		fixture string
		wantErr error
		anyErr  bool
	}{
		{"HTTP 202 es challenge", http.StatusAccepted, "lite-golang-p1.html", ErrBlocked, false},
		{"pagina challenge con 200", http.StatusOK, "lite-challenge.html", ErrBlocked, false},
		{"HTTP 500", http.StatusInternalServerError, "lite-golang-p1.html", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gets, posts atomic.Int32
			var cursor url.Values
			srv := fakeDDG(t, &gets, &posts, &cursor, tt.status, tt.fixture)
			results, err := newTestSearcher(srv.URL).Search("golang", 5)
			if len(results) != 0 {
				t.Errorf("results = %d, want 0", len(results))
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.anyErr && (err == nil || errors.Is(err, ErrBlocked)) {
				t.Errorf("err = %v, want a non-blocked error", err)
			}
		})
	}
}

func TestSearchPartialResultsOnLaterFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		data, _ := os.ReadFile("testdata/lite-golang-p1.html")
		w.Write(data)
	}))
	t.Cleanup(srv.Close)

	results, err := newTestSearcher(srv.URL).Search("golang", 20)
	if !errors.Is(err, ErrBlocked) {
		t.Fatalf("err = %v, want ErrBlocked", err)
	}
	if len(results) != 10 {
		t.Errorf("results = %d, want the 10 already collected", len(results))
	}
}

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

func TestParsePageSkipsSponsored(t *testing.T) {
	rows, _, err := parsePage(openFixture(t, "lite-sponsored.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d results, want 2 organic ones", len(rows))
	}
	for i, want := range []string{"money.usnews.com", "www.aarp.org"} {
		if !strings.Contains(rows[i].URL, "//"+want+"/") {
			t.Errorf("result %d: got %s, want %s", i+1, rows[i].URL, want)
		}
		if rows[i].Index != i+1 {
			t.Errorf("result %d: got index %d", i+1, rows[i].Index)
		}
		if rows[i].Description == "" {
			t.Errorf("result %d: empty description", i+1)
		}
	}
}
