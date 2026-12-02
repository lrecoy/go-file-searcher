
# Go File Searcher

A simple command-line application written in Go that searches for files within a selected directory and its subdirectories.

## Project Information

- **Author:** Logan Recoy
- **Course:** CSC 461 – Programming Languages
- **Project Track:** Track 1 – Learn a New Programming Language and Build an Application
- **Programming Language:** Go

## Requirements

- Go must be installed on your computer.
- A terminal or command prompt is needed to run the application.
- No external packages are required. The application uses Go's standard library.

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

## Setup and How to Run

1. Make sure Go is installed on your computer.
2. Download or clone the project from the GitHub repository.
3. Open a terminal in the project directory.
4. Run the application using:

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

## GitHub Repository

The source code and project files are available at:

https://github.com/lrecoy/go-file-searcher

## Author

Logan Recoy  
CSC 461 – Programming Languages  
Track 1 – Learn a New Programming Language and Build an Application
