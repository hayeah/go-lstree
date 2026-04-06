package lstree

import (
	"encoding/json"
	"os"
	"testing"
)

type globTestCase struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
	Match   bool   `json:"match"`
}

type globTestData struct {
	Tests []globTestCase `json:"tests"`
}

func TestGlobMatch(t *testing.T) {
	data, err := os.ReadFile("testdata/glob_testdata.json")
	if err != nil {
		t.Fatal(err)
	}

	var td globTestData
	if err := json.Unmarshal(data, &td); err != nil {
		t.Fatal(err)
	}

	for _, tc := range td.Tests {
		t.Run(tc.Pattern+"_"+tc.Path, func(t *testing.T) {
			got, err := GlobMatch(tc.Pattern, tc.Path)
			if err != nil {
				t.Fatalf("GlobMatch(%q, %q) error: %v", tc.Pattern, tc.Path, err)
			}
			if got != tc.Match {
				t.Errorf("GlobMatch(%q, %q) = %v, want %v", tc.Pattern, tc.Path, got, tc.Match)
			}
		})
	}
}
