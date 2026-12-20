<h1 align="center">motto</h1>

<p align="center">
  <a href="https://github.com/whaaaley/motto/actions/workflows/check.yaml"><img src="https://github.com/whaaaley/motto/actions/workflows/check.yaml/badge.svg" alt="Check"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/motto"><img src="https://pkg.go.dev/badge/github.com/whaaaley/motto.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
</p>

Motto is a command-line tool that checks that a commit message is one [Conventional Commits](https://www.conventionalcommits.org/) line, `<type>[(<scope>)][!]: <description>`.
Its parser is also a Go package, `github.com/whaaaley/motto/commit`.

```sh
motto "feat(cli): add a flag"
# prints nothing and exits 0

motto "added a flag"
# motto: "added a flag" is not <type>[(<scope>)][!]: <description>
# next: write it like feat: add a check, or fix(cli)!: drop a flag
```

## Background

A history where every commit is one typed line can be read at a glance, and a program can number releases from it.
That holds only while every commit keeps to it, so motto refuses the ones that do not at the moment they are written, and says what to write instead.

Motto and [cadence](https://github.com/whaaaley/cadence), which numbers releases, read commits with the same parser, so the two never disagree on what a commit says.

## Install

With the Go version listed in [go.mod](go.mod), or later:

```sh
go install github.com/whaaaley/motto@latest
```

To check every commit in a repository, write this as `.hooks/commit-msg`, with the version you want, and make it executable:

```sh
#!/bin/sh
exec go run github.com/whaaaley/motto@v0.1.0 --file "$1"
```

Then run `git config core.hooksPath .hooks` in each clone.

## Usage

`motto help` prints this page, and `motto --help` prints the same.

```
NAME
    motto - check that a commit message is one Conventional Commits line

SYNOPSIS
    motto <message>
    motto --file <path>
    motto help

DESCRIPTION
    Motto reads one commit message, drops what git adds to a message
    file, and checks that the rest is one line of the form
    <type>[(<scope>)][!]: <description>, as motto.toml allows.
    A subject git writes itself, such as a merge, passes unchecked.

OPTIONS
    --file <path>
        Read the message from <path>, as a commit-msg hook does.

    help, --help
        Print this page.

EXIT STATUS
    0    the message passes, and nothing is printed
    1    the message breaks a rule, named on stderr
    2    motto could not check it, for the reason on stderr

FILES
    ./motto.toml
        Optional: version = 1, types and scopes.
```

## What it does

Motto first drops what git adds to a message file: the scissors line and everything below it, lines that start with `#`, and the blank lines around the rest.
A subject git writes itself passes unchecked, which is one that starts with `Merge `, `Revert "`, `fixup! `, `squash! ` or `amend! `.

Every other message must be a single line:

- The type is one of those listed, in lowercase.
- The scope is optional, and one of those listed when `motto.toml` lists any.
- One space follows the colon, then the description.
- The whole line is at most 72 characters.
- A breaking change is marked with `!` before the colon, since there is no body to hold a footer.

### motto.toml

Motto reads `motto.toml` from the current folder, which in a hook is the repository's root.
The file is optional, and so is every key but `version`:

```toml
version = 1
types = ["feat", "fix", "docs"]
scopes = ["cli", "parser"]
```

Without `types`, the types are `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `style` and `test`.
Motto refuses a file with another version, an unknown key or a value it cannot use, and exits 2.

### The parser

```go
c, err := commit.Parse("fix(cli)!: drop a flag")
// c.Type is "fix", c.Scope is "cli", c.Description is "drop a flag" and c.Breaking is true
```

`Parse` takes a whole message, body and footers included, and returns an error when its first line is not a Conventional Commits subject.
`Breaking` is true for a `!` before the colon, or for a `BREAKING CHANGE: ` or `BREAKING-CHANGE: ` footer.
The footer needs some text, and a blank line between the subject and the body.
A footer starts a paragraph or comes anywhere after another footer, whose text runs across blank lines until the next one.
Fenced code holds none, so a mention of one in the text or an example counts for nothing.
`c.Is("feat")` compares the type in either case, as the specification asks.

## Performance

### Size

<img src="results-size.svg" width="100%" alt="Lines of code of motto">

The chart counts motto's own Go code, tests included, without blanks, comments or generated code.
`scripts/loc.sh` draws it again from the tracked files.

## Project structure

```
main.go                       entry point
commit/                       the Conventional Commits parser, which other programs can import
src/
  cli/                        the command, its usage page and its exit codes
  rules/                      motto.toml, what git adds to a message, and the rules a subject keeps
SKILL.md                      rules for coding agents that write commits
AGENTS.md, CLAUDE.md          links to this README, for coding agents
.canon/                       motto's rules, checked by canon
.hooks/                       the maintainer's Git hooks
.parity/                      which files motto keeps in step with its sibling projects
results-size.svg              the lines-of-code chart above
scripts/
  check                       runs the lint, test and rule checks
  loc.sh                      draws results-size.svg
.github/workflows/            runs the checks
```

## Testing instructions

Run each check from the repository's root:

- `scripts/check lint` checks formatting with `gofmt`, runs `go vet ./...` for Linux, macOS and Windows, and fails when `results-size.svg` shows a different line count from the tracked files.
- `scripts/check test` runs `go test ./...`.
- `scripts/check decisions` runs [canon](https://github.com/whaaaley/canon) on the rules in `.canon/`.

## Code style

Motto is written in Go with one dependency, `github.com/pelletier/go-toml/v2`, which decodes `motto.toml`.
The code is formatted by `gofmt` and checked by `go vet`.

## Unsupported

These were left out on purpose:

- **A body.** A commit that needs one is usually two commits, and the reason behind a change belongs in the code or the docs, where it is kept up to date.
- **Rewriting a message.** Motto says what is wrong and leaves the message as it is.

## Common issues

**`the type "Feat" is not listed`.** Types are written in lowercase, so that one type never has two spellings in a history.

**`motto: the message has more than a subject line`.** Keep the first line, and mark a breaking change with `!`, such as `feat!: drop the old flag`.

**The hook does not run.** Git reads `core.hooksPath` from each clone's own config, so run `git config core.hooksPath .hooks` there, and check that the hook is executable.

## License

Motto is released under the [MIT license](LICENSE), copyright 2026 Dustin Dowell.
