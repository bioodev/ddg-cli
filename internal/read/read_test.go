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
		case "/poco":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html><body><div id=app></div></body></html>"))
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
