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

func TestAllowedWildcardAndDollar(t *testing.T) {
	txt := "User-agent: *\nDisallow: /*/edit$\nDisallow: /*?private=\n"
	for path, want := range map[string]bool{
		"/foo":            true,
		"/foo/edit":       false,
		"/a/b/edit":       false,
		"/foo/edit/more":  true,
		"/foo/edit?x=1":   true,
		"/p?private=1":    false,
		"/p?x=1&private=": true,
		"/plain":          true,
	} {
		if got := allowed(txt, path); got != want {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
}

func TestAllowedProductTokenWins(t *testing.T) {
	txt := "User-agent: *\nDisallow: /\n\nUser-agent: DDG-CLI\nAllow: /\n"
	if !allowed(txt, "/x") {
		t.Error("el grupo ddg-cli (sin distinguir mayúsculas) debe ganar sobre *")
	}
	txt = "User-agent: *\nAllow: /\n\nUser-agent: ddg-cli\nDisallow: /secret\n"
	if allowed(txt, "/secret/x") {
		t.Error("el grupo ddg-cli debe aplicarse aunque * permita todo")
	}
}

func TestAllowedMergesGroupsForSameAgent(t *testing.T) {
	txt := "User-agent: ddg-cli\nDisallow: /x\n\nUser-agent: other\nDisallow: /y\n\nUser-agent: ddg-cli\nAllow: /x/ok\n"
	if allowed(txt, "/x/y") {
		t.Error("/x/y debe quedar bloqueado: los dos grupos de ddg-cli se combinan")
	}
	if !allowed(txt, "/x/ok") {
		t.Error("/x/ok debe permitirse por la regla más larga")
	}
}

func TestAllowedLongestRuleAndTie(t *testing.T) {
	txt := "User-agent: *\nDisallow: /a\nAllow: /a/b\n"
	if !allowed(txt, "/a/b/c") || allowed(txt, "/a/c") {
		t.Error("la regla más larga debe ganar")
	}
	txt = "User-agent: *\nAllow: /a\nDisallow: /a\n"
	if !allowed(txt, "/a") {
		t.Error("en empate gana Allow")
	}
}

func TestAllowedMultiLineAgentGroup(t *testing.T) {
	txt := "User-agent: otro\nUser-agent: ddg-cli\nDisallow: /\n"
	if allowed(txt, "/") {
		t.Error("varios User-agent seguidos forman un solo grupo")
	}
}
