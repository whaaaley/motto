# motto reference

[Back to the README](../README.md)

The full behavior of the `commit` package's parser.

## The parser

`Breaking` is true for a `!` before the colon, or for a `BREAKING CHANGE: ` or `BREAKING-CHANGE: ` footer.
Such a footer counts only when text follows it and a blank line separates the subject from the body.
A footer starts a paragraph, or comes anywhere after another footer.
A footer's text runs on, across blank lines, until the next footer.
Fenced code holds no footers, so one shown in an example counts for nothing.
`c.Is("feat")` compares the type in either case, as the specification asks.
