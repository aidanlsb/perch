package api

import "strings"

// Reserved list/board/date column names. These are row-model keys, not vault
// fields. Vault field names are used as columns when they appear on the row.
const (
	ColTitle   = "title"
	ColContent = "content"
	ColID      = "id"
	ColType    = "type"
	ColTrait   = "trait"
	ColValue   = "value"
	ColPath    = "path"
	ColLine    = "line"
	ColSource  = "source"
)

// ReservedColumns is the stable set documented in README. title and content
// are the same primary label; trait is the trait name (payload trait_type);
// source is file_path:line.
var ReservedColumns = []string{
	ColTitle, ColContent, ColID, ColType, ColTrait, ColValue, ColPath, ColLine, ColSource,
}

// CanonicalColumn maps aliases onto the reserved name used for hide matching.
// Unknown names (vault fields) are returned trimmed, unchanged.
func CanonicalColumn(name string) string {
	switch strings.TrimSpace(name) {
	case ColTitle, ColContent:
		return ColTitle
	case ColTrait, "trait_type":
		return ColTrait
	case ColPath, "file_path":
		return ColPath
	case ColSource:
		return ColSource
	case ColID, ColType, ColValue, ColLine:
		return strings.TrimSpace(name)
	default:
		return strings.TrimSpace(name)
	}
}

// IsReservedColumn reports whether name is a built-in column (or an alias).
func IsReservedColumn(name string) bool {
	switch CanonicalColumn(name) {
	case ColTitle, ColID, ColType, ColTrait, ColValue, ColPath, ColLine, ColSource:
		return true
	default:
		return false
	}
}

// HideSet is CanonicalColumn of each hide entry.
func HideSet(names []string) map[string]struct{} {
	out := make(map[string]struct{}, len(names))
	for _, n := range names {
		n = CanonicalColumn(n)
		if n == "" {
			continue
		}
		out[n] = struct{}{}
	}
	return out
}

// ColumnHidden reports whether a column key is excluded by hide.
func ColumnHidden(name string, hide map[string]struct{}) bool {
	if len(hide) == 0 {
		return false
	}
	_, ok := hide[CanonicalColumn(name)]
	return ok
}

// ApplyHide drops columns whose canonical name is in hide, preserving order.
// If every column would be removed, the first input column is kept so a table
// still has a primary cell.
func ApplyHide(cols, hide []string) []string {
	if len(hide) == 0 || len(cols) == 0 {
		return cols
	}
	set := HideSet(hide)
	out := make([]string, 0, len(cols))
	for _, c := range cols {
		if ColumnHidden(c, set) {
			continue
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return []string{cols[0]}
	}
	return out
}
