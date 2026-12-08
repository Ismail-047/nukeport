# Contributing to Nukeport

Thanks for helping. This guide takes you from idea to merged pull request. Most changes need about 10 minutes of setup.

## Before you start

- **Small fixes** (typos, docs, an obvious one-line bug): open a pull request straight away.
- **Anything bigger** (new flags, behaviour changes, new platforms): [open an issue](https://github.com/ixismail/nukeport/issues/new/choose) first, so we can agree on the approach before you write code.
- **Security problems**: don't open a public issue. Follow [SECURITY.md](SECURITY.md).

Look for issues labelled [`good first issue`](https://github.com/ixismail/nukeport/labels/good%20first%20issue) if you're new here.

## 1. Set up

You need [Go](https://go.dev/dl/) (the version in [`go.mod`](go.mod) or newer) and Git.

```sh
# Fork the repo on GitHub, then:
git clone https://github.com/<your-username>/nukeport.git
cd nukeport
go build -o bin/ ./cmd/nuke    # builds bin/nuke (bin\nuke.exe on Windows)
./bin/nuke --help
```

## 2. Make your change

Create a branch named after the change:

```sh
git checkout -b fix/windows-ipv6-port    # or feat/json-output, docs/install-steps
```

**Where things live:**

| Path | What it does |
|---|---|
| `cmd/nuke/` | Entry point |
| `internal/cli/` | Arguments, flags, help text, exit codes |
| `internal/nuker/` | Finding and stopping processes: `windows.go`, `mac.go`, `linux.go`, `stop.go` |
| `internal/nuker/testdata/` | Real output captured from `netstat`, `ss`, `lsof` and `/proc` |

**Project rules:**

1. **Keep parsing separate from system calls.** Code that reads a tool's output must be a pure function (text in, result out) with table-driven tests. See `findListeningPID` and its tests.
2. **Every bug fix comes with a test that fails without the fix.**
3. **Use real tool output.** If a bug comes from output we didn't expect, save the real output in `testdata/` and test against it. Save it byte for byte: don't retype it or change its line endings.
4. **No third-party dependencies.** Nukeport uses only Go's standard library. Discuss in an issue first if you think one is needed.
5. **Think about all three systems.** A change on one OS shouldn't break the others. CI tests Windows, macOS and Linux, but say in your PR which ones you tested by hand.

## 3. Check before you push

Run the same checks as CI:

```sh
go vet ./...
go test ./...
gofmt -l .      # should print nothing; fix with: gofmt -w .
```

## 4. Commit and open a pull request

We use [Conventional Commits](https://www.conventionalcommits.org/). Start the **pull request title** with one of these types:

| Type | Use it for | Example |
|---|---|---|
| `feat` | A new feature | `feat: add --json output` |
| `fix` | A bug fix | `fix(windows): match IPv6 listeners on [::1]` |
| `docs` | Documentation only | `docs: explain exit codes in the README` |
| `test` | Tests only | `test: add ss output from Alpine` |
| `refactor` | Code change with no behaviour change | `refactor: split stop logic per OS` |
| `perf` | Faster or lighter | `perf: poll for exit every 50 ms` |
| `ci`, `build`, `chore` | CI, build or housekeeping | `ci: cache Go modules` |

- Add an OS as the scope when a change affects only one: `fix(linux): …`.
- For a breaking change, add `!` after the type (`feat!: …`) and explain it in the description.
- A check fails the pull request if the title doesn't follow this format. Your individual commit messages don't matter, because the pull request is squashed into one commit named after its title.

Then push your branch and open a pull request. Fill in the template and link the issue (`Fixes #123`).

## 5. Review and merge

- CI must pass on all three systems before review.
- The maintainer reviews within about a week. Expect questions; they're normal.
- Push fixes to the same branch; the pull request updates by itself.
- Once approved, it's **squashed and merged**, and your change ships in the next release.

## Releases (maintainers only)

Releases follow [Semantic Versioning](https://semver.org/), based on the merged pull requests since the last release:

| Merged since the last release | Next version |
|---|---|
| Only `fix`, `docs`, `perf` and similar | Patch: `v1.0.0` → `v1.0.1` |
| At least one `feat` | Minor: `v1.0.0` → `v1.1.0` |
| A breaking change (`!`) | Major: `v1.0.0` → `v2.0.0` |

```sh
git checkout main && git pull
git tag v1.1.0
git push origin v1.1.0
```

The [release workflow](.github/workflows/release.yml) tests, builds and publishes the release. The changelog is written from the pull request titles.

## Code of conduct

Everyone taking part agrees to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
