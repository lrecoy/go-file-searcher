package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("Go File Searcher")
	fmt.Println("----------------")

	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <directory> <search term> [extension]")
		return
	}

	directory := os.Args[1]
	searchTerm := os.Args[2]
	extension := ""

	if len(os.Args) >= 4 {
		extension = os.Args[3]
	}

	fmt.Println("Directory to search:", directory)
	fmt.Println("Searching for:", searchTerm)

	if extension != "" {
		fmt.Println("File extension:", extension)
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

		if !info.IsDir() && strings.Contains(strings.ToLower(info.Name()), strings.ToLower(searchTerm)) {
			if extension == "" || strings.EqualFold(filepath.Ext(info.Name()), extension) {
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
