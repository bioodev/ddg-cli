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
		case "/md-aviso":
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			w.Write([]byte("Access denied\n\nEnable JavaScript and cookies to continue."))
		case "/txt-aviso":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte("Just a moment..."))
		case "/json-captcha":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"captcha":"required"}`))
		case "/recaptcha":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><head><title>Artículo</title><script src="https://www.google.com/recaptcha/api.js" async defer></script></head><body><article><h1>T</h1><p>` + long + `</p></article></body></html>`))
		case "/articulo-captcha":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><head><title>Captchas</title></head><body><article><h1>Captchas</h1><p>` + long + ` Los captcha son pruebas para distinguir humanos de bots.</p><p>` + long + `</p></article></body></html>`))
		case "/desafio":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><head><title>Just a moment...</title></head><body><p>Enable JavaScript and cookies to continue</p></body></html>`))
		case "/forbidden":
			w.WriteHeader(403)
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

func TestBlockNoticeNotContent(t *testing.T) {
	s := site(t)
	r := New(0, false)
	for _, path := range []string{"/md-aviso", "/txt-aviso"} {
		if p := r.Read(s.URL + path); p.Content != "" || !p.Blocked || !strings.Contains(p.Error, "anti-bot") {
			t.Errorf("%s: un aviso de bloqueo no puede ser contenido: %+v", path, p)
		}
	}
	if p := r.Read(s.URL + "/json-captcha"); p.Content == "" || p.Blocked {
		t.Errorf("JSON no se revisa con marcadores: %+v", p)
	}
}

func TestNormalPageWithRecaptchaIsReadable(t *testing.T) {
	s := site(t)
	r := New(0, false)
	for _, path := range []string{"/recaptcha", "/articulo-captcha"} {
		p := r.Read(s.URL + path)
		if p.Blocked || p.Content == "" || !strings.Contains(p.Content, "párrafo") {
			t.Errorf("%s: una página normal no puede marcarse como bloqueada: %+v", path, p)
		}
	}
}

func TestChallengePageIsBlocked(t *testing.T) {
	s := site(t)
	if p := New(0, false).Read(s.URL + "/desafio"); p.Content != "" || !p.Blocked {
		t.Fatalf("un desafío anti-bot debe bloquearse: %+v", p)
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

func robotsServer(t *testing.T, status int, body string) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(status)
			w.Write([]byte(body))
			return
		}
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte("# Página\n\ncontenido"))
	}))
	t.Cleanup(s.Close)
	return s
}

func TestRobotsStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   bool // page readable
	}{
		{"404 permite", 404, true},
		{"410 permite", 410, true},
		{"200 aplica reglas", 200, true},
		{"500 bloquea", 500, false},
		{"503 bloquea", 503, false},
		{"429 bloquea", 429, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := robotsServer(t, tt.status, "User-agent: *\nDisallow: /nada\n")
			p := New(0, false).Read(s.URL + "/pagina")
			if (p.Content != "") != tt.want {
				t.Fatalf("%+v", p)
			}
			if !tt.want && !strings.Contains(p.Error, "robots.txt") {
				t.Fatalf("el error debe nombrar robots.txt: %+v", p)
			}
		})
	}
}

func TestRobotsUnreachableBlocks(t *testing.T) {
	s := robotsServer(t, 200, "")
	u := s.URL
	s.Close()
	if p := New(0, false).Read(u + "/pagina"); p.Content != "" || p.Error == "" {
		t.Fatalf("un host inalcanzable no debe leerse: %+v", p)
	}
}

func TestRobotsMatchesPathAndQuery(t *testing.T) {
	s := robotsServer(t, 200, "User-agent: *\nDisallow: /*?private=\nDisallow: /*/edit$\n")
	r := New(0, false)
	if p := r.Read(s.URL + "/p?private=1"); p.Content != "" {
		t.Fatalf("la consulta debe contar para robots: %+v", p)
	}
	if p := r.Read(s.URL + "/foo"); p.Content == "" {
		t.Fatalf("/foo no debe bloquearse: %+v", p)
	}
}
