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
