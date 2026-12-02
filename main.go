package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Go File Searcher")
	fmt.Println("----------------")

	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <directory> <search term> [extension] [minimum size in bytes]")
		return
	}

	directory := os.Args[1]
	searchTerm := os.Args[2]
	extension := ""
	minSize := int64(0)

	if len(os.Args) >= 4 {
		extension = os.Args[3]
	}

	if len(os.Args) >= 5 {
		size, err := strconv.ParseInt(os.Args[4], 10, 64)
		if err != nil || size < 0 {
			fmt.Println("Error: Minimum file size must be a non-negative number.")
			return
		}
		minSize = size
	}

	fmt.Println("Directory to search:", directory)
	fmt.Println("Searching for:", searchTerm)

	if extension != "" {
		fmt.Println("File extension:", extension)
	}

	if minSize > 0 {
		fmt.Println("Minimum file size:", minSize, "bytes")
	}

	info, err := os.Stat(directory)
	if err != nil {
		fmt.Println("Error accessing directory:", err)
		return
	}

	if !info.IsDir() {
		fmt.Println("Error: The specified path is not a directory.")
		return
	}

	found := false

	err = filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			fmt.Println("Error accessing:", path, err)
			return nil
		}

		if !info.IsDir() && (searchTerm == "*" || strings.Contains(strings.ToLower(info.Name()), strings.ToLower(searchTerm))) {
			if (extension == "" || strings.EqualFold(filepath.Ext(info.Name()), extension)) &&
				info.Size() >= minSize {
				fmt.Println(path)
				found = true
			}
		}

		return nil
	})

	if err != nil {
		fmt.Println("Error searching directory:", err)
		return
	}

	if !found {
		fmt.Println("No matching files found.")
	}
}
