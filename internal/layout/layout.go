// Package layout is Perch's presentation primitive: list, board, date, calendar, or links.
// A view's config supplies one Spec. Grouping itself lives in package group.
package layout

import (
	"strings"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/group"
)

const (
	KindList     = "list"
	KindBoard    = "board"
	KindDate     = "date"
	KindCalendar = "calendar"
	KindLinks    = "links"
	GranDay      = "day"
	GranWeek     = "week"
	GranMonth    = "month"
)

// Spec is one named way to show a set of objects.
type Spec struct {
	Name        string   // display name (status bar, picker)
	Kind        string   // list, board, date
	GroupBy     string   // enum/ref field (board) or date field (date)
	Granularity string   // day, week, month (date)
	Fields      []string // explicit columns in order; empty means the source default
	Hide        []string // names to drop from fields, or from the source default
	Sort        string
	Filter      string // RQL predicate appended to the type source
	Limit       int    // query page size; 0 means the caller uses File.QueryLimit
	Project     map[string]api.Projection
}

// DefaultName is the synthesized name for a kind.
func DefaultName(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case KindBoard:
		return "Board"
	case KindDate:
		return "Date"
	case KindCalendar:
		return "Calendar"
	case KindLinks:
		return "Links"
	default:
		return "List"
	}
}

// Normalize trims fields and fills date granularity. Kind is not inferred
// from group_by; empty or unknown kind is left as-is so config can reject it.
func (s Spec) Normalize() Spec {
	s.Name = strings.TrimSpace(s.Name)
	s.Kind = strings.ToLower(strings.TrimSpace(s.Kind))
	s.GroupBy = strings.TrimSpace(s.GroupBy)
	s.Granularity = strings.ToLower(strings.TrimSpace(s.Granularity))
	s.Sort = strings.TrimSpace(s.Sort)
	s.Filter = strings.TrimSpace(s.Filter)
	if s.Name == "" {
		s.Name = DefaultName(s.Kind)
	}
	if s.Kind == KindDate && s.Granularity == "" {
		s.Granularity = GranDay
	}
	if s.Kind == KindDate {
		switch s.Granularity {
		case GranDay, GranWeek, GranMonth:
		default:
			s.Granularity = GranDay
		}
	}
	return s
}

func (s Spec) Equal(o Spec) bool {
	s, o = s.Normalize(), o.Normalize()
	if s.Kind != o.Kind || s.GroupBy != o.GroupBy || s.Granularity != o.Granularity {
		return false
	}
	return s.Name == o.Name && s.Filter == o.Filter
}

// DisplayName is the status-bar / picker label.
func (s Spec) DisplayName() string {
	s = s.Normalize()
	if s.Name != "" {
		return s.Name
	}
	return DefaultName(s.Kind)
}

func (s Spec) Label() string {
	s = s.Normalize()
	if s.Name != "" && s.Name != DefaultName(s.Kind) {
		return s.Name
	}
	switch s.Kind {
	case KindBoard:
		if s.GroupBy != "" {
			return "board by " + s.GroupBy
		}
		return "board"
	case KindDate:
		if s.GroupBy != "" {
			return "date/" + s.Granularity + " by " + s.GroupBy
		}
		return "date/" + s.Granularity
	case KindCalendar:
		if s.GroupBy != "" {
			return "calendar by " + s.GroupBy
		}
		return "calendar"
	case KindLinks:
		return "links"
	default:
		return "list"
	}
}

// DefaultList is the type-picker presentation for a type: a plain list. Perch
// does not synthesize board or date views from the schema.
func DefaultList(ts api.TypeSchema) Spec {
	return Spec{Name: "List", Kind: KindList, Sort: ts.NameField}.Normalize()
}

// NextGranularity cycles day → week → month → day. No-op for non-date specs.
func NextGranularity(current Spec) Spec {
	current = current.Normalize()
	if current.Kind != KindDate {
		return current
	}
	switch current.Granularity {
	case GranDay:
		current.Granularity = GranWeek
	case GranWeek:
		current.Granularity = GranMonth
	default:
		current.Granularity = GranDay
	}
	return current
}

// AppendFilter joins an RQL predicate onto a type source or query body.
// Empty filter returns source unchanged.
func AppendFilter(source, filter string) string {
	source = strings.TrimSpace(source)
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return source
	}
	if source == "" {
		return filter
	}
	return source + " " + filter
}

// Result is objects after sort + optional fuzzy filter, plus board/date columns.
type Result struct {
	Objects []api.Object
	Board   []group.Column
	Date    []group.Column
}

// Apply sorts, filters, and groups objects according to spec.
func Apply(objects []api.Object, spec Spec, ts api.TypeSchema, filter string, fuzzy bool) Result {
	spec = spec.Normalize()
	sorted := group.SortObjects(objects, spec.Sort)
	var rows []api.Object
	if fuzzy {
		rows = FuzzyFilter(sorted, filter)
	} else {
		rows = group.Filter(sorted, filter)
	}
	out := Result{Objects: rows}
	switch spec.Kind {
	case KindBoard:
		if spec.GroupBy != "" {
			out.Board = group.Board(rows, spec.GroupBy, ts)
		}
	case KindDate:
		if spec.GroupBy != "" {
			out.Date = group.Date(rows, spec.GroupBy, spec.Granularity)
		}
	case KindCalendar:
		if spec.GroupBy != "" {
			out.Date = group.Date(rows, spec.GroupBy, GranDay)
		}
	}
	return out
}

// FuzzyFilter keeps objects whose id, title, type, or field values fuzzy-match q.
// Results stay in input order (already sorted by the caller).
func FuzzyFilter(objects []api.Object, q string) []api.Object {
	q = strings.TrimSpace(q)
	if q == "" {
		return objects
	}
	var out []api.Object
	for _, o := range objects {
		if objectFuzzy(o, q) {
			out = append(out, o)
		}
	}
	return out
}

func objectFuzzy(o api.Object, q string) bool {
	if ScoreParts(q, o.ID, o.Title, o.Type) >= 0 {
		return true
	}
	for _, v := range o.Fields {
		if ScoreParts(q, api.ScalarString(v)) >= 0 {
			return true
		}
	}
	for _, v := range o.Projected {
		if ScoreParts(q, api.ScalarString(v)) >= 0 {
			return true
		}
	}
	return false
}

// ScoreParts is BestScore against object identity strings. Kept here so tests
// can cover grouping + matching without importing ui.
func ScoreParts(q string, parts ...string) int {
	return best(q, parts...)
}

func best(q string, parts ...string) int {
	// local alias to avoid a circular import story; fuzzy is the implementation.
	return fuzzyBest(q, parts...)
}
