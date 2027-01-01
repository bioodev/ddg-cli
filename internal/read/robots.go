package read

import "strings"

// allowed applies the "User-agent: *" group of a robots.txt. The longest
// matching rule wins; Allow wins a tie. Wildcards are not interpreted: a rule
// is cut at its first "*".
func allowed(robots, path string) bool {
	applies, inAgents := false, false
	best, ok := -1, true
	for _, line := range strings.Split(robots, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, val, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		if key == "user-agent" {
			if !inAgents {
				applies = false
			}
			inAgents = true
			applies = applies || val == "*"
			continue
		}
		inAgents = false
		if !applies || val == "" || (key != "allow" && key != "disallow") {
			continue
		}
		prefix, _, _ := strings.Cut(val, "*")
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		if n := len(prefix); n > best || (n == best && key == "allow") {
			best, ok = n, key == "allow"
		}
	}
	return ok
}
