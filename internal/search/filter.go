package search

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Filter narrows results after they arrive.
//
// Query operators such as `site:` or `filetype:` ask DuckDuckGo to narrow the
// search itself. A Filter is different: it drops hits the engine already
// returned. That is what you want when a handful of domains are noise for a
// whole topic and you would rather not rewrite every query.
type Filter struct {
	OnlyDomains    []string
	ExcludeDomains []string
	IncludePattern *regexp.Regexp
	ExcludePattern *regexp.Regexp
}

// Active reports whether the filter would do anything at all.
func (f *Filter) Active() bool {
	if f == nil {
		return false
	}
	return len(f.OnlyDomains) > 0 ||
		len(f.ExcludeDomains) > 0 ||
		f.IncludePattern != nil ||
		f.ExcludePattern != nil
}

// Match reports whether r survives the filter.
//
// Domain rules are checked first, then the patterns. Patterns run against the
// title and the description, joined with a space.
func (f *Filter) Match(r SearchResult) bool {
	if f == nil {
		return true
	}

	host := hostOf(r.URL)

	if len(f.OnlyDomains) > 0 && !matchesAnyDomain(host, f.OnlyDomains) {
		return false
	}
	if len(f.ExcludeDomains) > 0 && matchesAnyDomain(host, f.ExcludeDomains) {
		return false
	}

	if f.IncludePattern != nil || f.ExcludePattern != nil {
		text := r.Title + " " + r.Description
		if f.IncludePattern != nil && !f.IncludePattern.MatchString(text) {
			return false
		}
		if f.ExcludePattern != nil && f.ExcludePattern.MatchString(text) {
			return false
		}
	}

	return true
}

// hostOf returns the lowercased host of a URL, without port.
func hostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// matchesAnyDomain treats a bare domain as matching itself and all of its
// subdomains. "go.dev" matches go.dev, blog.go.dev and pkg.go.dev, but not
// nogo.dev. The reverse does not hold: "pkg.go.dev" does not match go.dev.
func matchesAnyDomain(host string, domains []string) bool {
	if host == "" {
		return false
	}
	for _, domain := range domains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

// parseDomainList normalises a comma or space separated list. It accepts what
// people paste from a browser ("https://www.example.com/path") and reduces it to
// a bare domain, dropping duplicates.
func parseDomainList(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})

	domains := make([]string, 0, len(fields))
	seen := make(map[string]struct{}, len(fields))

	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}

		if strings.Contains(field, "://") {
			if u, err := url.Parse(field); err == nil && u.Hostname() != "" {
				field = u.Hostname()
			}
		}

		if i := strings.Index(field, "/"); i >= 0 {
			field = field[:i]
		}
		field = strings.TrimSuffix(field, "/")
		field = strings.TrimPrefix(strings.ToLower(field), "www.")

		if field == "" {
			continue
		}
		if _, dup := seen[field]; dup {
			continue
		}

		seen[field] = struct{}{}
		domains = append(domains, field)
	}

	return domains
}

// BuildFilter compiles the filter flags. It returns nil when nothing was asked
// for, so the search loop can skip filtering entirely.
func BuildFilter(onlyDomains, excludeDomains, includePattern, excludePattern string) (*Filter, error) {
	filter := &Filter{
		OnlyDomains:    parseDomainList(onlyDomains),
		ExcludeDomains: parseDomainList(excludeDomains),
	}

	if includePattern != "" {
		// Patterns are case-insensitive on purpose: a search tool that silently
		// misses "Tutorial" when you type "tutorial" is worse than useless.
		re, err := regexp.Compile("(?i)" + includePattern)
		if err != nil {
			return nil, fmt.Errorf("-g: invalid regex: %w", err)
		}
		filter.IncludePattern = re
	}

	if excludePattern != "" {
		re, err := regexp.Compile("(?i)" + excludePattern)
		if err != nil {
			return nil, fmt.Errorf("-G: invalid regex: %w", err)
		}
		filter.ExcludePattern = re
	}

	if !filter.Active() {
		return nil, nil
	}
	return filter, nil
}
