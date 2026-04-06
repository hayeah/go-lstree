package lstree

import (
	"io/fs"
	"sort"
	"strings"
)

// List executes a full query: walk + filter + sort + paginate.
func List(fsys fs.FS, q Query, ignorer Ignorer) (Result, error) {
	var entries []Entry

	err := Walk(fsys, q, ignorer, func(e Entry) error {
		entries = append(entries, e)
		return nil
	})
	if err != nil {
		return Result{}, err
	}

	// Sort
	sortEntries(entries, q.Sort, q.Descending)

	total := len(entries)

	// Paginate
	if q.Offset > 0 {
		if q.Offset >= len(entries) {
			entries = nil
		} else {
			entries = entries[q.Offset:]
		}
	}
	if q.Limit > 0 && len(entries) > q.Limit {
		entries = entries[:q.Limit]
	}

	if entries == nil {
		entries = []Entry{}
	}

	return Result{
		Entries: entries,
		Total:   total,
		Offset:  q.Offset,
		Limit:   q.Limit,
	}, nil
}

func sortEntries(entries []Entry, sortBy string, desc bool) {
	if sortBy == "" {
		sortBy = "path"
	}

	sort.SliceStable(entries, func(i, j int) bool {
		var less bool
		switch sortBy {
		case "path":
			less = entries[i].Path < entries[j].Path
		case "name":
			ni := baseName(entries[i].Path)
			nj := baseName(entries[j].Path)
			if ni == nj {
				less = entries[i].Path < entries[j].Path
			} else {
				less = strings.ToLower(ni) < strings.ToLower(nj)
			}
		case "modified":
			if entries[i].ModTime.Equal(entries[j].ModTime) {
				less = entries[i].Path < entries[j].Path
			} else {
				less = entries[i].ModTime.Before(entries[j].ModTime)
			}
		case "size":
			if entries[i].Size == entries[j].Size {
				less = entries[i].Path < entries[j].Path
			} else {
				less = entries[i].Size < entries[j].Size
			}
		default:
			less = entries[i].Path < entries[j].Path
		}
		if desc {
			return !less
		}
		return less
	})
}
