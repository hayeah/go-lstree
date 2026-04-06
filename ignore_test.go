package lstree

import (
	"testing"
	"testing/fstest"
	"time"
)

func TestIgnoreGitignore(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fsys := fstest.MapFS{
		".gitignore":           {Data: []byte("build/\n*.log\nsecret.txt\n"), ModTime: t0},
		"main.go":              {Data: []byte("package main"), ModTime: t0},
		"build/output.bin":     {Data: []byte("binary"), ModTime: t0},
		"build/cache/data.bin": {Data: []byte("cache"), ModTime: t0},
		"app.log":              {Data: []byte("log"), ModTime: t0},
		"src/app.log":          {Data: []byte("log"), ModTime: t0},
		"secret.txt":           {Data: []byte("secret"), ModTime: t0},
		"readme.txt":           {Data: []byte("readme"), ModTime: t0},
		".git/config":          {Data: []byte("[core]"), ModTime: t0},
	}

	ignorer, err := NewIgnorerFS(fsys)
	if err != nil {
		t.Fatal(err)
	}

	result, err := List(fsys, Query{}, ignorer)
	if err != nil {
		t.Fatal(err)
	}

	paths := map[string]bool{}
	for _, e := range result.Entries {
		paths[e.Path] = true
	}

	// Should be present
	for _, p := range []string{".gitignore", "main.go", "readme.txt"} {
		if !paths[p] {
			t.Errorf("expected %q to be present, but it was not", p)
		}
	}

	// Should be ignored
	for _, p := range []string{
		"build/output.bin",
		"build/cache/data.bin",
		"app.log",
		"secret.txt",
		".git/config",
	} {
		if paths[p] {
			t.Errorf("expected %q to be ignored, but it was present", p)
		}
	}
}

func TestIgnoreGitignoreNegation(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fsys := fstest.MapFS{
		".gitignore":      {Data: []byte("*.log\n!important.log\n"), ModTime: t0},
		"app.log":         {Data: []byte("log"), ModTime: t0},
		"important.log":   {Data: []byte("keep"), ModTime: t0},
		"debug.log":       {Data: []byte("debug"), ModTime: t0},
	}

	ignorer, err := NewIgnorerFS(fsys)
	if err != nil {
		t.Fatal(err)
	}

	result, err := List(fsys, Query{}, ignorer)
	if err != nil {
		t.Fatal(err)
	}

	paths := map[string]bool{}
	for _, e := range result.Entries {
		paths[e.Path] = true
	}

	if !paths["important.log"] {
		t.Error("expected important.log to be present (negation in .gitignore)")
	}
	if paths["app.log"] {
		t.Error("expected app.log to be ignored")
	}
	if paths["debug.log"] {
		t.Error("expected debug.log to be ignored")
	}
}

func TestIgnoreBuiltinDefaults(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// No .gitignore — should use builtin defaults
	fsys := fstest.MapFS{
		"main.go":                    {Data: []byte("package main"), ModTime: t0},
		"node_modules/pkg/index.js":  {Data: []byte("js"), ModTime: t0},
		"__pycache__/cache.pyc":      {Data: []byte("pyc"), ModTime: t0},
		".venv/lib/site.py":          {Data: []byte("py"), ModTime: t0},
		".DS_Store":                   {Data: []byte("ds"), ModTime: t0},
		".git/config":                {Data: []byte("[core]"), ModTime: t0},
		"src/app.go":                 {Data: []byte("package src"), ModTime: t0},
		".env":                       {Data: []byte("SECRET=x"), ModTime: t0},
	}

	ignorer, err := NewIgnorerFS(fsys)
	if err != nil {
		t.Fatal(err)
	}

	result, err := List(fsys, Query{}, ignorer)
	if err != nil {
		t.Fatal(err)
	}

	paths := map[string]bool{}
	for _, e := range result.Entries {
		paths[e.Path] = true
	}

	// Should be present
	for _, p := range []string{"main.go", "src/app.go", ".env"} {
		if !paths[p] {
			t.Errorf("expected %q to be present, but it was not", p)
		}
	}

	// Should be ignored by builtins
	for _, p := range []string{
		"node_modules/pkg/index.js",
		"__pycache__/cache.pyc",
		".venv/lib/site.py",
		".DS_Store",
		".git/config",
	} {
		if paths[p] {
			t.Errorf("expected %q to be ignored by builtin defaults, but it was present", p)
		}
	}
}

func TestIgnoreNoIgnore(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fsys := fstest.MapFS{
		".gitignore":       {Data: []byte("secret.txt\n"), ModTime: t0},
		"main.go":          {Data: []byte("package main"), ModTime: t0},
		"secret.txt":       {Data: []byte("secret"), ModTime: t0},
		".git/config":      {Data: []byte("[core]"), ModTime: t0},
		"node_modules/a.js": {Data: []byte("js"), ModTime: t0},
	}

	// With NoIgnore, no ignorer — pass nil
	result, err := List(fsys, Query{NoIgnore: true}, nil)
	if err != nil {
		t.Fatal(err)
	}

	paths := map[string]bool{}
	for _, e := range result.Entries {
		paths[e.Path] = true
	}

	// Everything should be present
	for _, p := range []string{".gitignore", "main.go", "secret.txt", ".git/config", "node_modules/a.js"} {
		if !paths[p] {
			t.Errorf("expected %q to be present with NoIgnore, but it was not", p)
		}
	}
}

func TestIgnoreGlobExclude(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fsys := fstest.MapFS{
		"alice.epub":              {Data: make([]byte, 100), ModTime: t0},
		"sci-fi/dune.epub":       {Data: make([]byte, 200), ModTime: t0},
		"sci-fi/draft.epub":      {Data: make([]byte, 50), ModTime: t0},
		"readme.txt":             {Data: []byte("readme"), ModTime: t0},
	}

	// Glob: all epubs except ones named "draft*"
	result, err := List(fsys, Query{
		Globs: []string{"**/*.epub", "!**/draft*"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	paths := map[string]bool{}
	for _, e := range result.Entries {
		paths[e.Path] = true
	}

	if !paths["alice.epub"] {
		t.Error("expected alice.epub")
	}
	if !paths["sci-fi/dune.epub"] {
		t.Error("expected sci-fi/dune.epub")
	}
	if paths["sci-fi/draft.epub"] {
		t.Error("expected sci-fi/draft.epub to be excluded by glob negation")
	}
	if paths["readme.txt"] {
		t.Error("expected readme.txt to be excluded by glob (not matching **/*.epub)")
	}
}
