package api

import (
	"regexp"
	"sort"
)

// RowBinding is the name Perch gives each row of a `type` source when the view
// declares projections. Saved queries declare their own binding.
const RowBinding = "$row"

// Projection is one Raven `query` projection: an RQL query that uses the
// primary query's binding, and the field of its root to return.
type Projection struct {
	Query  string `toml:"query" json:"query"`
	Select string `toml:"select" json:"select"`
}

var projectionName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// ValidProjectionName matches the names Raven accepts.
func ValidProjectionName(name string) bool {
	return projectionName.MatchString(name)
}

// Value is the row's value for a column, sort, or group_by name. A projection
// wins over a vault field with the same name.
func (o Object) Value(name string) any {
	if v, ok := o.Projected[name]; ok {
		return v
	}
	return o.Fields[name]
}

// ProjectedNames is the sorted projection names on the first row that has any.
// Raven sends every requested name on every row.
func ProjectedNames(objects []Object) []string {
	for _, o := range objects {
		if len(o.Projected) == 0 {
			continue
		}
		names := make([]string, 0, len(o.Projected))
		for name := range o.Projected {
			names = append(names, name)
		}
		sort.Strings(names)
		return names
	}
	return nil
}
