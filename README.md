# Go File Searcher

A simple command-line application written in Go that searches for files within a selected directory and its subdirectories.

## Features

- Recursively searches directories and subdirectories.
- Searches for partial filename matches.
- Performs case-insensitive filename searches.
- Filters files by extension.
- Allows filename and extension filters to be combined.
- Supports `*` to search all filenames.
- Filters files by minimum size in bytes.
- Checks for invalid directories and invalid size inputs.
- Displays a message when no matching files are found.
- Reports errors encountered during directory searching.

## How to Run

Open a terminal in the project directory and use:

```bash
go run main.go <directory> <search term> [extension] [minimum size]
```

The directory and search term are required. The extension and minimum file size are optional. The minimum size must be provided after the extension argument.

Use `*` as the search term to search all filenames.

## Examples

Search for files containing "notes":

```bash
go run main.go test-files notes
```

Search for all `.txt` files:

```bash
go run main.go test-files "*" .txt
```

Search for files containing "report" with the `.txt` extension:

```bash
go run main.go test-files report .txt
```

Search for all `.go` files:

```bash
go run main.go test-files "*" .go
```

Search for `.txt` files that are at least 100 bytes:

```bash
go run main.go test-files "*" .txt 100
```

Search for all files that are at least 100 bytes:

```bash
go run main.go test-files "*" "" 100
```

## Sample Test Directory

```text
test-files/
    example.go
    notes.txt
    report.txt
    subfolder/
        notes2.txt
```