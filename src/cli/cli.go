package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/whaaaley/motto/src/rules"
)

const page = `NAME
    motto - check that a commit message is one Conventional Commits line

SYNOPSIS
    motto <message>
    motto --file <path>
    motto --version
    motto help

DESCRIPTION
    Motto reads one commit message, drops what git adds to a message
    file, and checks that the rest is one line of the form
    <type>[(<scope>)][!]: <description>, as motto.toml allows.
    A subject git writes itself, such as a merge, passes unchecked.
    Any message that credits a co-author, a tool or its session is
    refused, even one that git wrote.

OPTIONS
    --file <path>
        Read the message from <path>, as a commit-msg hook does.

    --version, -v
        Print the version motto was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    the message passes, and nothing is printed
    1    the message breaks a rule, named on stderr
    2    motto could not check it, for the reason on stderr

FILES
    ./motto.toml
        Optional: version = 1, types and scopes.
`

func Run(args []string, stdout, stderr io.Writer) int {
	stop := func(code int, reason, next string) int {
		fmt.Fprintf(stderr, "motto: %s\nnext: %s\n", reason, next)
		return code
	}
	var message string
	switch {
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		fmt.Fprint(stdout, page)
		return 0
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		fmt.Fprintln(stdout, "motto", version())
		return 0
	case len(args) == 2 && args[0] == "--file":
		data, err := os.ReadFile(args[1])
		if err != nil {
			return stop(2, err.Error(), "give --file the path of a commit message")
		}
		message = string(data)
	case len(args) == 1 && !strings.HasPrefix(args[0], "-"):
		message = args[0]
	default:
		return stop(2, "usage: motto <message> | motto --file <path> | motto --version | motto help", "run motto help for the full usage")
	}
	message = rules.Clean(message)
	var failure *rules.Failure
	if errors.As(rules.Credit(message), &failure) {
		return stop(1, failure.Reason, failure.Next)
	}
	if rules.FromGit(message) {
		return 0
	}
	r, err := rules.Load()
	if err != nil {
		return stop(2, err.Error(), "fix "+rules.Path+", then run motto again")
	}
	if errors.As(r.Check(message), &failure) {
		return stop(1, failure.Reason, failure.Next)
	}
	return 0
}
