//go:build ignore

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func hashSharedInclude(root string) string {
	dir := filepath.Join(root, "libs", "fltk", "include")
	var paths []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil || len(paths) == 0 {
		fmt.Printf("Error hashing shared headers, %v\n", err)
		os.Exit(1)
	}
	sort.Strings(paths)
	sum := sha256.New()
	for _, rel := range paths {
		body, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			fmt.Printf("Error reading shared header %s, %v\n", rel, err)
			os.Exit(1)
		}
		fileSum := sha256.Sum256(body)
		fmt.Fprintf(sum, "%s %s\n", rel, hex.EncodeToString(fileSum[:]))
	}
	return hex.EncodeToString(sum.Sum(nil))
}
