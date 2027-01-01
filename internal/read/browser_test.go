package read

import (
	"errors"
	"strings"
	"testing"
)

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

func fakeLookPath(found ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, f := range found {
			if f == name {
				return "/usr/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func names(bs []Browser) []string {
	var out []string
	for _, b := range bs {
		out = append(out, b.Name)
	}
	return out
}

func TestBrowsersBlockPrivateNeverUsesCamoufox(t *testing.T) {
	all := fakeLookPath("lightpanda", "camoufox-cli")
	if got := names(browsers(all, true, true)); len(got) != 1 || got[0] != "lightpanda" {
		t.Fatalf("con blockPrivate solo lightpanda: %v", got)
	}
	if got := names(browsers(all, true, false)); len(got) != 2 {
		t.Fatalf("sin blockPrivate y con -camoufox: %v", got)
	}
	if got := names(browsers(all, false, false)); len(got) != 1 {
		t.Fatalf("sin -camoufox no se usa: %v", got)
	}
	if got := browsers(fakeLookPath("camoufox-cli"), true, true); len(got) != 0 {
		t.Fatalf("sin lightpanda no hay navegador con blockPrivate: %v", names(got))
	}
}

func TestLightpandaArgsBlockPrivate(t *testing.T) {
	if got := strings.Join(lightpandaArgs("https://x.test", true), " "); !strings.Contains(got, "--block-private-networks") {
		t.Fatalf("falta --block-private-networks: %s", got)
	}
	if got := strings.Join(lightpandaArgs("https://x.test", false), " "); strings.Contains(got, "--block-private-networks") {
		t.Fatalf("no debe pasarse sin blockPrivate: %s", got)
	}
}

func TestNeedsBrowserWithoutLightpandaSaysHowToInstall(t *testing.T) {
	s := site(t)
	r := New(0, false) // no browsers installed
	for _, path := range []string{"/poco", "/forbidden"} {
		p := r.Read(s.URL + path)
		if !strings.Contains(p.Error, "lightpanda") || !strings.Contains(p.Error, "https://lightpanda.io") {
			t.Errorf("%s debe indicar cómo instalar lightpanda: %+v", path, p)
		}
	}
	if p := r.Read(s.URL + "/nada"); strings.Contains(p.Error, "lightpanda") {
		t.Errorf("un 404 no necesita navegador: %+v", p)
	}
}

// browserArticle is what a browser returns for a page with navigation and
// footer around the article. Extraction must keep the article only.
var browserArticle = `<html><body><header><nav><a href="/a">Inicio</a> <a href="/b">Precios</a> <a href="/c">Contacto</a></nav></header>` +
	`<article><h1>Guía</h1><p>` + strings.Repeat("Un párrafo con contenido suficiente para extraer. ", 20) + `</p></article>` +
	`<footer>Política de cookies · Aviso legal · Trabaja con nosotros</footer></body></html>`

func TestBrowserHTMLGoesThroughExtraction(t *testing.T) {
	s := site(t)
	r := New(0, false)
	r.Browsers = []Browser{{Name: "fake", HTML: true, Dump: func(string) (string, error) { return browserArticle, nil }}}
	p := r.Read(s.URL + "/poco")
	if p.Via != "fake" || !strings.Contains(p.Content, "párrafo") {
		t.Fatalf("el HTML del navegador debe extraerse: %+v", p)
	}
	for _, nav := range []string{"Precios", "Contacto", "Trabaja con nosotros", "<"} {
		if strings.Contains(p.Content, nav) {
			t.Errorf("la navegación no debe llegar al contenido (%q): %q", nav, p.Content)
		}
	}
}

func TestBrowserTextIsNotExtracted(t *testing.T) {
	s := site(t)
	r := New(0, false)
	r.Browsers = []Browser{{Name: "fake", Dump: func(string) (string, error) { return "<b>tal cual</b>", nil }}}
	if p := r.Read(s.URL + "/poco"); p.Via != "fake" || p.Content != "<b>tal cual</b>" {
		t.Fatalf("el texto del navegador se usa tal cual: %+v", p)
	}
}

func TestBrowserHTMLWithoutContentFallsBack(t *testing.T) {
	s := site(t)
	notice := `<html><head><title>Just a moment...</title></head><body><h1>Just a moment...</h1>` +
		`<p>Enable JavaScript and cookies to continue.</p></body></html>`
	for name, dump := range map[string]string{
		"vacío":      "",
		"casi vacío": `<html><body><div id=app></div></body></html>`,
		"aviso":      notice,
	} {
		r := New(0, false)
		r.Browsers = []Browser{
			{Name: "html", HTML: true, Dump: func(string) (string, error) { return dump, nil }},
			{Name: "texto", Dump: func(string) (string, error) { return "", errors.New("falló") }},
		}
		p := r.Read(s.URL + "/poco")
		if p.Via == "html" || strings.Contains(p.Content, "Just a moment") || strings.Contains(p.Content, "Enable JavaScript") {
			t.Errorf("%s: el HTML sin contenido no se usa: %+v", name, p)
		}
		if p.Error == "" && p.Content == "" {
			t.Errorf("%s: sin contenido debe quedar un error: %+v", name, p)
		}
	}
}

func TestBrowserHTMLFallsToNextBrowser(t *testing.T) {
	s := site(t)
	r := New(0, false)
	r.Browsers = []Browser{
		{Name: "html", HTML: true, Dump: func(string) (string, error) { return "<div></div>", nil }},
		{Name: "texto", Dump: func(string) (string, error) { return "texto real", nil }},
	}
	if p := r.Read(s.URL + "/poco"); p.Via != "texto" {
		t.Fatalf("si el HTML no da contenido, se prueba el siguiente navegador: %+v", p)
	}
}

func TestBrowserKinds(t *testing.T) {
	all := fakeLookPath("lightpanda", "camoufox-cli")
	for _, b := range browsers(all, true, false) {
		if want := b.Name == "lightpanda"; b.HTML != want {
			t.Errorf("%s: HTML=%v, debe ser %v", b.Name, b.HTML, want)
		}
	}
}

func TestLightpandaArgsDumpHTML(t *testing.T) {
	if got := strings.Join(lightpandaArgs("https://x.test", false), " "); got != "fetch https://x.test --dump html" {
		t.Fatalf("argumentos: %s", got)
	}
}
