// Package commit reads Conventional Commits 1.0.0 messages.
package commit

import (
	"errors"
	"regexp"
	"strings"
)

type Commit struct {
	Type        string
	Scope       string
	Description string
	Breaking    bool
}

// Is reports whether the commit has the type given, in either case, since the specification compares types that way.
func (c Commit) Is(kind string) bool { return strings.EqualFold(c.Type, kind) }

var (
	subject = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*)(?:\(([^()\r]+)\))?(!?): ([^\r]*)$`)
	footer  = regexp.MustCompile(`^(?:[A-Za-z0-9-]+|BREAKING CHANGE)(?:: | #)`)
	fence   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
)

// Parse reads a whole message, of which the first line is the subject.
func Parse(message string) (Commit, error) {
	head, body, _ := strings.Cut(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	m := subject.FindStringSubmatch(head)
	if m == nil || strings.TrimSpace(m[4]) == "" || m[2] != "" && strings.TrimSpace(m[2]) == "" {
		return Commit{}, errors.New("not <type>[(<scope>)][!]: <description>")
	}
	return Commit{Type: m[1], Scope: m[2], Description: m[4], Breaking: m[3] == "!" || breakingFooter(body)}, nil
}

// breakingFooter looks for the footer only where one can stand: starting a paragraph or anywhere after another footer, outside fenced code.
// Without the blank line that must follow the subject, nothing after it counts.
// A footer's text may start on a later line, and runs across blank lines until the next footer.
func breakingFooter(body string) bool {
	if first, _, _ := strings.Cut(body, "\n"); strings.TrimSpace(first) != "" {
		return false
	}
	open, starts, footers, wanting := "", false, false, false
	for line := range strings.SplitSeq(body, "\n") {
		blank := strings.TrimSpace(line) == ""
		next := open == "" && (starts || footers) && footer.MatchString(line)
		if wanting && !blank && !next {
			return true
		}
		if m := fence.FindStringSubmatch(line); m != nil {
			switch {
			case open == "" && !(m[1][0] == '`' && strings.Contains(m[2], "`")):
				open, starts = m[1], false
				continue
			case open != "" && strings.HasPrefix(m[1], open) && strings.TrimSpace(m[2]) == "":
				open = ""
				continue
			}
		}
		if open != "" {
			continue
		}
		if blank {
			starts = true
			continue
		}
		footers, starts = footers || next, false
		if next {
			wanting = strings.HasPrefix(line, "BREAKING CHANGE: ") || strings.HasPrefix(line, "BREAKING-CHANGE: ")
			if _, text, _ := strings.Cut(line, ": "); wanting && strings.TrimSpace(text) != "" {
				return true
			}
		}
	}
	return false
}
