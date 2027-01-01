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
