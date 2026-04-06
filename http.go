package lstree

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
)

// HTTPHandler serves static files and __tree__ listings from an fs.FS.
type HTTPHandler struct {
	FS      fs.FS
	Ignorer Ignorer
}

// NewHTTPHandler creates an http.Handler serving static files and __tree__
// listings from the given fs.FS.
func NewHTTPHandler(fsys fs.FS) *HTTPHandler {
	ignorer, _ := NewIgnorerFS(fsys)
	return &HTTPHandler{
		FS:      fsys,
		Ignorer: ignorer,
	}
}

func (h *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")

	if base, ok := parseTreePath(p); ok {
		h.handleTree(w, r, base)
		return
	}

	// Static file serving
	http.FileServerFS(h.FS).ServeHTTP(w, r)
}

// parseTreePath extracts the base directory from a __tree__ path.
//
//	"__tree__"        → (".", true)
//	"subdir/__tree__" → ("subdir", true)
//	"foo/bar"         → ("", false)
func parseTreePath(p string) (base string, ok bool) {
	const marker = "__tree__"
	if p == marker {
		return ".", true
	}
	if strings.HasSuffix(p, "/"+marker) {
		return strings.TrimSuffix(p, "/"+marker), true
	}
	return "", false
}

type treeResponse struct {
	Base    string  `json:"base"`
	Entries []Entry `json:"entries"`
	Total   int     `json:"total"`
	Offset  int     `json:"offset"`
	Limit   int     `json:"limit"`
}

func (h *HTTPHandler) handleTree(w http.ResponseWriter, r *http.Request, base string) {
	q, err := parseTreeQuery(r)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	q.Base = base

	ignorer := h.Ignorer
	if q.NoIgnore {
		ignorer = nopIgnorer{}
	}

	result, err := List(h.FS, q, ignorer)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := treeResponse{
		Base:    base,
		Entries: result.Entries,
		Total:   result.Total,
		Offset:  result.Offset,
		Limit:   result.Limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func parseTreeQuery(r *http.Request) (Query, error) {
	q := Query{}
	params := r.URL.Query()

	if v := params.Get("depth"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return q, err
		}
		q.MaxDepth = n
	}

	q.Globs = params["glob"]

	if v := params.Get("sort"); v != "" {
		q.Sort = v
	}

	if v := params.Get("order"); v == "desc" {
		q.Descending = true
	}

	if v := params.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return q, err
		}
		q.Limit = n
	}

	if v := params.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return q, err
		}
		q.Offset = n
	}

	if v := params.Get("stat"); v == "true" || v == "1" {
		q.Stat = true
	}

	if v := params.Get("no_ignore"); v == "true" || v == "1" {
		q.NoIgnore = true
	}

	return q, nil
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{
		"error": msg,
		"code":  code,
	})
}
