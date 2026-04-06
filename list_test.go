package lstree

import (
	"encoding/json"
	"os"
	"testing"
	"testing/fstest"
	"time"
)

type testFS struct {
	Files map[string]testFileEntry `json:"fs"`
	Tests []testCase               `json:"tests"`
}

type testFileEntry struct {
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
	Content  string `json:"content"`
}

type testCase struct {
	Name   string     `json:"name"`
	Query  testQuery  `json:"query"`
	Expect testExpect `json:"expect"`
}

type testQuery struct {
	Base       string   `json:"base"`
	MaxDepth   int      `json:"maxDepth"`
	Globs      []string `json:"globs"`
	Stat       bool     `json:"stat"`
	Sort       string   `json:"sort"`
	Descending bool     `json:"descending"`
	NoIgnore   bool     `json:"noIgnore"`
	Limit      int      `json:"limit"`
	Offset     int      `json:"offset"`
}

type testExpect struct {
	Entries []testEntry `json:"entries"`
	Total   int         `json:"total"`
	Offset  int         `json:"offset"`
	Limit   int         `json:"limit"`
}

type testEntry struct {
	Path     string  `json:"path"`
	IsDir    *bool   `json:"isDir,omitempty"`
	Size     *int64  `json:"size,omitempty"`
	Modified *string `json:"modified,omitempty"`
}

func loadTestdata(t *testing.T) testFS {
	t.Helper()
	data, err := os.ReadFile("testdata/lstree_testdata.json")
	if err != nil {
		t.Fatal(err)
	}
	var td testFS
	if err := json.Unmarshal(data, &td); err != nil {
		t.Fatal(err)
	}
	return td
}

func buildMapFS(files map[string]testFileEntry) fstest.MapFS {
	m := fstest.MapFS{}
	for path, f := range files {
		var modTime time.Time
		if f.Modified != "" {
			modTime, _ = time.Parse(time.RFC3339, f.Modified)
		}
		data := []byte(f.Content)
		if f.Content == "" && f.Size > 0 {
			data = make([]byte, f.Size)
		}
		m[path] = &fstest.MapFile{
			Data:    data,
			ModTime: modTime,
		}
	}
	return m
}

func TestListFromTestdata(t *testing.T) {
	td := loadTestdata(t)
	fsys := buildMapFS(td.Files)

	for _, tc := range td.Tests {
		t.Run(tc.Name, func(t *testing.T) {
			q := Query{
				Base:       tc.Query.Base,
				MaxDepth:   tc.Query.MaxDepth,
				Globs:      tc.Query.Globs,
				Stat:       tc.Query.Stat,
				Sort:       tc.Query.Sort,
				Descending: tc.Query.Descending,
				NoIgnore:   tc.Query.NoIgnore,
				Limit:      tc.Query.Limit,
				Offset:     tc.Query.Offset,
			}

			var ignorer Ignorer
			if !q.NoIgnore {
				var err error
				ignorer, err = NewIgnorerFS(fsys)
				if err != nil {
					t.Fatal(err)
				}
			}

			result, err := List(fsys, q, ignorer)
			if err != nil {
				t.Fatalf("List() error: %v", err)
			}

			// Check total
			if tc.Expect.Total > 0 && result.Total != tc.Expect.Total {
				t.Errorf("total: got %d, want %d", result.Total, tc.Expect.Total)
			}

			// Check offset
			if tc.Expect.Offset > 0 && result.Offset != tc.Expect.Offset {
				t.Errorf("offset: got %d, want %d", result.Offset, tc.Expect.Offset)
			}

			// Check limit
			if tc.Expect.Limit > 0 && result.Limit != tc.Expect.Limit {
				t.Errorf("limit: got %d, want %d", result.Limit, tc.Expect.Limit)
			}

			// Check entries
			if tc.Expect.Entries != nil {
				if len(result.Entries) != len(tc.Expect.Entries) {
					t.Errorf("entries count: got %d, want %d", len(result.Entries), len(tc.Expect.Entries))
					for i, e := range result.Entries {
						t.Logf("  got[%d]: %s (isDir=%v)", i, e.Path, e.IsDir)
					}
					for i, e := range tc.Expect.Entries {
						t.Logf("  want[%d]: %s", i, e.Path)
					}
					return
				}

				for i, want := range tc.Expect.Entries {
					got := result.Entries[i]

					if got.Path != want.Path {
						t.Errorf("entry[%d].path: got %q, want %q", i, got.Path, want.Path)
					}

					if want.IsDir != nil && got.IsDir != *want.IsDir {
						t.Errorf("entry[%d].isDir: got %v, want %v", i, got.IsDir, *want.IsDir)
					}

					if want.Size != nil && got.Size != *want.Size {
						t.Errorf("entry[%d].size: got %d, want %d", i, got.Size, *want.Size)
					}

					if want.Modified != nil {
						wantTime, _ := time.Parse(time.RFC3339, *want.Modified)
						if !got.ModTime.Equal(wantTime) {
							t.Errorf("entry[%d].modified: got %v, want %v", i, got.ModTime, wantTime)
						}
					}
				}
			}
		})
	}
}
