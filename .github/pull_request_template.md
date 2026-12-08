<!--
Thanks for contributing! Please check that the pull request title follows Conventional Commits,
for example "fix(windows): match IPv6 listeners". See CONTRIBUTING.md.
-->

## What and why

<!-- What does this change, and why is it needed? -->

Fixes #

## How I tested it

<!-- Tick every system you tested on by hand. CI also runs the tests on all three. -->

- [ ] Windows
- [ ] macOS
- [ ] Linux

<!-- The commands you ran and what you saw: -->

## Checklist

- [ ] `go vet ./...`, `go test ./...` and `gofmt -l .` pass locally
- [ ] Added or updated tests (bug fixes include a test that fails without the fix)
- [ ] New tool output (`netstat`, `ss`, `lsof`, ...) is saved in `internal/nuker/testdata/`
- [ ] Updated the README or `--help` text if behaviour changed
- [ ] No new third-party dependencies
