package lstree

import (
	"path"
	"time"
)

// Entry represents a file or directory found during a tree walk.
type Entry struct {
	Path    string    `json:"path"`
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size,omitempty"`
	ModTime time.Time `json:"modified,omitempty"`
}

// Name returns the base name of the entry's path.
func (e Entry) Name() string {
	return path.Base(e.Path)
}

// Query defines parameters for listing a directory tree.
type Query struct {
	Base       string   // subdirectory to walk from (default: ".")
	MaxDepth   int      // 0 = unlimited, 1 = flat listing
	Globs      []string // include patterns; "!" prefix = exclude
	Stat       bool     // populate Size/ModTime
	Sort       string   // "path" (default), "modified", "size", "name"
	Descending bool
	NoIgnore   bool // disable all ignore processing
	Limit      int  // 0 = unlimited
	Offset     int
}

// needsStat returns true if the query requires stat information.
func (q Query) needsStat() bool {
	if q.Stat {
		return true
	}
	return q.Sort == "modified" || q.Sort == "size"
}

// Result holds the output of a List query.
type Result struct {
	Entries []Entry `json:"entries"`
	Total   int     `json:"total"`
	Offset  int     `json:"offset"`
	Limit   int     `json:"limit"`
}
