# Go File Searcher

A simple command-line application written in Go that searches for files within a selected directory and its subdirectories.

## Features

- Recursively searches directories and subdirectories.
- Searches for partial filename matches.
- Supports case-insensitive filename searching.
- Filters files by extension.
- Allows filename and extension filters to be combined.
- Checks for invalid directories.
- Displays a message when no matching files are found.
- Reports errors encountered during directory searching.

## Requirements

- Go installed on your computer.
- A terminal such as PowerShell or Command Prompt.

## How to Run

Open a terminal in the project directory and use:


go run main.go <directory> <search term> [extension]


The directory and search term are required. The extension is optional.

## Examples

Search for files containing "notes":


go run main.go test-files notes


Search for all `.txt` files:


go run main.go test-files "" .txt


Search for files containing "report" with the `.txt` extension:


go run main.go test-files report .txt


Search for all `.go` files:


go run main.go test-files "" .go


## Sample Test Directory


test-files/
    example.go
    notes.txt
    report.txt
    subfolder/
        notes2.txt


## Project Repository

https://github.com/lrecoy/go-file-searcher