package lstree

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

func TestHTTPTree(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fsys := fstest.MapFS{
		"alice.epub":              {Data: make([]byte, 245760), ModTime: t0},
		"sci-fi/dune.epub":       {Data: make([]byte, 512000), ModTime: t0},
		"sci-fi/neuromancer.epub": {Data: make([]byte, 310000), ModTime: t0},
		"readme.txt":             {Data: []byte("readme"), ModTime: t0},
	}

	handler := NewHTTPHandler(fsys)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	t.Run("list all", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/__tree__")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		var result treeResponse
		json.NewDecoder(resp.Body).Decode(&result)

		if result.Total != 4 {
			t.Errorf("total: got %d, want 4", result.Total)
		}
	})

	t.Run("glob filter", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/__tree__?glob=**/*.epub")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		var result treeResponse
		json.NewDecoder(resp.Body).Decode(&result)

		if result.Total != 3 {
			t.Errorf("total: got %d, want 3", result.Total)
		}
	})

	t.Run("depth 1", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/__tree__?depth=1")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		var result treeResponse
		json.NewDecoder(resp.Body).Decode(&result)

		// Should have alice.epub, readme.txt, sci-fi/
		if result.Total != 3 {
			t.Errorf("total: got %d, want 3", result.Total)
			for _, e := range result.Entries {
				t.Logf("  %s (isDir=%v)", e.Path, e.IsDir)
			}
		}
	})

	t.Run("subdir scope", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/sci-fi/__tree__")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		var result treeResponse
		json.NewDecoder(resp.Body).Decode(&result)

		if result.Total != 2 {
			t.Errorf("total: got %d, want 2", result.Total)
		}
		if result.Base != "sci-fi" {
			t.Errorf("base: got %q, want %q", result.Base, "sci-fi")
		}
	})

	t.Run("pagination", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/__tree__?glob=**/*.epub&limit=2&offset=1")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		var result treeResponse
		json.NewDecoder(resp.Body).Decode(&result)

		if result.Total != 3 {
			t.Errorf("total: got %d, want 3", result.Total)
		}
		if len(result.Entries) != 2 {
			t.Errorf("entries: got %d, want 2", len(result.Entries))
		}
		if result.Offset != 1 {
			t.Errorf("offset: got %d, want 1", result.Offset)
		}
	})

	t.Run("static file serving", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/readme.txt")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			t.Errorf("status: got %d, want 200", resp.StatusCode)
		}
	})
}
