---
name: motto
description: "Checks that a commit message is one Conventional Commits line, as a git commit-msg hook or by hand. Use when writing a commit message, when motto or a commit-msg hook refuses one, when editing motto.toml, or when reading commits from Go with motto's parser."
---

Write each commit as one line, `<type>[(<scope>)][!]: <description>`, in at most 72 characters with no body
Read `motto.toml` first when there is one, since it may list other types or limit the scopes
Motto reads it from the folder it runs in, which for the commit-msg hook is the repository's root
Motto checks commits in a repository of any language, and only motto itself needs Go

Choose the type by what the change does for a user: `feat` for something new or newly deprecated, `fix` for something that was wrong, and another type for the rest
[cadence](https://github.com/whaaaley/cadence) numbers the next release from these types, so a wrong one gives a wrong version

Put `!` before the colon when the change breaks something a user relies on, such as `feat!: drop the old flag`
There is no body to hold a `BREAKING CHANGE` footer

Never credit a co-author, a tool or its session in the message, since the commit's author is the only one it names

Let the commit-msg hook check the message rather than running motto before each commit
Follow the `next:` line when it refuses one, and never pass `--no-verify`

Read exit 1 as a message to rewrite and exit 2 as a bad argument, message file or `motto.toml` to fix

Import `github.com/whaaaley/motto/commit` to read commits from Go, and give `commit.Parse` the whole message rather than its first line
A breaking change can sit in a footer, which the first line does not show

Run `motto --version` to see which release is installed, and `go install github.com/whaaaley/motto@latest` when it is behind the newest tag
A build outside a release prints `(devel)` or a pseudo-version, never a release tag
