package lstree

import (
	"errors"
	"strings"
)

// GlobMatch reports whether path matches the glob pattern.
// It extends path.Match with ** (doublestar) support:
//   - * matches any non-separator sequence (does not cross /)
//   - ** matches zero or more path segments (including separator)
//   - ? matches any single non-separator character
//
// Patterns without / or ** match only at the top level.
// Use **/*.epub to match recursively.
func GlobMatch(pattern, name string) (bool, error) {
	return globMatch(pattern, name)
}

func globMatch(pattern, name string) (bool, error) {
	for len(pattern) > 0 {
		switch pattern[0] {
		case '*':
			if len(pattern) > 1 && pattern[1] == '*' {
				// ** — consume the doublestar
				pattern = pattern[2:]
				// Optional trailing slash after **
				if len(pattern) > 0 && pattern[0] == '/' {
					pattern = pattern[1:]
				}
				// If pattern is empty, ** matches everything remaining
				if len(pattern) == 0 {
					return true, nil
				}
				// Try matching the rest of the pattern at every position
				for i := 0; i <= len(name); i++ {
					if ok, err := globMatch(pattern, name[i:]); ok || err != nil {
						return ok, err
					}
					// Advance to next character
					if i < len(name) {
						continue
					}
				}
				return false, nil
			}
			// Single * — match any non-slash sequence
			pattern = pattern[1:]
			if len(pattern) == 0 {
				// * at end matches rest if no slashes
				return !strings.Contains(name, "/"), nil
			}
			// Try matching rest of pattern after consuming non-slash chars
			for i := 0; i <= len(name); i++ {
				if i > 0 && name[i-1] == '/' {
					break
				}
				if ok, err := globMatch(pattern, name[i:]); ok || err != nil {
					return ok, err
				}
			}
			return false, nil

		case '?':
			if len(name) == 0 || name[0] == '/' {
				return false, nil
			}
			pattern = pattern[1:]
			name = name[1:]

		case '[':
			if len(name) == 0 || name[0] == '/' {
				return false, nil
			}
			pattern = pattern[1:]
			negate := false
			if len(pattern) > 0 && (pattern[0] == '!' || pattern[0] == '^') {
				negate = true
				pattern = pattern[1:]
			}
			matched := false
			nrange := 0
			for {
				if len(pattern) == 0 {
					return false, errors.New("syntax error in glob pattern: unclosed [")
				}
				if pattern[0] == ']' && nrange > 0 {
					pattern = pattern[1:]
					break
				}
				lo := pattern[0]
				pattern = pattern[1:]
				hi := lo
				if len(pattern) >= 2 && pattern[0] == '-' {
					hi = pattern[1]
					pattern = pattern[2:]
				}
				if lo <= name[0] && name[0] <= hi {
					matched = true
				}
				nrange++
			}
			if matched == negate {
				return false, nil
			}
			name = name[1:]

		default:
			if len(name) == 0 || pattern[0] != name[0] {
				return false, nil
			}
			pattern = pattern[1:]
			name = name[1:]
		}
	}
	return len(name) == 0, nil
}

// GlobsMatch checks a path against a set of glob patterns.
// A path must match ALL positive (non-!) patterns and NONE of the negated (!) patterns.
// If there are no positive patterns, the path is considered to match (only exclusions apply).
func GlobsMatch(globs []string, path string) (bool, error) {
	hasPositive := false
	matchedPositive := false

	for _, g := range globs {
		neg := false
		pat := g
		if strings.HasPrefix(g, "!") {
			neg = true
			pat = g[1:]
		}

		ok, err := GlobMatch(pat, path)
		if err != nil {
			return false, err
		}

		if neg {
			if ok {
				return false, nil // excluded
			}
		} else {
			hasPositive = true
			if ok {
				matchedPositive = true
			}
		}
	}

	if !hasPositive {
		return true, nil
	}
	return matchedPositive, nil
}
