package lstree

import (
	"io/fs"
	"iter"
	"path"
	"strings"
)

// Walk calls fn for each matching entry in fsys. Applies depth, glob, and
// ignore filters during traversal. fn returning fs.SkipDir skips subdirectories.
func Walk(fsys fs.FS, q Query, ignorer Ignorer, fn func(Entry) error) error {
	base := q.Base
	if base == "" {
		base = "."
	}

	return fs.WalkDir(fsys, base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compute path relative to base
		relPath := p
		if base != "." {
			relPath = strings.TrimPrefix(p, base+"/")
			if relPath == base {
				// The base directory itself — skip
				return nil
			}
		} else if relPath == "." {
			return nil
		}

		isDir := d.IsDir()

		// Ignore check
		if ignorer != nil && ignorer.IsIgnored(relPath, isDir) {
			if isDir {
				return fs.SkipDir
			}
			return nil
		}

		// Depth check
		if q.MaxDepth > 0 {
			depth := strings.Count(relPath, "/") + 1
			if depth > q.MaxDepth {
				if isDir {
					return fs.SkipDir
				}
				return nil
			}
		}

		// Glob check — only emit files that match. Directories are
		// always walked (so their children can be checked) but only
		// emitted when MaxDepth > 0 (flat listing mode).
		if len(q.Globs) > 0 && !isDir {
			ok, err := GlobsMatch(q.Globs, relPath)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
		}

		// In recursive mode (MaxDepth == 0), skip directory entries
		// from the result. Only emit them in flat listing mode where
		// seeing subdirectory names is useful.
		if isDir && q.MaxDepth == 0 {
			return nil
		}

		entry := Entry{
			Path:  relPath,
			IsDir: isDir,
		}

		// Stat if requested
		if q.needsStat() && !isDir {
			info, err := d.Info()
			if err != nil {
				return err
			}
			entry.Size = info.Size()
			entry.ModTime = info.ModTime()
		}

		return fn(entry)
	})
}

// Iter returns an iterator over matching entries with the same walk-time
// filtering as Walk (depth, glob, ignore). No sorting or pagination.
func Iter(fsys fs.FS, q Query, ignorer Ignorer) iter.Seq2[Entry, error] {
	return func(yield func(Entry, error) bool) {
		err := Walk(fsys, q, ignorer, func(e Entry) error {
			if !yield(e, nil) {
				return fs.SkipAll
			}
			return nil
		})
		if err != nil {
			yield(Entry{}, err)
		}
	}
}

// depthOf returns the depth of a relative path (number of segments).
func depthOf(relPath string) int {
	return strings.Count(relPath, "/") + 1
}

// baseName returns the last element of a slash-separated path.
func baseName(p string) string {
	return path.Base(p)
}
