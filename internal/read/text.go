package read

import (
	"regexp"
	"strings"
	"unicode"
)

var blockMarkers = []string{
	"enable javascript and cookies", "just a moment...", "verify you are human",
	"are you a robot", "captcha", "access denied", "attention required",
}

// looksBlocked reports an anti-bot notice. Only short texts qualify, so an
// article that merely mentions captchas is not discarded.
func looksBlocked(s string) bool {
	if len([]rune(s)) > 1500 {
		return false
	}
	low := strings.ToLower(s)
	for _, m := range blockMarkers {
		if strings.Contains(low, m) {
			return true
		}
	}
	return false
}

// sanitize drops control characters so a page cannot drive the terminal.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// Find keeps the paragraphs that match re.
func Find(s string, re *regexp.Regexp) string {
	var keep []string
	for _, p := range strings.Split(s, "\n\n") {
		if re.MatchString(p) {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "\n\n")
}

// Truncate cuts s to at most limit runes on a word boundary. limit <= 0 means
// no limit.
func Truncate(s string, limit int) (string, bool) {
	r := []rune(s)
	if limit <= 0 || len(r) <= limit {
		return s, false
	}
	cut := string(r[:limit])
	if i := strings.LastIndexAny(cut, " \n"); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut), true
}
