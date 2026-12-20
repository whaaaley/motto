package rules

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func config(t *testing.T, text string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(Path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheck(t *testing.T) {
	config(t, "version = 1\ntypes = [\"feat\", \"fix\"]\nscopes = [\"cli\"]\n")
	r, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ message, reason, next string }{
		{"feat: add x", "", ""},
		{"fix(cli)!: " + strings.Repeat("ü", 61), "", ""},
		{"", "the message is empty", "write <type>[(<scope>)][!]: <description>"},
		{"feat: add x\n\nwhy", "the message has more than a subject line", "keep the first line, and mark a breaking change with ! before the colon"},
		{"add x", `"add x" is not <type>[(<scope>)][!]: <description>`, "write it like feat: add a check, or fix(cli)!: drop a flag"},
		{"Feat: add x", `the type "Feat" is not listed`, "use one of feat, fix"},
		{"docs: add x", `the type "docs" is not listed`, "use one of feat, fix"},
		{"feat(api): add x", `the scope "api" is not listed`, "use one of cli, or no scope"},
		{"feat:  add x", "the description has a space too many before it", "put one space after the colon"},
		{"feat: " + strings.Repeat("ü", 69), "the subject is 75 characters, and at most 72 fit", "shorten it by 3"},
	} {
		var got Failure
		if failure := new(Failure); errors.As(r.Check(c.message), &failure) {
			got = *failure
		}
		if got != (Failure{c.reason, c.next}) {
			t.Errorf("%q: got %+v, want %q, %q", c.message, got, c.reason, c.next)
		}
	}
}

func TestLoadGivesDefaultsWithNoFile(t *testing.T) {
	t.Chdir(t.TempDir())
	r, err := Load()
	if err != nil || r.Check("perf(anything): x") != nil || r.Check("wip: x") == nil {
		t.Fatalf("defaults: %+v, %v", r, err)
	}
}

func TestLoadRefuses(t *testing.T) {
	for text, want := range map[string]string{
		"":                                  "motto.toml has version 0, and motto reads version 1",
		"version = 2":                       "motto.toml has version 2, and motto reads version 1",
		"version = 1\nbogus = 1":            "motto.toml has an unknown key: bogus",
		"version = 1\nTypes = [\"a\"]":      "motto.toml has an unknown key: Types",
		"version = 1\nscopes = [\"a\\rb\"]": `motto.toml lists the scope "a\rb", which no subject can hold`,
		"version = \"1\"":                   "motto.toml: ",
		"version = 1\ntypes = []":           "motto.toml lists no types",
		"version = 1\ntypes = [\"Feat\"]":   `motto.toml lists the type "Feat", which must be lowercase letters, digits and hyphens`,
		"version = 1\nscopes = [\"a)\"]":    `motto.toml lists the scope "a)", which no subject can hold`,
		"version = 1\nscopes = [\" \"]":     `motto.toml lists the scope " ", which no subject can hold`,
	} {
		config(t, text)
		if _, err := Load(); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%q: got %v, want %s", text, err, want)
		}
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir(filepath.Join(".", Path), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Error("a folder named motto.toml was read")
	}
}

func TestClean(t *testing.T) {
	for message, want := range map[string]string{
		"feat: a\n":                          "feat: a",
		"\n \n feat: a\r\n# a comment\r\n\n": " feat: a",
		"feat: a\n\nwhy\n# c\nmore\n":        "feat: a\n\nwhy\nmore",
		"feat: a\n# ------------------------ >8 ------------------------\ndiff --git\n": "feat: a",
		"# only a comment\n": "",
	} {
		if got := Clean(message); got != want {
			t.Errorf("%q: got %q, want %q", message, got, want)
		}
	}
}

func TestFromGit(t *testing.T) {
	for message, want := range map[string]bool{"Merge branch 'a'": true, "Revert \"feat: a\"\n\nThis reverts": true, "fixup! a": true, "squash! a": true, "amend! a": true, "Merged a": false, "revert: a": false} {
		if got := FromGit(message); got != want {
			t.Errorf("%q: got %v", message, got)
		}
	}
}
