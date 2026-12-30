#!/bin/sh
# Sets up gopherlings on Linux and macOS:
#   1. downloads the course to ~/gopherlings (skipped when run from a copy of it)
#   2. installs Go for your user if it is missing or too old
#   3. installs the gopherlings command in ~/.local/bin, and puts that on your PATH
# Nothing needs sudo. Running it again is safe, and is also how you update.
set -eu

REPO=https://github.com/hedi30/gopherlings.git
BIN=$HOME/.local/bin
GO_HOME=$HOME/.local/share/gopherlings

say() { printf '%s\n' "$*"; }
die() { printf 'error: %s\n' "$*" >&2; exit 1; }
on_path() { case ":$PATH:" in *":$1:"*) return 0 ;; *) return 1 ;; esac; }

# Sets COURSE to the course directory.
find_course() {
	case $0 in
	*install.sh)
		COURSE=$(cd "$(dirname "$0")" && pwd -P)
		if [ -d "$COURSE/info" ]; then return; fi
		;;
	esac
	# On macOS, git exists but does nothing until the developer tools are there.
	if ! git --version >/dev/null 2>&1; then
		if [ "$OS" = darwin ]; then die "git is missing. Run: xcode-select --install   then run me again"; fi
		die "git is missing. Install it with your package manager, then run me again"
	fi
	COURSE=${GOPHERLINGS_DIR:-$HOME/gopherlings}
	if [ -d "$COURSE/info" ]; then
		say "Updating $COURSE"
		git -C "$COURSE" pull --ff-only --tags || say "Could not update, using the course as it is."
	elif [ -e "$COURSE" ]; then
		die "$COURSE exists but is not gopherlings. Set GOPHERLINGS_DIR to another place"
	else
		say "Downloading the course to $COURSE"
		git clone "$REPO" "$COURSE"
	fi
	COURSE=$(cd "$COURSE" && pwd -P)
}

# True if the go command $1 can build the course. Go 1.21 and later download
# a newer version of themselves when the course needs one.
go_works() { (cd "$COURSE" && "$1" list ./cmd/gopherlings) >/dev/null 2>&1; }

# Sets GO_BIN to the directory of a working go command.
find_go() {
	say "Checking Go"
	for dir in "$(dirname "$(command -v go || echo /none/go)")" \
		/usr/local/go/bin /opt/homebrew/bin /usr/local/bin "$GO_HOME"/go*/go/bin; do
		if [ -x "$dir/go" ] && go_works "$dir/go"; then
			GO_BIN=$dir
			return
		fi
	done
	install_go
}

install_go() {
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) die "please install Go yourself from https://go.dev/dl/ and run me again" ;;
	esac

	TMP=$(mktemp -d)
	trap 'rm -rf "$TMP"' EXIT
	curl -fsSL 'https://go.dev/dl/?mode=json' -o "$TMP/list" || die "could not reach go.dev"
	# The newest version comes first. Each file entry lists its name before its sha256.
	file=$(sed -n 's/.*"filename": "\(go[0-9.]*\.'"$OS-$arch"'\.tar\.gz\)".*/\1/p' "$TMP/list" | head -n 1)
	sum=$(sed -n '/"filename": "'"$file"'"/,/"sha256"/s/.*"sha256": "\([0-9a-f]*\)".*/\1/p' "$TMP/list")
	if [ -z "$file" ] || [ -z "$sum" ]; then die "no Go download found for $OS-$arch"; fi

	say "Downloading $file"
	curl -fL --progress-bar "https://go.dev/dl/$file" -o "$TMP/go.tar.gz"
	if command -v sha256sum >/dev/null; then
		actual=$(sha256sum "$TMP/go.tar.gz")
	else
		actual=$(shasum -a 256 "$TMP/go.tar.gz")
	fi
	if [ "${actual%% *}" != "$sum" ]; then die "the Go download is damaged, please try again"; fi

	dest=$GO_HOME/${file%."$OS-$arch".tar.gz}
	mkdir -p "$dest"
	tar -C "$dest" -xzf "$TMP/go.tar.gz"
	GO_BIN=$dest/go/bin
	go_works "$GO_BIN/go" || die "the downloaded Go does not work here"
}

# Builds into a new file and renames it: macOS kills programs that are
# overwritten in place.
build() {
	(cd "$COURSE" && "$GO_BIN/go" build -ldflags "-X 'main.installedRoot=$COURSE'" -o "$1.new" ./cmd/gopherlings)
	mv -f "$1.new" "$1"
	say "Installed $1"
}

# Adds directory $1 to the PATH of the user's shell.
add_to_path() {
	if on_path "$1"; then return; fi
	line="export PATH=\"$1:\$PATH\"  # gopherlings"
	case ${SHELL##*/} in
	zsh) rc=${ZDOTDIR:-$HOME}/.zshrc ;;
	fish)
		rc=${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d/gopherlings.fish
		line="fish_add_path --global --move \"$1\""
		;;
	bash)
		rc=$HOME/.bashrc
		if [ "$OS" = darwin ]; then
			# Terminal.app starts login shells, which do not read .bashrc.
			rc=$HOME/.bash_profile
			if [ ! -e "$rc" ] && [ -e "$HOME/.profile" ]; then rc=$HOME/.profile; fi
		fi
		;;
	*) rc=$HOME/.profile ;;
	esac
	NEW_TERMINAL=yes
	if [ -e "$rc" ] && grep -qF "$line" "$rc"; then return; fi
	mkdir -p "$(dirname "$rc")"
	printf '\n%s\n' "$line" >>"$rc"
	say "Added $1 to your PATH in $rc"
}

main() {
	case $(uname -s) in
	Linux) OS=linux ;;
	Darwin) OS=darwin ;;
	*) die "this script supports Linux and macOS only" ;;
	esac
	NEW_TERMINAL=no

	find_course
	find_go

	mkdir -p "$BIN"
	build "$BIN/gopherlings"
	# An older copy from "go install" could otherwise be found first.
	old=$("$GO_BIN/go" env GOPATH)/bin/gopherlings
	if [ -e "$old" ]; then build "$old"; fi

	add_to_path "$GO_BIN"
	add_to_path "$BIN"

	# "gopherlings reset" needs this tag.
	if ! git -C "$COURSE" rev-parse -q --verify refs/tags/pristine >/dev/null 2>&1; then
		git -C "$COURSE" fetch -q --tags >/dev/null 2>&1 || true
	fi
	if [ "$OS" = linux ] && ! command -v gcc >/dev/null && ! command -v clang >/dev/null; then
		say "Note: the concurrency chapter needs a C compiler. Install gcc before you get there."
	fi

	say ""
	if [ "$NEW_TERMINAL" = yes ]; then
		say "Done! Open a new terminal and type: gopherlings"
	else
		say "Done! Type: gopherlings"
	fi
	say "The exercises are in $COURSE/exercises"
}

main "$@"
