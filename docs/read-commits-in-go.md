# Read commits in Go

[Start here](start.md)

## Read one message

`Parse` takes a whole message and gives you its parts:

```go
import "github.com/whaaaley/motto/commit"

c, err := commit.Parse("fix(cli)!: drop a flag")
```

| Field | Here |
| --- | --- |
| `c.Type` | `"fix"` |
| `c.Scope` | `"cli"` |
| `c.Description` | `"drop a flag"` |
| `c.Breaking` | `true` |

`err` is set when the first line is not a Conventional Commits line. Types, length and `motto.toml` are not checked here.

## Ask for a type

```go
if c.Is("feat") {
```

`Is` treats `Feat` and `feat` alike, as the specification asks.

## Find breaking changes

Give `Parse` the body too, not only the first line. A breaking change may be named at the end:

```
feat: read the new format

BREAKING CHANGE: the old format is gone
```

Here `c.Breaking` is `true` without a `!`. See [when a footer counts](reference.md#breaking-changes).
