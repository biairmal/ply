---
name: go-testing
description: How to write Go tests in this project. Use when adding or changing a _test.go file, or when the coverage check fails.
---

# Go testing

- **Test behaviour through the exported API.** A test should survive a rewrite of the code behind it.
- **Use a table when cases differ only in data.** Name each case after the behaviour, and run it with `t.Run`. Write
  separate tests when the steps differ; a table with flags and branches hides what it checks.
- **Use the real thing where it is fast:** `t.TempDir`, `httptest`, `fstest.MapFS`, or the real database in a container.
  Write a small fake for what is slow or external. Keep it in the test file and give it the consumer's interface.
- **Control time.** Use `testing/synctest` for timers, deadlines and goroutines, so that no test sleeps.
- **Check errors with `errors.Is` or `errors.As`.** Match message text only when a person reads that message.
- **Report got and want, with the input.** Mark helpers with `t.Helper()`, and use `t.Context()` for cancellation.
- **Fuzz code that parses outside input.** Commit the inputs that failed.
- **Skip slow integration tests** when `testing.Short()` is set, so that `go test -short ./...` stays fast.

## When coverage is too low

Open the report with `go tool cover -html=.ply/tmp/coverage.out`. Look for behaviour without a test, starting with error
paths, and test that. Delete code that nothing can reach. If what is left is not worth testing, ask a person whether to
lower `coverage_min` in `.ply.yml`, with the reason, and then run `ply render`.
