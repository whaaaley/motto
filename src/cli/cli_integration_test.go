package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, text := range map[string]string{"good": "feat: a\n\n# git's comment\n", "bad": "nope\n"} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	usage := "motto: usage: motto <message> | motto --file <path> | motto --version | motto help\nnext: run motto help for the full usage\n"
	for _, c := range []struct {
		args           []string
		code           int
		stdout, stderr string
	}{
		{[]string{"feat: a"}, 0, "", ""},
		{[]string{"--file", "good"}, 0, "", ""},
		{[]string{"Merge branch 'a'"}, 0, "", ""},
		{[]string{"Merge branch 'a'\n\nCo-Authored-By: A <a@example.com>"}, 1, "", "motto: the message holds a credit, \"Co-Authored-By:\"\nnext: take the credit out, since the commit's author is the only one named\n"},
		{[]string{"help"}, 0, page, ""},
		{[]string{"--help"}, 0, page, ""},
		{[]string{"--file", "bad"}, 1, "", "motto: \"nope\" is not <type>[(<scope>)][!]: <description>\nnext: write it like feat: add a check, or fix(cli)!: drop a flag\n"},
		{[]string{"--file", "missing"}, 2, "", "motto: open missing: "},
		{nil, 2, "", usage},
		{[]string{"--file"}, 2, "", usage},
		{[]string{"-x"}, 2, "", usage},
		{[]string{"--version"}, 0, "motto (devel)\n", ""},
		{[]string{"-v"}, 0, "motto (devel)\n", ""},
		{[]string{"feat: a", "b"}, 2, "", usage},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(c.args, &stdout, &stderr); code != c.code || stdout.String() != c.stdout || !strings.HasPrefix(stderr.String(), c.stderr) || c.stderr == "" && stderr.Len() > 0 {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", c.args, code, stdout.String(), stderr.String())
		}
	}
	if err := os.WriteFile("motto.toml", []byte("version = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"feat: a"}, &stdout, &stderr); code != 2 || stderr.String() != "motto: motto.toml has version 2, and motto reads version 1\nnext: fix motto.toml, then run motto again\n" {
		t.Errorf("a bad config: exit %d, stderr %q", code, stderr.String())
	}
}

func BenchmarkRun(b *testing.B) {
	b.Chdir(b.TempDir())
	if err := os.WriteFile("message", []byte("feat: add a flag\n"), 0o644); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if Run([]string{"--file", "message"}, &bytes.Buffer{}, &bytes.Buffer{}) != 0 {
			b.Fatal("motto refused feat: add a flag")
		}
	}
}
