package commit

import "testing"

func TestParseReadsTheSubject(t *testing.T) {
	for message, want := range map[string]Commit{
		"feat: add x":            {Type: "feat", Description: "add x"},
		"fix(cli): drop y":       {Type: "fix", Scope: "cli", Description: "drop y"},
		"Feat!: a: b":            {Type: "Feat", Description: "a: b", Breaking: true},
		"refactor(a/b c)!: z":    {Type: "refactor", Scope: "a/b c", Description: "z", Breaking: true},
		"fix: a\r\n\r\nbody\r\n": {Type: "fix", Description: "a"},
	} {
		if got, err := Parse(message); err != nil || got != want {
			t.Errorf("%q: got %+v, %v; want %+v", message, got, err, want)
		}
	}
	for _, message := range []string{"", "add x", "feat:add x", "feat: ", "feat:  ", "feat(): x", "feat( ): x", "feat (cli): x", "feat !: x", "feat(a)(b): x", ": x", "1x: y", "\nfeat: x", "feat: a\rb", "feat(a\rb): x"} {
		if got, err := Parse(message); err == nil || got != (Commit{}) {
			t.Errorf("%q: got %+v, %v; want an error", message, got, err)
		}
	}
}

func TestIsComparesInEitherCase(t *testing.T) {
	if c := (Commit{Type: "FEAT"}); !c.Is("feat") || c.Is("fix") {
		t.Fatal("FEAT is a feat and no fix")
	}
}

func TestParseFindsABreakingFooter(t *testing.T) {
	for body, want := range map[string]bool{
		"BREAKING CHANGE: b":                                true,
		"BREAKING-CHANGE: b":                                true,
		"why\n\nRefs: #1\nBREAKING CHANGE: b":               true,
		"why\n\nFixes #1\nBREAKING CHANGE: b":               true,
		"BREAKING CHANGE: b\n\nRefs: #1":                    true,
		"```\ncode\n```\n\nBREAKING CHANGE: b":              true,
		"```\n~~~\n```\n\nBREAKING CHANGE: b":               true,
		"```a``` is code\n\nBREAKING CHANGE: b":             true,
		"BREAKING CHANGE: \n  b":                            true,
		"BREAKING-CHANGE:  \n\nb":                           true,
		"BREAKING CHANGE: \n```\nb\n```":                    true,
		"Refs: #1\n```\n\ncode\n```\nBREAKING CHANGE: b":    true,
		"```\ncode\n```\nBREAKING CHANGE: b":                false,
		"BREAKING CHANGE: ":                                 false,
		"BREAKING-CHANGE:  \n\n":                            false,
		"BREAKING CHANGE: \nRefs: #1\nmore":                 false,
		"breaking change: b":                                false,
		"BREAKING CHANGE:b":                                 false,
		"it says\nBREAKING CHANGE: in the middle":           false,
		"Refs: #1\n\nit says\nBREAKING CHANGE: b":           false,
		"```\n\nBREAKING CHANGE: an example\n```":           false,
		"````\n```\n\nBREAKING CHANGE: an example\n````":    false,
		"~~~ text\n\nBREAKING CHANGE: an example":           false,
		"```\n``` go\n\nBREAKING CHANGE: an example\n```\n": false,
	} {
		if got, err := Parse("fix: a\n\n" + body); err != nil || got.Breaking != want {
			t.Errorf("%q: breaking %v, %v; want %v", body, got.Breaking, err, want)
		}
	}
	for _, message := range []string{"fix: a\nBREAKING CHANGE: b", "fix: a\nRefs: #1\nBREAKING CHANGE: b", "fix: a\nbody\n\nBREAKING CHANGE: b"} {
		if got, err := Parse(message); err != nil || got.Breaking {
			t.Errorf("%q: breaking %v, %v; want no footer without a blank line", message, got.Breaking, err)
		}
	}
}
