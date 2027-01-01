package read

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// Browser renders a page with an external program. HTML is true when Dump
// returns the rendered HTML, which then goes through the same extraction as a
// plain HTTP page; otherwise Dump returns text used as it is.
type Browser struct {
	Name string
	HTML bool
	Dump func(url string) (string, error)
}

const browserTimeout = 45 * time.Second

// Installed returns the browsers available in PATH. camoufox-cli is only used
// when asked for, and never when blockPrivate is set: it does its own
// networking, which the private-address check cannot cover.
func Installed(camoufox, blockPrivate bool) []Browser {
	return browsers(exec.LookPath, camoufox, blockPrivate)
}

func browsers(lookPath func(string) (string, error), camoufox, blockPrivate bool) []Browser {
	var out []Browser
	if path, err := lookPath("lightpanda"); err == nil {
		out = append(out, Browser{Name: "lightpanda", HTML: true, Dump: func(u string) (string, error) {
			return runTool(path, lightpandaArgs(u, blockPrivate)...)
		}})
	}
	if path, err := lookPath("camoufox-cli"); err == nil && camoufox && !blockPrivate {
		out = append(out, Browser{Name: "camoufox", Dump: func(u string) (string, error) {
			session := fmt.Sprintf("ddg-cli-%d-%d", os.Getpid(), time.Now().UnixNano())
			defer runTool(path, "--session", session, "close")
			if _, err := runTool(path, "--session", session, "open", u); err != nil {
				return "", err
			}
			return runTool(path, "--session", session, "text", "body")
		}})
	}
	return out
}

// lightpandaArgs builds the fetch command. It dumps the rendered HTML, not
// markdown: the markdown dump keeps site navigation, and the extractor is
// better at telling navigation from the article. With blockPrivate, lightpanda
// refuses private and loopback addresses after DNS resolution, including the
// redirects it follows.
func lightpandaArgs(u string, blockPrivate bool) []string {
	args := []string{"fetch", u, "--dump", "html"}
	if blockPrivate {
		args = append(args, "--block-private-networks")
	}
	return args
}

func runTool(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), browserTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).Output()
	return string(out), err
}
