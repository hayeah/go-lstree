package lstree

import (
	"io/fs"
	"path"
	"strings"

	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// Ignorer decides whether a path should be skipped during a walk.
type Ignorer interface {
	IsIgnored(relPath string, isDir bool) bool
}

// alwaysIgnored are directories that are always skipped regardless of settings.
var alwaysIgnored = map[string]bool{
	".git": true,
	".hg":  true,
	".svn": true,
}

// builtinIgnorePatterns is the default ignore list when no .gitignore is found.
var builtinIgnorePatterns = []string{
	"node_modules",
	"__pycache__",
	".venv",
	"*.egg-info",
	".mypy_cache",
	".pytest_cache",
	".ruff_cache",
	"target",
	".DS_Store",
	"Thumbs.db",
}

// NewIgnorer creates an Ignorer for the given root path.
// If .gitignore exists, uses go-git's gitignore.ReadPatterns.
// Otherwise, uses the builtin default ignore list.
// Always ignores .git/, .hg/, .svn/.
func NewIgnorer(rootPath string) (Ignorer, error) {
	billy := osfs.New(rootPath)
	patterns, err := gitignore.ReadPatterns(billy, nil)
	if err != nil {
		// No .gitignore or error reading — fall back to builtin
		return &builtinIgnorer{}, nil
	}
	if len(patterns) == 0 {
		return &builtinIgnorer{}, nil
	}
	return &gitIgnorer{
		matcher: gitignore.NewMatcher(patterns),
	}, nil
}

// NewIgnorerFS creates an Ignorer from an fs.FS.
// Reads .gitignore from the root of the filesystem.
// Falls back to builtin ignorer if no .gitignore found.
func NewIgnorerFS(fsys fs.FS) (Ignorer, error) {
	data, err := fs.ReadFile(fsys, ".gitignore")
	if err != nil {
		return &builtinIgnorer{}, nil
	}
	var patterns []gitignore.Pattern
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, gitignore.ParsePattern(line, nil))
	}
	if len(patterns) == 0 {
		return &builtinIgnorer{}, nil
	}
	return &gitIgnorer{
		matcher: gitignore.NewMatcher(patterns),
	}, nil
}

// nopIgnorer never ignores anything.
type nopIgnorer struct{}

func (nopIgnorer) IsIgnored(string, bool) bool { return false }

// gitIgnorer uses go-git's gitignore matcher.
type gitIgnorer struct {
	matcher gitignore.Matcher
}

func (g *gitIgnorer) IsIgnored(relPath string, isDir bool) bool {
	base := path.Base(relPath)
	if isDir && alwaysIgnored[base] {
		return true
	}
	parts := strings.Split(relPath, "/")
	return g.matcher.Match(parts, isDir)
}

// builtinIgnorer uses a hardcoded ignore list for non-git directories.
type builtinIgnorer struct{}

func (b *builtinIgnorer) IsIgnored(relPath string, isDir bool) bool {
	base := path.Base(relPath)
	if isDir && alwaysIgnored[base] {
		return true
	}
	for _, pat := range builtinIgnorePatterns {
		if strings.Contains(pat, "*") {
			if ok, _ := GlobMatch(pat, base); ok {
				return true
			}
		} else if base == pat {
			return true
		}
	}
	return false
}
