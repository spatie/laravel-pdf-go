package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/mod/zip"
)

func main() {
	root, err := filepath.Abs("../..")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	files, err := zip.CheckDir(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Module archive valid: %d files\n", len(files.Valid))
}
