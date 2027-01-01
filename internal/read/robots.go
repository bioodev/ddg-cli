package read

import "strings"

// product is the user-agent token this client looks for in robots.txt.
const product = "ddg-cli"

type rule struct {
	allow   bool
	pattern string
}

// allowed applies robots.txt to path (path plus query, as sent on the wire)
// for this client, following RFC 9309. Groups naming the product token take
// precedence over the "*" group, and several groups for the same agent are
// merged. Within the chosen rules the longest match wins, and Allow wins a tie.
func allowed(robots, path string) bool {
	return allowedFor(parseRobots(robots), product, path)
}

// group is one record of a robots.txt: its user-agent tokens and its rules.
type group struct {
	agents []string
	rules  []rule
}

func parseRobots(robots string) []group {
	var groups []group
	var cur *group
	lastWasAgent := false
	for _, line := range strings.Split(robots, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, val, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		switch key {
		case "user-agent":
			// Consecutive user-agent lines share one group.
			if cur == nil || !lastWasAgent {
				groups = append(groups, group{})
				cur = &groups[len(groups)-1]
			}
			cur.agents = append(cur.agents, strings.ToLower(val))
			lastWasAgent = true
			continue
		case "allow", "disallow":
			lastWasAgent = false
			if cur == nil || val == "" {
				continue
			}
			cur.rules = append(cur.rules, rule{allow: key == "allow", pattern: val})
		default:
			lastWasAgent = false
		}
	}
	return groups
}

// allowedFor picks the rules that apply to agent and evaluates path.
func allowedFor(groups []group, agent, path string) bool {
	agent = strings.ToLower(agent)
	var rules []rule
	named := false
	for _, g := range groups {
		for _, a := range g.agents {
			if a == agent {
				named = true
				rules = append(rules, g.rules...)
				break
			}
		}
	}
	if !named {
		for _, g := range groups {
			for _, a := range g.agents {
				if a == "*" {
					rules = append(rules, g.rules...)
					break
				}
			}
		}
	}

	best, ok := -1, true
	for _, r := range rules {
		if !matchPattern(r.pattern, path) {
			continue
		}
		// The length of the pattern, not of the match, decides precedence.
		n := len(strings.TrimSuffix(r.pattern, "$"))
		if n > best || (n == best && r.allow) {
			best, ok = n, r.allow
		}
	}
	return ok
}

// matchPattern reports whether a robots.txt path pattern matches path. "*"
// matches any sequence of characters; a trailing "$" anchors the end. Without
// "$" the pattern matches a prefix of path.
func matchPattern(pattern, path string) bool {
	anchored := strings.HasSuffix(pattern, "$")
	if anchored {
		pattern = strings.TrimSuffix(pattern, "$")
	}
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		if anchored {
			return path == pattern
		}
		return strings.HasPrefix(path, pattern)
	}

	rest := path
	if !strings.HasPrefix(rest, parts[0]) {
		return false
	}
	rest = rest[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, mid := range parts[1 : len(parts)-1] {
		i := strings.Index(rest, mid)
		if i < 0 {
			return false
		}
		rest = rest[i+len(mid):]
	}
	if anchored {
		return strings.HasSuffix(rest, last)
	}
	return strings.Contains(rest, last)
}
