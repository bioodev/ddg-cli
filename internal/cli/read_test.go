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

func TestReadMixedArgsIsUsageError(t *testing.T) {
	// parseFlags only: a mixed read must fail before any search or read runs.
	_, err := parseFlags([]string{"read", "https://go.dev/blog/context", "the docs"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "read") {
		t.Fatalf("read con URLs y texto debe ser error de uso: %v", err)
	}
}
