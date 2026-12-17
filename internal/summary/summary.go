// Package summary turns the agent's last message into one short line for toasts and notifications.
// No model is involved: it is the first meaningful sentence with the markdown stripped.
package summary

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	image   = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	link    = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	tag     = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	marks   = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "", "*", "", "​", "")
	prefix  = regexp.MustCompile(`^(\s*(#{1,6}|>|[-+*]|\d+[.)]|\[[ xX]\])\s+)+`)
	rule    = regexp.MustCompile(`^\s*([-*_=|:\s]{3,})$`)
	sentEnd = regexp.MustCompile(`[。！？]|[.!?…][)"'”’]*(\s|$)`)
)

// First returns the first meaningful sentence of markdown text, at most max runes (cut with an ellipsis).
// It returns "" when the text has nothing readable (empty, only code, only rules).
func First(text string, max int) string {
	inFence := false
	heading := "" // a heading only wins when no sentence follows it: it says less than the text under it
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence || t == "" || rule.MatchString(t) || strings.HasPrefix(t, "|") {
			continue
		}
		isHeading := strings.HasPrefix(t, "#")
		t = prefix.ReplaceAllString(t, "")
		t = image.ReplaceAllString(t, "$1")
		t = link.ReplaceAllString(t, "$1")
		t = tag.ReplaceAllString(t, "")
		t = strings.Join(strings.Fields(marks.Replace(t)), " ")
		if t == "" {
			continue
		}
		if loc := sentEnd.FindStringIndex(t); loc != nil && loc[1] < len(t) {
			// A sentence ends here and more follows: keep only the first one, unless it is a lone "1." style stub.
			if first := strings.TrimSpace(t[:loc[1]]); utf8.RuneCountInString(first) >= 8 {
				t = first
			}
		}
		if isHeading {
			if heading == "" {
				heading = t
			}
			continue
		}
		return clip(t, max)
	}
	return clip(heading, max)
}

func clip(s string, n int) string {
	if n <= 0 || utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimRight(string([]rune(s)[:n-1]), " ,;:") + "…"
}
