# Nukeport

[![CI](https://github.com/ixismail/nukeport/actions/workflows/ci.yml/badge.svg)](https://github.com/ixismail/nukeport/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**`nuke` frees a TCP port.** It finds the process listening on the port, asks you to confirm, and stops it: gently first, and by force only if it won't exit.

It's for the moment a dev server won't start because the port is taken (`EADDRINUSE`, "address already in use"). It works the same way on Windows, macOS and Linux, with no dependencies beyond tools the OS already ships.

![Demo: starting a dev server fails because port 8080 is taken; "nuke port 8080" finds the process, asks for confirmation, and shuts it down cleanly; the dev server then starts.](docs/demo.gif)

## Installation

One command, no Go needed.

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/ixismail/nukeport/main/install.sh | sh
```

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/ixismail/nukeport/main/install.ps1 | iex
```

Then open a new terminal and run `nuke --help`.

The installer:
- downloads the right file for your system and processor (64-bit Intel/AMD or ARM) from the [latest release](https://github.com/ixismail/nukeport/releases/latest)
- checks its SHA-256 checksum, and refuses to install anything that doesn't match
- puts `nuke` in `/usr/local/bin` (or `~/.local/bin` if that isn't writable) on macOS and Linux, and in `%LOCALAPPDATA%\Programs\nuke` on Windows, which it adds to your `PATH`

To install a specific version, set `NUKE_VERSION` first:

```sh
curl -fsSL https://raw.githubusercontent.com/ixismail/nukeport/main/install.sh | NUKE_VERSION=v1.0.0 sh
```

```powershell
$env:NUKE_VERSION = 'v1.0.0'; irm https://raw.githubusercontent.com/ixismail/nukeport/main/install.ps1 | iex
```

To choose the folder, set `NUKE_INSTALL_DIR` the same way.

### Download manually

Every [release](https://github.com/ixismail/nukeport/releases) has a ready-made file for Windows, macOS and Linux. Download the one for your system, unpack it, and put `nuke` (or `nuke.exe`) in a folder on your `PATH`.

### With Go

```sh
go install github.com/ixismail/nukeport/cmd/nuke@latest
```

This puts `nuke` in the `bin` folder inside `go env GOPATH`.

### Build from source

```sh
git clone https://github.com/ixismail/nukeport.git
cd nukeport
go build -o bin/ ./cmd/nuke
```

## Usage

```sh
nuke port <port> [--yes]
nuke --help | --version
```

| Flag | What it does |
|---|---|
| `-y`, `--yes` | Don't ask for confirmation. Use this in scripts. |
| `-h`, `--help` | Show help. |
| `-v`, `--version` | Show the version. |

Flags can go anywhere: `nuke port 3000 --yes` and `nuke -y port 3000` both work.

Output is plain text when piped or redirected, or when `NO_COLOR` is non-empty.

### Examples

Free port 3000, with a confirmation prompt:

```sh
nuke port 3000
```

The prompt defaults to **No**: only `y` or `yes` stops the process. Pressing Enter cancels.

Free port 8080 without asking, for example before starting a dev server:

```sh
nuke port 8080 --yes
```

### Exit codes

Scripts can tell exactly what happened:

| Code | Meaning |
|---|---|
| `0` | Every process on the port was stopped. |
| `1` | Something failed: a process couldn't be stopped, a lookup tool is missing, or the OS is unsupported. |
| `2` | The command was used incorrectly. |
| `3` | Nothing is listening on the port. |
| `4` | Cancelled at the prompt. |

To treat "already free" as success in a script:

```sh
nuke port 3000 --yes
case $? in
  0|3) ;;          # stopped, or nothing was running
  *) exit 1 ;;
esac
```

## How it works

`nuke` looks up only the processes **listening** on the port. Programs that are merely connected to it, such as a browser talking to your dev server, are left alone. The port must match exactly: `nuke port 80` never touches port 8080 or 8000.

| | Finds the process with | Asks it to stop with | Forces it with |
|---|---|---|---|
| **Windows** | `netstat -ano` | `taskkill` | `taskkill /F` |
| **macOS** | `lsof` | `SIGTERM` | `SIGKILL` |
| **Linux** | `ss` (falls back to `lsof`) | `SIGTERM` | `SIGKILL` |

A process gets 3 seconds to shut down after the stop request. Only then is it force-killed. If several processes share the port, for example a server and its worker processes, `nuke` stops all of them, and they share the same 3 seconds.

## Limitations

- **TCP only.** UDP ports aren't supported.
- **Console programs on Windows are force-killed straight away.** Windows can only ask a program with a window to close. Most dev servers (Node, Python, `go run`) have none, so they're stopped with `taskkill /F`.
- **Windows must be in English.** `nuke` reads the `LISTENING` state from `netstat`, and Windows translates that word.
- **Other users' processes need admin rights.** Use `sudo` on macOS and Linux, or an Administrator terminal on Windows.

## Troubleshooting

**`An Application Control policy has blocked this file` or `Permission denied` on Windows.** Smart App Control blocks programs you built yourself, because they aren't signed. You can turn it off under *Windows Security → App & browser control → Smart App Control*.

**`Something is listening on port 80, but it belongs to another user`.** The process is owned by another account, often root. Run the same command with `sudo`.

## Development

```sh
go test ./...
```

The parsers are tested against real output saved from `netstat`, `ss`, `lsof` and `/proc`, which lives in [`internal/nuker/testdata`](internal/nuker/testdata). On every push, [GitHub Actions](.github/workflows/ci.yml) runs the tests on Windows, macOS and Linux.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) for the steps, and open an [issue](https://github.com/ixismail/nukeport/issues/new/choose) before starting on anything big. Report security problems privately, as [SECURITY.md](SECURITY.md) explains.

## License

[MIT](LICENSE)
