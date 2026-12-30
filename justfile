set positional-arguments

default:
    @just --list

# Build Prado View for this platform, or macos, windows or linux.
build platform="":
    python3 -B scripts/build-gui.py "$1"

# Build and launch Prado View, optionally opening a recording.
run *args: build
    "bin/{{if os() == "macos" { "PradoView.app/Contents/MacOS/PradoView" } else if os() == "windows" { "PradoView.exe" } else { "pradoview" }}}" "$@"

# Run the Go and frontend tests.
test:
    go test -timeout 30m ./...
    cd web && npm ci && npm run check && npm test

alias go-build := build
alias go-run := run
