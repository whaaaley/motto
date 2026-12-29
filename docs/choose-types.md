# Choose types and scopes

[Start here](start.md)

## Allow only some types

This `motto.toml`, in your repository's root, allows three types:

```toml
version = 1
types = ["feat", "fix", "docs"]
```

```
motto: the type "chore" is not listed
next: use one of feat, fix, docs
```

Your list replaces motto's own, so name every type you want. Without `types`, [motto's list](reference.md#types) holds.

## Limit the scopes

A scope is the part in parentheses. This allows two:

```toml
version = 1
scopes = ["cli", "parser"]
```

```
motto: the scope "web" is not listed
next: use one of cli, parser, or no scope
```

A message without a scope still passes. Without `scopes`, any scope does.
