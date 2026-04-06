# lstree — Spec

A Go package for listing directory trees with glob filtering, sorting, and pagination.

Three layers:

- **`lstree` library** — reusable tree walker over `fs.FS` with callback and iterator interfaces
- **`lstree` CLI** — command-line directory listing (like `find` meets `ls` with glob)
- **`lstree-serve` CLI** — HTTP server: static files + `__tree__` metadata endpoint

## Library (`package lstree`)

### Core Types

```go
type Entry struct {
    Path    string    `json:"path"`
    IsDir   bool      `json:"isDir"`
    Size    int64     `json:"size,omitempty"`     // 0 unless stat requested
    ModTime time.Time `json:"modified,omitempty"` // zero time unless stat requested
}

type Query struct {
    Base       string   // subdirectory to walk from (default: ".")
    MaxDepth   int      // 0 = unlimited, 1 = flat listing
    Globs      []string // include patterns; "!" prefix = exclude
    Stat       bool     // populate Size/ModTime (default: false)
    Sort       string   // "path" (default), "modified", "size", "name"
    Descending bool
    NoIgnore   bool     // disable all ignore processing
    Limit      int      // 0 = unlimited
    Offset     int
}

type Result struct {
    Entries []Entry
    Total   int // count after filtering, before pagination
    Offset  int
    Limit   int // 0 = unlimited
}
```

### Walker — Callback Interface

Low-level walk with per-entry callback. Applies depth + glob filtering during walk, but no sorting or pagination (caller controls iteration).

```go
// Walk calls fn for each matching entry. Applies depth and glob filters
// during traversal. Returns on first non-nil error from fn.
// fn returning fs.SkipDir skips the directory subtree.
func Walk(fsys fs.FS, q Query, fn func(Entry) error) error
```

### Iterator Interface

```go
// Iter returns an iterator over matching entries with the same
// walk-time filtering as Walk (depth, glob). No sorting or pagination.
func Iter(fsys fs.FS, q Query) iter.Seq2[Entry, error]
```

### Query — Full Pipeline

Applies the full pipeline: walk → glob → sort → paginate.

```go
// List executes a full query: walk + filter + sort + paginate.
func List(fsys fs.FS, q Query) (Result, error)
```

### Pipeline

```
fs.WalkDir(fsys, base)
  → depth check (skip subtrees beyond max depth)
  → ignore check (gitignore / builtin, unless NoIgnore)
  → glob filter (during walk — skip non-matching files/dirs)
  → collect Entry (path + isDir from DirEntry — no stat)
  → stat (only if Stat=true or sort requires it)
  → sort (by path/modified/size/name, asc/desc)
  → count total
  → slice [offset : offset+limit]
  → Result
```

Sorting by `modified` or `size` implicitly enables stat. Sorting by `path` or `name` does not.

### Glob Matching

In-repo implementation extending `path.Match`:

- `*` — matches any non-separator sequence
- `**` — matches zero or more path segments (including separator)
- `?` — matches any single non-separator character
- `!` prefix — negation (handled at query level, not in GlobMatch)

Multiple glob params: file must match ALL positive globs and NONE of negated globs.

```go
func GlobMatch(pattern, path string) (bool, error)
```

## `lstree` CLI

Command-line tree listing. Outputs one path per line (default) or JSON.

```
lstree [flags] [root]

  root           Directory to list (default: .)

Flags:
  --depth N      Max recursion depth (1 = flat)
  --glob PAT     Glob filter (repeatable, ! prefix to exclude)
  --sort FIELD   Sort by: path, modified, size, name (default: path)
  --desc         Sort descending
  --limit N      Max entries
  --offset N     Skip first N entries
  --json         Output as JSON (Result format)
  --long         Long format: size, modified, path (like ls -l)
```

### Examples

```bash
# All EPUBs recursively
lstree --glob '*.epub' ~/Dropbox/epubs

# Newest modified first, long format
lstree --glob '*.epub' --sort modified --desc --long ~/Dropbox/epubs

# Flat listing (like ls)
lstree --depth 1 ~/Dropbox/epubs

# JSON output for piping
lstree --glob '*.epub' --json ~/Dropbox/epubs
```

### Output Formats

**Default** (one path per line):
```
alice.epub
sci-fi/dune.epub
sci-fi/neuromancer.epub
```

**Long** (`--long`):
```
 245760  2026-03-15T10:30:00Z  alice.epub
 512000  2026-02-01T08:00:00Z  sci-fi/dune.epub
```

**JSON** (`--json`):
```json
{
  "entries": [
    { "path": "alice.epub", "size": 245760, "modified": "2026-03-15T10:30:00Z", "isDir": false }
  ],
  "total": 2,
  "offset": 0,
  "limit": null
}
```

## `lstree-serve` CLI

HTTP server: static file serving + `__tree__` metadata endpoint.

```
lstree-serve [flags] <root>

  root           Directory to serve (required)

Flags:
  --bind ADDR    Address to bind (default: 0.0.0.0:8080)
```

### Static File Serving

Normal paths map to files:

```
GET /alice.epub          → <root>/alice.epub
GET /sci-fi/dune.epub    → <root>/sci-fi/dune.epub
```

Content-Type from extension, 404 for missing files. No directory index.

### `__tree__` Endpoint

Path prefix before `__tree__` scopes to a subdirectory.

```
GET /__tree__
GET /subdir/__tree__
```

#### Query Params

| Param | Type | Default | Description |
|---|---|---|---|
| `depth` | int | unlimited | Max recursion depth. `1` = flat listing |
| `glob` | string | — | Glob pattern. Repeatable. `!` prefix to exclude |
| `sort` | enum | `path` | Sort: `path`, `modified`, `size`, `name` |
| `order` | enum | `asc` | Direction: `asc`, `desc` |
| `limit` | int | unlimited | Max entries returned |
| `offset` | int | `0` | Skip first N entries |
| `stat` | bool | `false` | Include size/modified in response (implicit if sort=modified/size) |

#### Examples

```
GET /__tree__?depth=1
GET /__tree__?glob=*.epub&sort=modified&order=desc
GET /__tree__?glob=*.epub&glob=!drafts/**&limit=50&offset=0
GET /sci-fi/__tree__?glob=*.epub
```

#### Response

```json
{
  "base": "",
  "entries": [
    { "path": "alice.epub", "size": 245760, "modified": "2026-03-15T10:30:00Z", "isDir": false },
    { "path": "sci-fi/dune.epub", "size": 512000, "modified": "2026-02-01T08:00:00Z", "isDir": false }
  ],
  "total": 142,
  "offset": 0,
  "limit": null
}
```

#### Errors

```json
{ "error": "invalid glob pattern: [", "code": 400 }
{ "error": "base path not found: nope/", "code": 404 }
```

### Mountable Handler

The HTTP handler is exported from the library for embedding in other servers:

```go
// NewHTTPHandler creates an http.Handler serving static files and __tree__
// listings from the given fs.FS.
func NewHTTPHandler(fsys fs.FS) http.Handler

// Usage:
mux.Handle("/files/", http.StripPrefix("/files", lstree.NewHTTPHandler(os.DirFS("."))))
```

## Ignore Rules

Uses `github.com/go-git/go-git/v5/plumbing/format/gitignore` for full gitignore compliance (nested `.gitignore` files, negation, `**` patterns).

### Strategy

- **Always ignored**: `.git/`, `.hg/`, `.svn/`
- **If `.gitignore` found at root**: parse it + nested `.gitignore` files via `gitignore.ReadPatterns`
- **If no `.gitignore`**: apply builtin default ignore list:
  - `node_modules/`, `__pycache__/`, `.venv/`, `*.egg-info/`
  - `.mypy_cache/`, `.pytest_cache/`, `.ruff_cache/`
  - `target/` (Cargo)
  - `.DS_Store`, `Thumbs.db`
- **`--no-ignore`** (CLI) or `Query.NoIgnore` (library): disables all ignore processing — walk everything

### Implementation

```go
// Ignorer decides whether a path should be skipped.
type Ignorer interface {
    IsIgnored(path string, isDir bool) bool
}

// NewIgnorer returns an Ignorer for the given root path.
// If .gitignore exists, uses go-git's gitignore.ReadPatterns.
// Otherwise, uses the builtin default ignore list.
// Always ignores .git/, .hg/, .svn/.
func NewIgnorer(rootPath string) (Ignorer, error)
```

The walker calls `Ignorer.IsIgnored()` for each entry. Ignored directories get `fs.SkipDir`.

## Testing

Test vectors are defined in a language-agnostic `testdata/lstree_testdata.json`. Each test case specifies a virtual filesystem, a query, and the expected result. This allows the same test vectors to be reused if lstree is ported to another language.

### Test Data Format

```json
{
  "fs": {
    "alice.epub":              { "size": 245760, "modified": "2026-03-15T10:30:00Z" },
    "sci-fi/dune.epub":        { "size": 512000, "modified": "2026-02-01T08:00:00Z" },
    "sci-fi/neuromancer.epub": { "size": 310000, "modified": "2026-01-10T12:00:00Z" },
    "drafts/wip.epub":         { "size": 1024,   "modified": "2026-04-01T09:00:00Z" },
    "readme.txt":              { "size": 500,     "modified": "2026-03-20T15:00:00Z" },
    "node_modules/pkg/index.js": { "size": 100,   "modified": "2026-01-01T00:00:00Z" },
    ".git/config":             { "size": 200,     "modified": "2026-01-01T00:00:00Z" },
    ".gitignore":              { "content": "drafts/\n" }
  },
  "tests": [...]
}
```

- Keys are `/`-separated relative paths. Intermediate directories are inferred.
- `size` and `modified` define stat metadata.
- `content` optionally specifies file contents (for `.gitignore` files). If omitted, content is empty.
- Directories don't need explicit entries — they're implied by file paths.

### Test Case Format

```json
{
  "name": "glob filter epub files",
  "query": {
    "globs": ["*.epub"]
  },
  "expect": {
    "entries": [
      { "path": "alice.epub", "isDir": false },
      { "path": "sci-fi/dune.epub", "isDir": false },
      { "path": "sci-fi/neuromancer.epub", "isDir": false }
    ],
    "total": 3
  }
}
```

Query fields mirror `Query` struct (omitted fields use defaults). Expected entries are checked in order (verifies sort). Only fields present in expected entries are compared — omitting `size`/`modified` means "don't check".

### Test Scenarios

#### Basics

```json
[
  {
    "name": "list all files (default)",
    "query": {},
    "expect": {
      "entries": [
        { "path": "alice.epub" },
        { "path": "readme.txt" },
        { "path": "sci-fi/dune.epub" },
        { "path": "sci-fi/neuromancer.epub" }
      ],
      "total": 4
    },
    "note": "drafts/ ignored by .gitignore, node_modules/ and .git/ always ignored"
  },
  {
    "name": "list all with no-ignore",
    "query": { "noIgnore": true },
    "expect": {
      "total": 7,
      "note": "includes drafts/wip.epub, node_modules/pkg/index.js, .git/config, .gitignore"
    }
  }
]
```

#### Depth

```json
[
  {
    "name": "depth 1 — flat listing",
    "query": { "maxDepth": 1 },
    "expect": {
      "entries": [
        { "path": "alice.epub", "isDir": false },
        { "path": "readme.txt", "isDir": false },
        { "path": "sci-fi", "isDir": true }
      ],
      "total": 3
    },
    "note": "depth 1 includes immediate files and directory entries (not their contents)"
  }
]
```

#### Glob

```json
[
  {
    "name": "glob *.epub",
    "query": { "globs": ["*.epub"] },
    "expect": {
      "entries": [
        { "path": "alice.epub" },
        { "path": "sci-fi/dune.epub" },
        { "path": "sci-fi/neuromancer.epub" }
      ]
    }
  },
  {
    "name": "glob with negation",
    "query": { "globs": ["*.epub", "!**/neuromancer*"] },
    "expect": {
      "entries": [
        { "path": "alice.epub" },
        { "path": "sci-fi/dune.epub" }
      ]
    }
  },
  {
    "name": "glob ** recursive",
    "query": { "globs": ["sci-fi/**"] },
    "expect": {
      "entries": [
        { "path": "sci-fi/dune.epub" },
        { "path": "sci-fi/neuromancer.epub" }
      ]
    }
  }
]
```

#### Sorting

```json
[
  {
    "name": "sort by modified desc",
    "query": { "globs": ["*.epub"], "sort": "modified", "descending": true, "stat": true },
    "expect": {
      "entries": [
        { "path": "alice.epub", "modified": "2026-03-15T10:30:00Z" },
        { "path": "sci-fi/dune.epub", "modified": "2026-02-01T08:00:00Z" },
        { "path": "sci-fi/neuromancer.epub", "modified": "2026-01-10T12:00:00Z" }
      ]
    }
  },
  {
    "name": "sort by size asc",
    "query": { "globs": ["*.epub"], "sort": "size", "stat": true },
    "expect": {
      "entries": [
        { "path": "sci-fi/neuromancer.epub", "size": 310000 },
        { "path": "alice.epub", "size": 245760 },
        { "path": "sci-fi/dune.epub", "size": 512000 }
      ]
    }
  },
  {
    "name": "sort by name (basename)",
    "query": { "sort": "name" },
    "expect": {
      "entries": [
        { "path": "alice.epub" },
        { "path": "sci-fi/dune.epub" },
        { "path": "sci-fi/neuromancer.epub" },
        { "path": "readme.txt" }
      ]
    }
  }
]
```

#### Pagination

```json
[
  {
    "name": "limit and offset",
    "query": { "globs": ["*.epub"], "limit": 2, "offset": 1 },
    "expect": {
      "entries": [
        { "path": "sci-fi/dune.epub" },
        { "path": "sci-fi/neuromancer.epub" }
      ],
      "total": 3,
      "offset": 1,
      "limit": 2
    }
  }
]
```

#### Base (Subdirectory Scope)

```json
[
  {
    "name": "base scoped to subdir",
    "query": { "base": "sci-fi" },
    "expect": {
      "entries": [
        { "path": "dune.epub" },
        { "path": "neuromancer.epub" }
      ],
      "total": 2
    },
    "note": "paths are relative to base"
  }
]
```

#### Stat

```json
[
  {
    "name": "stat false — no size/modified",
    "query": { "globs": ["alice.epub"] },
    "expect": {
      "entries": [
        { "path": "alice.epub", "size": 0, "modified": "0001-01-01T00:00:00Z" }
      ]
    },
    "note": "zero values when stat not requested"
  },
  {
    "name": "stat true — includes size/modified",
    "query": { "globs": ["alice.epub"], "stat": true },
    "expect": {
      "entries": [
        { "path": "alice.epub", "size": 245760, "modified": "2026-03-15T10:30:00Z" }
      ]
    }
  }
]
```

#### Ignore

```json
[
  {
    "name": "gitignore respected",
    "query": {},
    "expect": {
      "note": "drafts/ not in results (matched by .gitignore)"
    }
  },
  {
    "name": ".git always ignored",
    "query": { "noIgnore": true },
    "expect": {
      "note": ".git/ still ignored even with noIgnore — wait, should noIgnore include .git?"
    }
  }
]
```

### Go Test Runner

In Go, the test runner loads `testdata/lstree_testdata.json`, builds an `fstest.MapFS` from the `fs` definition, runs each query via `List()`, and compares against expected results.

```go
func TestListFromTestdata(t *testing.T) {
    data := loadTestdata(t, "testdata/lstree_testdata.json")
    fsys := buildMapFS(data.FS)

    for _, tc := range data.Tests {
        t.Run(tc.Name, func(t *testing.T) {
            result, err := lstree.List(fsys, tc.Query)
            // compare result against tc.Expect
        })
    }
}
```

### HTTP Test Runner

Same test vectors, but exercised through `httptest.Server` + `NewHTTPHandler`. Query fields map to query params. Response JSON is compared against expected results.

### Glob Test Vectors

Glob matching gets its own separate test vectors in `testdata/glob_testdata.json`:

```json
{
  "tests": [
    { "pattern": "*.epub",     "path": "alice.epub",          "match": true },
    { "pattern": "*.epub",     "path": "sci-fi/dune.epub",    "match": true },
    { "pattern": "*.epub",     "path": "readme.txt",          "match": false },
    { "pattern": "**/*.epub",  "path": "sci-fi/dune.epub",    "match": true },
    { "pattern": "**/*.epub",  "path": "a/b/c/d.epub",        "match": true },
    { "pattern": "sci-fi/*",   "path": "sci-fi/dune.epub",    "match": true },
    { "pattern": "sci-fi/*",   "path": "sci-fi/a/b.epub",     "match": false },
    { "pattern": "sci-fi/**",  "path": "sci-fi/a/b.epub",     "match": true },
    { "pattern": "?oo.txt",    "path": "foo.txt",             "match": true },
    { "pattern": "?oo.txt",    "path": "oo.txt",              "match": false }
  ]
}
```

## Project Structure

```
lstree/
├── lstree.go             # package lstree — Entry, Query, Result types
├── walk.go               # Walk() callback, Iter() iterator
├── list.go               # List() full pipeline
├── glob.go               # GlobMatch with ** support
├── http.go               # NewHTTPHandler, routing, __tree__ JSON handler
├── testdata/
│   ├── lstree_testdata.json  # language-agnostic test vectors for List()
│   └── glob_testdata.json    # language-agnostic test vectors for GlobMatch()
├── cli/
│   ├── lstree/
│   │   └── main.go       # lstree CLI entry point
│   └── lstree-serve/
│       └── main.go       # lstree-serve CLI entry point
├── go.mod
└── SPEC.md
```

## Scope / Non-Goals

- **Read-only** — no mutations
- **No auth** — local dev use
- **No WebSocket / watch** — poll `__tree__`
- **Minimal dependencies** — stdlib + go-git for gitignore
- **`fs.FS` interface** — works with os.DirFS, embed.FS, fstest.MapFS
- **Mountable `http.Handler`** — drop into any mux
