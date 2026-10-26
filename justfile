set positional-arguments
export AEB_INVOCATION_DIR := invocation_directory()

default:
    @just --list

# Build the portable app from an official AEB Windows installer or ZIP.
build aeb:
    python3 -B scripts/build.py build "$1"

# Verify the final bundle, native dependencies, and transfer ZIP.
check:
    python3 -B scripts/build.py check

# Test installer handling and cleanup/output safety without Wine or downloads.
test:
    python3 -B -m unittest discover -s tests -v

# Remove generated packages and abandoned build work, never installed user data.
clean:
    python3 -B scripts/build.py clean
