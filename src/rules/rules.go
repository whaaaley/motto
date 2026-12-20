package rules

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"github.com/whaaaley/motto/commit"
)

const Path = "motto.toml"

type Rules struct {
	Version   int      `toml:"version"`
	Types     []string `toml:"types"`
	Scopes    []string `toml:"scopes"`
	MaxLength int      `toml:"max_length"`
}

// Failure is a message that breaks a rule, and what to write instead.
type Failure struct{ Reason, Next string }

func (f *Failure) Error() string { return f.Reason }

var word = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Load reads motto.toml from the current folder, or gives the defaults when there is none.
func Load() (Rules, error) {
	r := Rules{
		Types:     []string{"build", "chore", "ci", "docs", "feat", "fix", "perf", "refactor", "revert", "style", "test"},
		MaxLength: 72,
	}
	data, err := os.ReadFile(Path)
	if errors.Is(err, fs.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&r); err != nil {
		var unknown *toml.StrictMissingError
		if errors.As(err, &unknown) {
			return r, fmt.Errorf("%s has an unknown key: %s", Path, strings.Join(unknown.Errors[0].Key(), "."))
		}
		return r, fmt.Errorf("%s: %w", Path, err)
	}
	switch {
	case r.Version != 1:
		return r, fmt.Errorf("%s has version %d, and motto reads version 1", Path, r.Version)
	case r.MaxLength < 1:
		return r, fmt.Errorf("%s has max_length %d, which must be at least 1", Path, r.MaxLength)
	case len(r.Types) == 0:
		return r, fmt.Errorf("%s lists no types", Path)
	}
	for _, kind := range r.Types {
		if !word.MatchString(kind) {
			return r, fmt.Errorf("%s lists the type %q, which must be lowercase letters, digits and hyphens", Path, kind)
		}
	}
	for _, scope := range r.Scopes {
		if strings.TrimSpace(scope) == "" || strings.ContainsAny(scope, "()\n") {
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
	return slices.ContainsFunc([]string{"Merge ", `Revert "`, "fixup! ", "squash! ", "amend! "}, func(start string) bool {
		return strings.HasPrefix(message, start)
	})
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
	case length > r.MaxLength:
		return &Failure{fmt.Sprintf("the subject is %d characters, and at most %d fit", length, r.MaxLength), fmt.Sprintf("shorten it by %d", length-r.MaxLength)}
	}
	return nil
}
