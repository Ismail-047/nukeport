#!/bin/sh
# Installs nuke on macOS or Linux from the latest GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/ixismail/nukeport/main/install.sh | sh
#
# Optional settings (environment variables):
#   NUKE_VERSION      a release tag such as v1.2.0 (default: the latest release)
#   NUKE_INSTALL_DIR  where to put nuke (default: /usr/local/bin if writable, otherwise ~/.local/bin)
#
# For example:
#   curl -fsSL https://raw.githubusercontent.com/ixismail/nukeport/main/install.sh | NUKE_VERSION=v1.2.0 sh

set -eu

REPO="ixismail/nukeport"

fail() {
	echo "nuke installer: $*" >&2
	exit 1
}

# Download $1 to the file $2 with curl or wget, whichever is available
download() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2" || fail "could not download $1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q "$1" -O "$2" || fail "could not download $1"
	else
		fail "curl or wget is needed to download nuke"
	fi
}

# Print the SHA-256 of file $1
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		fail "sha256sum or shasum is needed to verify the download"
	fi
}

main() {
	case "$(uname -s)" in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	*) fail "unsupported system $(uname -s). On Windows, run this in PowerShell instead:
  irm https://raw.githubusercontent.com/$REPO/main/install.ps1 | iex" ;;
	esac

	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "unsupported processor $(uname -m). Only 64-bit Intel/AMD and ARM are supported." ;;
	esac

	version="${NUKE_VERSION:-latest}"
	if [ -n "${NUKE_BASE_URL:-}" ]; then
		base_url="$NUKE_BASE_URL" # only used to test the installer against a local server
	elif [ "$version" = "latest" ]; then
		base_url="https://github.com/$REPO/releases/latest/download"
	else
		base_url="https://github.com/$REPO/releases/download/$version"
	fi

	archive="nuke_${os}_${arch}.tar.gz"
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT

	echo "Downloading nuke ($version) for $os/$arch..."
	download "$base_url/$archive" "$tmp/$archive"
	download "$base_url/checksums.txt" "$tmp/checksums.txt"

	# Refuse to install anything that doesn't match the published checksum
	expected=$(grep " $archive\$" "$tmp/checksums.txt" | cut -d ' ' -f 1)
	[ -n "$expected" ] || fail "$archive is not listed in checksums.txt"
	actual=$(sha256 "$tmp/$archive")
	[ "$expected" = "$actual" ] || fail "checksum mismatch for $archive: the download may be corrupted"

	tar -xzf "$tmp/$archive" -C "$tmp" nuke

	if [ -n "${NUKE_INSTALL_DIR:-}" ]; then
		dir="$NUKE_INSTALL_DIR"
	elif [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
		dir=/usr/local/bin
	else
		dir="$HOME/.local/bin"
	fi

	mkdir -p "$dir" || fail "could not create $dir"
	mv "$tmp/nuke" "$dir/nuke" || fail "could not write to $dir (try NUKE_INSTALL_DIR=<folder>)"
	chmod +x "$dir/nuke"

	esc=$(printf '\033') # strip color codes; written this way because macOS sed has no \x1b
	echo "Installed $("$dir/nuke" --version | sed "s/${esc}\[[0-9;]*m//g") to $dir/nuke"

	case ":$PATH:" in
	*":$dir:"*)
		echo "Run 'nuke --help' to get started."
		;;
	*)
		echo
		echo "$dir is not on your PATH yet. Add this line to your shell profile (~/.zshrc, ~/.bashrc, ...):"
		echo "  export PATH=\"$dir:\$PATH\""
		echo "then open a new terminal and run 'nuke --help'."
		;;
	esac
}

main
