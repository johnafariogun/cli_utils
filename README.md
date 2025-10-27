# cli_utils

A small Go CLI implementing basic unix utilities: `cat`, `ls`, `head`, and `tail`.

This project is intentionally minimal and uses only the Go standard library.

## Goals
- Provide simple command-line implementations for `cat`, `ls`, `head`, and `tail`.
- Follow the Unix philosophy: small, composable, and single-purpose commands.
- No external dependencies.

## Project layout

- `cmd/cli_utils/main.go` — CLI dispatch that calls package functions.
- `pkg/cat` — `Cat(args []string)` implementation.
- `pkg/ls`  — `LS(args []string)` implementation.
- `pkg/head` — `Head(args []string)` implementation.
- `pkg/tail` — `Tail(args []string)` implementation.

## Build

Open your shell and run from the project root:

WSL / Bash:
```bash
git clone https://github.com/johnafariogun/cli_utils
cd 'cli_utils'
go build -o cli_ cmd/cli_utils/main.go
```

Note: Ensure Go is installed and on your PATH before running these commands.

## Usage

Run the built CLI (binary name will be or `cli_`)

Examples (linux):

```powershell
# cat files
./cli_ cat file1.txt file2.txt

# ls current directory
./cli_ ls

# ls with long listing
./cli_ ls -l

# head: first 10 lines by default
./cli_ head file.txt

# head: first 3 lines
./cli_ head -n 3 file.txt

# tail: last 10 lines by default
./cli_ tail file.txt

# tail: last 5 lines
./cli_ tail -n 5 file.txt
```

All commands accept multiple files.

## Command details

- `cat`: streams one or more files to stdout. Prints an error to stderr for missing/unreadable files and continues with the next file.
- `ls`: lists directory entries. Supports `-l` for a simple long listing (`mode size name`). When a path is a file, it prints the file directly.
- `head`: accepts `-n N` (default 10) and prints the first N lines. When multiple files are given, it prints a header like `==> filename <==` between files.
- `tail`: accepts `-n N` (default 10) and prints the last N lines. Current implementation reads all lines into memory then prints the last N (simple and correct for text files; can be optimized for very large files).


