# Start here

Motto checks that a commit message is one line that people and programs can read.

## 1. Check a message

```sh
motto "added a flag"
```

Motto says what is wrong and what to write instead:

```
motto: "added a flag" is not <type>[(<scope>)][!]: <description>
next: write it like feat: add a check, or fix(cli)!: drop a flag
```

A good message prints nothing:

```sh
motto "feat(cli): add a flag"
```

The line has four parts:

| Part | Here | Says |
| --- | --- | --- |
| type | `feat` | what kind of change it is |
| scope | `(cli)` | which part changed; may be left out |
| `!` | not used | that the change breaks something for users |
| description | `add a flag` | what changed |

## 2. Check every commit

Save this as `.hooks/commit-msg` in your repository:

```sh
#!/bin/sh
exec go run github.com/whaaaley/motto@v0.2.36 --file "$1"
```

Then let Git use it. Each clone needs this once:

```sh
chmod +x .hooks/commit-msg
git config core.hooksPath .hooks
```

Git now refuses a commit whose message motto refuses.

## What next

| I want to | Read |
| --- | --- |
| use other types, or limit the scopes | [Choose types and scopes](choose-types.md) |
| read commits in a Go program | [Read commits in Go](read-commits-in-go.md) |
| know what motto wants from me | [Common problems](reference.md#common-problems) |
| look something up | [Reference](reference.md) |
