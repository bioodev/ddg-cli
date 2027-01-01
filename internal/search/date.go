package search

import (
	"fmt"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

// dateFloor is the lower bound used when -until is given without -since.
const dateFloor = "1990-01-01"

// BuildDateFilter converts the date flags into the `df` value DuckDuckGo
// expects. An empty result means "no date restriction".
//
// Only presets and closed ranges are supported. A relative window such as
// "the last three weeks" has no DuckDuckGo equivalent, so it is rejected
// instead of being silently rounded to the nearest preset.
func BuildDateFilter(preset, since, until string) (string, error) {
	preset = strings.TrimSpace(preset)
	since = strings.TrimSpace(since)
	until = strings.TrimSpace(until)

	if preset != "" && (since != "" || until != "") {
		return "", fmt.Errorf("-df cannot be combined with -since/-until")
	}

	if preset != "" {
		return normalizeDatePreset(preset)
	}

	if since == "" && until == "" {
		return "", nil
	}

	if since == "" {
		since = dateFloor
	}
	if until == "" {
		until = time.Now().Format(dateLayout)
	}

	from, err := time.Parse(dateLayout, since)
	if err != nil {
		return "", fmt.Errorf("-since: expected YYYY-MM-DD, got %q", since)
	}
	to, err := time.Parse(dateLayout, until)
	if err != nil {
		return "", fmt.Errorf("-until: expected YYYY-MM-DD, got %q", until)
	}
	if from.After(to) {
		return "", fmt.Errorf("-since %s is after -until %s", since, until)
	}

	return from.Format(dateLayout) + ".." + to.Format(dateLayout), nil
}

// normalizeDatePreset accepts DuckDuckGo's shorthands and their spelled-out
// equivalents, plus an explicit YYYY-MM-DD..YYYY-MM-DD range.
func normalizeDatePreset(preset string) (string, error) {
	switch strings.ToLower(preset) {
	case "d", "today", "day":
		return "d", nil
	case "w", "week":
		return "w", nil
	case "m", "month":
		return "m", nil
	case "y", "year":
		return "y", nil
	}

	if strings.Contains(preset, "..") {
		parts := strings.SplitN(preset, "..", 2)

		from, err := time.Parse(dateLayout, strings.TrimSpace(parts[0]))
		if err != nil {
			return "", fmt.Errorf("-df: bad start date in range, expected YYYY-MM-DD")
		}
		to, err := time.Parse(dateLayout, strings.TrimSpace(parts[1]))
		if err != nil {
			return "", fmt.Errorf("-df: bad end date in range, expected YYYY-MM-DD")
		}
		if from.After(to) {
			return "", fmt.Errorf("-df: range starts after it ends")
		}

		return from.Format(dateLayout) + ".." + to.Format(dateLayout), nil
	}

	return "", fmt.Errorf("-df: use d, w, m, y or a range YYYY-MM-DD..YYYY-MM-DD")
}
