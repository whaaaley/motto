package rules

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"github.com/whaaaley/motto/commit"
)

const Path = "motto.toml"

const maxLength = 72

type Rules struct {
	Version int      `toml:"version"`
	Types   []string `toml:"types"`
	Scopes  []string `toml:"scopes"`
}

// Failure is a message that breaks a rule, and what to write instead.
type Failure struct{ Reason, Next string }

func (f *Failure) Error() string { return f.Reason }

var word = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Load reads motto.toml from the current folder, or gives the defaults when there is none.
func Load() (Rules, error) { return settingsOf(readSettings(Path)) }

// settingsOf gives the rules the text of motto.toml holds, or the defaults when reading it found no file.
func settingsOf(data []byte, err error) (Rules, error) {
	r := Rules{
		Types: []string{"build", "chore", "ci", "docs", "feat", "fix", "perf", "refactor", "revert", "style", "test"},
	}
	if errors.Is(err, fs.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	// The decoder matches keys in any case, so their names are checked on their own.
	var keys map[string]any
	if err := errors.Join(toml.Unmarshal(data, &keys), toml.Unmarshal(data, &r)); err != nil {
		return r, fmt.Errorf("%s: %w", Path, err)
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		if !slices.Contains([]string{"version", "types", "scopes"}, key) {
			return r, fmt.Errorf("%s has an unknown key: %s", Path, key)
		}
	}
	switch {
	case r.Version != 1:
		return r, fmt.Errorf("%s has version %d, and motto reads version 1", Path, r.Version)
	case len(r.Types) == 0:
		return r, fmt.Errorf("%s lists no types", Path)
	}
	for _, kind := range r.Types {
		if !word.MatchString(kind) {
			return r, fmt.Errorf("%s lists the type %q, which must be lowercase letters, digits and hyphens", Path, kind)
		}
	}
	for _, scope := range r.Scopes {
		if strings.TrimSpace(scope) == "" || strings.ContainsAny(scope, "()\r\n") {
			return r, fmt.Errorf("%s lists the scope %q, which no subject can hold", Path, scope)
		}
	}
	return r, nil
}

// Clean drops what git adds to a message file: the scissors line with all below it, comments, and the blank lines around the rest.
func Clean(message string) string {
	var kept []string
	for line := range strings.Lines(strings.ReplaceAll(message, "\r\n", "\n")) {
		if strings.TrimRight(line, "\n") == "# ------------------------ >8 ------------------------" {
			break
		}
		if !strings.HasPrefix(line, "#") && (len(kept) > 0 || strings.TrimSpace(line) != "") {
			kept = append(kept, line)
		}
	}
	return strings.TrimRight(strings.Join(kept, ""), " \t\n")
}

// FromGit reports whether git itself wrote the subject, as it does for a merge, a revert or an autosquash commit.
func FromGit(message string) bool {
	return slices.ContainsFunc([]string{"Merge ", `Revert "`, `Reapply "`, "fixup! ", "squash! ", "amend! "}, func(start string) bool {
		return strings.HasPrefix(message, start)
	})
}

var credit = regexp.MustCompile(`(?im)co-authored-by:|🤖 *generated|^[^[:alnum:]]*generated (?:with|by)\b|^[a-z]+-session:`)

// Credit refuses a message that names a co-author, the tool that wrote it or its session, even in a message git wrote.
func Credit(message string) error {
	if found := credit.FindString(message); found != "" {
		return &Failure{fmt.Sprintf("the message holds a credit, %q", strings.TrimSpace(found)), "take the credit out, since the commit's author is the only one named"}
	}
	return nil
}

func (r Rules) Check(message string) error {
	subject, _, more := strings.Cut(message, "\n")
	c, err := commit.Parse(subject)
	switch length := utf8.RuneCountInString(subject); {
	case message == "":
		return &Failure{"the message is empty", "write <type>[(<scope>)][!]: <description>"}
	case more:
		return &Failure{"the message has more than a subject line", "keep the first line, and mark a breaking change with ! before the colon"}
	case err != nil:
		return &Failure{fmt.Sprintf("%q is %s", subject, err), "write it like feat: add a check, or fix(cli)!: drop a flag"}
	case !slices.Contains(r.Types, c.Type):
		return &Failure{fmt.Sprintf("the type %q is not listed", c.Type), "use one of " + strings.Join(r.Types, ", ")}
	case len(r.Scopes) > 0 && c.Scope != "" && !slices.Contains(r.Scopes, c.Scope):
		return &Failure{fmt.Sprintf("the scope %q is not listed", c.Scope), "use one of " + strings.Join(r.Scopes, ", ") + ", or no scope"}
	case strings.TrimSpace(c.Description) != c.Description:
		return &Failure{"the description has a space too many before it", "put one space after the colon"}
	case length > maxLength:
		return &Failure{fmt.Sprintf("the subject is %d characters, and at most %d fit", length, maxLength), fmt.Sprintf("shorten it by %d", length-maxLength)}
	}
	return nil
}
