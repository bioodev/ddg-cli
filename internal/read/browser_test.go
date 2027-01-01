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
