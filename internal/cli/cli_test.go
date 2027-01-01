package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bioodev/ddg-cli/internal/search"
)

var sampleResults = []search.SearchResult{
	{Index: 1, Title: "Go [lang] | home", URL: "https://go.dev/", Description: "Open source language"},
	{Index: 2, Title: "Spec", URL: "https://go.dev/ref/spec"},
}

func render(t *testing.T, opts options, useColor bool) string {
	t.Helper()
	var buf bytes.Buffer
	if err := writeResults(&buf, sampleResults, nil, opts, useColor); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestWriteResultsFormats(t *testing.T) {
	tests := []struct {
		name  string
		opts  options
		color bool
		want  string
	}{
		{
			name: "texto completo",
			want: "1.\tGo [lang] | home\n\tURL: https://go.dev/\n\tDescription: Open source language\n\n" +
				"2.\tSpec\n\tURL: https://go.dev/ref/spec\n\n",
		},
		{
			name: "minimal",
			opts: options{minimal: true},
			want: "1.\tGo [lang] | home\n\tURL: https://go.dev/\n\n2.\tSpec\n\tURL: https://go.dev/ref/spec\n\n",
		},
		{
			name: "solo URLs",
			opts: options{urlsOnly: true},
			want: "https://go.dev/\nhttps://go.dev/ref/spec\n",
		},
		{
			name: "markdown con escapes",
			opts: options{markdown: true},
			want: "1. [Go \\[lang\\] \\| home](https://go.dev/)\n   Open source language\n\n2. [Spec](https://go.dev/ref/spec)\n\n",
		},
		{
			name: "markdown minimal omite descripcion",
			opts: options{markdown: true, minimal: true},
			want: "1. [Go \\[lang\\] \\| home](https://go.dev/)\n\n2. [Spec](https://go.dev/ref/spec)\n\n",
		},
		{
			name:  "color en terminal",
			opts:  options{minimal: true},
			color: true,
			want: "1.\t\x1b[1mGo [lang] | home\x1b[0m\n\t\x1b[2mURL\x1b[0m: \x1b[36mhttps://go.dev/\x1b[0m\n\n" +
				"2.\t\x1b[1mSpec\x1b[0m\n\t\x1b[2mURL\x1b[0m: \x1b[36mhttps://go.dev/ref/spec\x1b[0m\n\n",
		},
		{
			name:  "JSON ignora el color",
			opts:  options{jsonOutput: true},
			color: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.opts, tt.color)
			if tt.opts.jsonOutput {
				if strings.Contains(got, "\x1b") {
					t.Error("el JSON no debe llevar escapes ANSI")
				}
				return
			}
			if got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestWriteJSONLowercaseKeys(t *testing.T) {
	out := render(t, options{jsonOutput: true}, false)

	var generic []map[string]any
	if err := json.Unmarshal([]byte(out), &generic); err != nil {
		t.Fatalf("JSON invalido: %v\n%s", err, out)
	}
	if len(generic) != 2 {
		t.Fatalf("len = %d, want 2", len(generic))
	}
	for _, key := range []string{"index", "title", "url", "description"} {
		if _, ok := generic[0][key]; !ok {
			t.Errorf("falta la clave %q en %v", key, generic[0])
		}
	}
	for key := range generic[0] {
		if key != strings.ToLower(key) {
			t.Errorf("clave con mayusculas: %q", key)
		}
	}

	var back []search.SearchResult
	if err := json.Unmarshal([]byte(out), &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, sampleResults) {
		t.Errorf("ida y vuelta distinta: %+v", back)
	}
}

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		check func(t *testing.T, o options)
	}{
		{"consulta simple", []string{"golang"}, func(t *testing.T, o options) {
			if o.queries[0] != "golang" || o.limit != 10 || o.pages != search.DefaultMaxPages || o.region != "wt-wt" || o.timeout != 15*time.Second {
				t.Errorf("valores por defecto incorrectos: %+v", o)
			}
		}},
		{"flags antes de la consulta", []string{"-n", "5", "-u", "rust", "async"}, func(t *testing.T, o options) {
			if o.limit != 5 || !o.urlsOnly || o.queries[0] != "rust async" {
				t.Errorf("%+v", o)
			}
		}},
		{"flags despues de la consulta", []string{"rust", "async", "-n", "5", "-u"}, func(t *testing.T, o options) {
			if o.limit != 5 || !o.urlsOnly || o.queries[0] != "rust async" {
				t.Errorf("%+v", o)
			}
		}},
		{"flags mezclados con la consulta", []string{"rust", "-x", "github.com", "async", "-j"}, func(t *testing.T, o options) {
			if !o.jsonOutput || o.queries[0] != "rust async" || o.filter == nil || !reflect.DeepEqual(o.filter.ExcludeDomains, []string{"github.com"}) {
				t.Errorf("%+v", o)
			}
		}},
		{"forma --flag=valor", []string{"golang", "--limit=7", "-region=cl-es"}, func(t *testing.T, o options) {
			if o.limit != 7 || o.region != "cl-es" || o.queries[0] != "golang" {
				t.Errorf("%+v", o)
			}
		}},
		{"alias largos y cortos", []string{"-l", "3", "-p", "2", "-kl", "us-en", "-kp", "1", "q"}, func(t *testing.T, o options) {
			if o.limit != 3 || o.pages != 2 || o.region != "us-en" || o.safeSearch != 1 {
				t.Errorf("%+v", o)
			}
		}},
		{"operador de busqueda se queda en la consulta", []string{"rust", "-site:github.com", "-n", "2"}, func(t *testing.T, o options) {
			if o.queries[0] != "rust -site:github.com" || o.limit != 2 {
				t.Errorf("%+v", o)
			}
		}},
		{"operador al inicio de la consulta", []string{"-site:go.dev", "generics"}, func(t *testing.T, o options) {
			if o.queries[0] != "-site:go.dev generics" {
				t.Errorf("query = %q", o.queries[0])
			}
		}},
		{"-- fuerza consulta", []string{"-n", "2", "--", "-u", "x"}, func(t *testing.T, o options) {
			if o.queries[0] != "-u x" || o.urlsOnly || o.limit != 2 {
				t.Errorf("%+v", o)
			}
		}},
		{"filtros y fecha", []string{"-d", "go.dev", "-g", "spec", "-df", "y", "golang"}, func(t *testing.T, o options) {
			if o.filter == nil || !reflect.DeepEqual(o.filter.OnlyDomains, []string{"go.dev"}) || o.filter.IncludePattern == nil || o.dateFilter != "y" {
				t.Errorf("%+v", o)
			}
		}},
		{"since y until", []string{"golang", "-since", "2023-01-01", "-until", "2023-12-31"}, func(t *testing.T, o options) {
			if o.dateFilter != "2023-01-01..2023-12-31" {
				t.Errorf("dateFilter = %q", o.dateFilter)
			}
		}},
		{"version sin consulta", []string{"-version"}, func(t *testing.T, o options) {
			if !o.showVersion {
				t.Error("showVersion deberia ser true")
			}
		}},
		{"timeout", []string{"-timeout", "3", "x"}, func(t *testing.T, o options) {
			if o.timeout != 3*time.Second {
				t.Errorf("timeout = %v", o.timeout)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o, err := parseFlags(tt.args, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			tt.check(t, o)
		})
	}
}

func TestParseFlagsErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"sin consulta", nil},
		{"limit cero", []string{"-n", "0", "x"}},
		{"pages negativo", []string{"-p", "-1", "x"}},
		{"timeout cero", []string{"-timeout", "0", "x"}},
		{"regex invalida", []string{"-g", "(", "x"}},
		{"fecha invalida", []string{"-df", "3w", "x"}},
		{"df con since", []string{"-df", "y", "-since", "2023-01-01", "x"}},
		{"valor no numerico", []string{"-n", "abc", "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseFlags(tt.args, io.Discard); err == nil {
				t.Error("esperaba error")
			}
		})
	}
}

func TestSplitArgs(t *testing.T) {
	takes := map[string]bool{"n": true, "u": false}
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"flag con valor al final", []string{"q", "-n", "3"}, []string{"-n", "3", "--", "q"}},
		{"desconocido queda en la consulta", []string{"-site:x.com", "q"}, []string{"--", "-site:x.com", "q"}},
		{"guion solo es posicional", []string{"-", "q"}, []string{"--", "-", "q"}},
		{"igual con flag desconocido", []string{"-foo=bar", "q"}, []string{"--", "-foo=bar", "q"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := splitArgs(tt.args, takes); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// serve returns a configure hook that points the Searcher at a test server
// answering with the given status and fixture.
func serve(t *testing.T, status int, fixture string) func(*search.Searcher) {
	t.Helper()
	data, err := os.ReadFile("../search/testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return func(s *search.Searcher) {
		s.Endpoint = srv.URL
		s.Delay = 0
	}
}

func TestRunExitCodes(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		status     int
		fixture    string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"exito", []string{"-u", "-n", "2", "golang"}, 200, "lite-golang-p1.html", exitOK, "https://go.dev/\nhttps://en.wikipedia.org/wiki/Go_(programming_language)\n", ""},
		{"sin resultados sale con 0", []string{"nada"}, 200, "lite-empty.html", exitOK, "", "No results found."},
		{"challenge sale con 3", []string{"golang"}, 200, "lite-challenge.html", exitBlocked, "", "anti-bot challenge"},
		{"HTTP 202 sale con 3", []string{"golang"}, 202, "lite-golang-p1.html", exitBlocked, "", "wait a minute"},
		{"HTTP 500 sale con 1", []string{"golang"}, 500, "lite-golang-p1.html", exitError, "", "unexpected HTTP status"},
		{"uso incorrecto sale con 2", []string{"-n", "0", "golang"}, 200, "lite-golang-p1.html", exitUsage, "", "-limit must be"},
		{"sin consulta sale con 2", nil, 200, "lite-golang-p1.html", exitUsage, "", "missing query"},
		{"flag sin valor", []string{"-n"}, 200, "lite-golang-p1.html", exitUsage, "", ""},
		{"version", []string{"-version"}, 200, "lite-golang-p1.html", exitOK, "ddg-cli " + forkVersion, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr, serve(t, tt.status, tt.fixture))
			if code != tt.wantCode {
				t.Errorf("code = %d, want %d (stderr: %s)", code, tt.wantCode, stderr.String())
			}
			if !strings.HasPrefix(stdout.String(), tt.wantStdout) || (tt.wantStdout == "" && stdout.Len() != 0) {
				t.Errorf("stdout = %q, want prefix %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

func TestRunBlockedAfterPartialResults(t *testing.T) {
	// Page 1 works, the pagination POST is challenged: results are printed and
	// the exit code is still 3.
	data, _ := os.ReadFile("../search/testdata/lite-golang-p1.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)

	var stdout, stderr bytes.Buffer
	code := run([]string{"-u", "-n", "20", "golang"}, &stdout, &stderr, func(s *search.Searcher) {
		s.Endpoint = srv.URL
		s.Delay = 0
	})
	if code != exitBlocked {
		t.Errorf("code = %d, want %d", code, exitBlocked)
	}
	if lines := strings.Count(stdout.String(), "\n"); lines != 10 {
		t.Errorf("stdout tiene %d lineas, want 10", lines)
	}
}

func TestRunJSONAndFilters(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"golang", "-j", "-n", "50", "-p", "1", "-d", "go.dev", "-G", "install"}, &stdout, &stderr, serve(t, 200, "lite-golang-p1.html"))
	if code != exitOK {
		t.Fatalf("code = %d: %s", code, stderr.String())
	}
	var got []search.SearchResult
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	// Page 1 has go.dev/ and go.dev/doc/install and pkg.go.dev/std. -G drops install.
	if len(got) != 2 || got[0].URL != "https://go.dev/" || got[1].URL != "https://pkg.go.dev/std" {
		t.Errorf("got %+v", got)
	}
	if got[1].Index != 2 {
		t.Errorf("el indice debe contar solo coincidencias: %d", got[1].Index)
	}
}

func TestVersion(t *testing.T) {
	if v := version(); !strings.HasPrefix(v, forkVersion) && !strings.HasPrefix(v, buildVersion) {
		t.Errorf("version() = %q", v)
	}
}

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

func TestHelpFlagsPrintHelpWithoutSearch(t *testing.T) {
	for _, arg := range []string{"-h", "-help", "--help"} {
		t.Run(arg, func(t *testing.T) {
			hits := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				w.WriteHeader(500)
			}))
			defer srv.Close()
			var out, errOut bytes.Buffer
			code := run([]string{arg}, &out, &errOut, func(s *search.Searcher) {
				s.Endpoint = srv.URL
				s.Delay = 0
			})
			if code != exitOK {
				t.Fatalf("exit %d, quería %d: %s", code, exitOK, errOut.String())
			}
			if hits != 0 {
				t.Fatalf("la ayuda no debe hacer peticiones de red (%d)", hits)
			}
			if !strings.Contains(errOut.String(), "Usage:") {
				t.Fatalf("falta la ayuda: %q", errOut.String())
			}
		})
	}
}

func TestSiteOperatorIsStillQuery(t *testing.T) {
	opts, err := parseFlags([]string{"-site:example.com", "golang"}, io.Discard)
	if err != nil || len(opts.queries) != 1 || opts.queries[0] != "-site:example.com golang" {
		t.Fatalf("%+v %v", opts.queries, err)
	}
}
