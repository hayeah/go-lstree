package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"github.com/hayeah/go-lstree"
)

func main() {
	depth := flag.Int("depth", 0, "Max recursion depth (1 = flat, 0 = unlimited)")
	sortBy := flag.String("sort", "", "Sort by: path (default), modified, size, name")
	desc := flag.Bool("desc", false, "Sort descending")
	limit := flag.Int("limit", 0, "Max entries (0 = unlimited)")
	offset := flag.Int("offset", 0, "Skip first N entries")
	jsonOut := flag.Bool("json", false, "Output as JSON")
	long := flag.Bool("long", false, "Long format: size, modified, path")
	noIgnore := flag.Bool("no-ignore", false, "Disable ignore rules")

	// Custom usage for repeatable --glob
	var globs []string
	flag.Func("glob", "Glob filter (repeatable, ! prefix to exclude)", func(s string) error {
		globs = append(globs, s)
		return nil
	})

	flag.Parse()

	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}

	// Resolve root to absolute for ignorer
	fsys := os.DirFS(root)

	var ignorer lstree.Ignorer
	if *noIgnore {
		ignorer = nil // Walk handles nil as no-op
	} else {
		var err error
		ignorer, err = lstree.NewIgnorer(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to create ignorer: %v\n", err)
		}
	}

	q := lstree.Query{
		MaxDepth:   *depth,
		Globs:      globs,
		Sort:       *sortBy,
		Descending: *desc,
		Limit:      *limit,
		Offset:     *offset,
		NoIgnore:   *noIgnore,
	}

	// Long format and sort by modified/size imply stat
	if *long || *sortBy == "modified" || *sortBy == "size" {
		q.Stat = true
	}

	result, err := lstree.List(fsys, q, ignorer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(result)
		return
	}

	for _, e := range result.Entries {
		if *long {
			mod := ""
			if !e.ModTime.IsZero() {
				mod = e.ModTime.UTC().Format("2006-01-02T15:04:05Z")
			}
			fmt.Printf("%8d  %s  %s\n", e.Size, mod, formatPath(e))
		} else {
			fmt.Println(formatPath(e))
		}
	}
}

func formatPath(e lstree.Entry) string {
	if e.IsDir {
		return e.Path + "/"
	}
	return e.Path
}

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: lstree [flags] [root]\n\n")
		fmt.Fprintf(os.Stderr, "List directory tree with filtering, sorting, and pagination.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		examples := []string{
			"lstree --glob '**/*.epub' ~/Dropbox/epubs",
			"lstree --glob '**/*.epub' --sort modified --desc --long ~/Dropbox/epubs",
			"lstree --depth 1 ~/Dropbox/epubs",
			"lstree --glob '**/*.epub' --json ~/Dropbox/epubs",
		}
		for _, ex := range examples {
			fmt.Fprintf(os.Stderr, "  %s\n", ex)
		}
	}
}
