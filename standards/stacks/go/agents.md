## Go

- Handle an error or return it, once. Wrap it with what you were doing (`load config: %w`), and log it only where it
  stops.
- Pass dependencies in through constructors. Keep package-level variables for values that never change: sentinel errors,
  compiled patterns, build info.
- Define an interface where it is used, with only the methods used there. Return concrete types.
- Name a package after what it provides. Split by feature before splitting by layer.
- Whoever starts a goroutine decides how it stops and waits for it.
- Use the standard library first. A new dependency needs a reason in the pull request.
- Panic only for a programmer's mistake at start-up.
- For tests, use the `go-testing` skill.

| Rule | Enforced by |
|---|---|
| `context.Context` is the first parameter | revive `context-as-argument` |
| Errors are checked, wrapped with `%w`, and compared with `errors.Is` or `errors.As` | errcheck, errorlint |
| Exported names have doc comments | revive `exported` |
| Code is formatted | gofumpt, through `task go:lint` |
| No data races in tested code | `go test -race` in CI |
| No known vulnerabilities in code we call | govulncheck: `task go:vuln` |
