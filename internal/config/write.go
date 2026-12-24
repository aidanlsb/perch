package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/aidanlsb/perch/internal/api"
)

const stubHeader = `# Perch config. Raven does not read this file.
# Type, query, and field names are yours; Perch does not treat any of them as special.
# See examples/config.toml.
`

// Ensure writes a comment-only file if path does not exist.
func Ensure(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("no config path")
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return atomicWrite(path, []byte(stubHeader))
}

// UpsertView writes [views.name] into path, replacing a previous table of that
// name. It never writes outside path (Perch's config, not the vault).
func UpsertView(path, name string, v View) error {
	path = strings.TrimSpace(path)
	name = strings.TrimSpace(name)
	if path == "" {
		return fmt.Errorf("no config path")
	}
	if name == "" {
		return fmt.Errorf("view name is required")
	}
	block, err := EncodeView(name, v)
	if err != nil {
		return err
	}
	src, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	return commit(path, replaceOrAppend(src, "views", name, block))
}

// AddView writes a new [views.name] table. It errors if the name already exists.
func AddView(path, name string, v View) error {
	name = strings.TrimSpace(name)
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	if _, ok := f.Views[name]; ok {
		return fmt.Errorf("view %q already exists", name)
	}
	return UpsertView(path, name, v)
}

// RemoveView deletes [views.name]. If layouts reference the view, it errors
// unless force is true. Force drops those panels (and layouts left with none).
func RemoveView(path, name string, force bool) error {
	path = strings.TrimSpace(path)
	name = strings.TrimSpace(name)
	if path == "" {
		return fmt.Errorf("no config path")
	}
	if name == "" {
		return fmt.Errorf("view name is required")
	}
	src, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	f, err := Parse(path, src)
	if err != nil {
		return err
	}
	if _, ok := f.Views[name]; !ok {
		return fmt.Errorf("view %q not found", name)
	}
	refs := f.ReferencingLayouts(name)
	if len(refs) > 0 && !force {
		return &InUseError{View: name, Layouts: refs}
	}
	next := stripTables(src, "views", name)
	if force {
		for _, ln := range refs {
			l := stripViewFromLayout(f.Layouts[ln], name)
			if len(l.Leaves()) == 0 {
				next = stripTables(next, "layouts", ln)
				continue
			}
			block, encErr := EncodeLayout(ln, l)
			if encErr != nil {
				return encErr
			}
			next = replaceOrAppend(next, "layouts", ln, block)
		}
	}
	return commit(path, next)
}

// UpsertLayout writes [layouts.name], replacing a previous table of that name.
func UpsertLayout(path, name string, l Layout) error {
	path = strings.TrimSpace(path)
	name = strings.TrimSpace(name)
	if path == "" {
		return fmt.Errorf("no config path")
	}
	if name == "" {
		return fmt.Errorf("layout name is required")
	}
	block, err := EncodeLayout(name, l)
	if err != nil {
		return err
	}
	src, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	return commit(path, replaceOrAppend(src, "layouts", name, block))
}

// AddLayout writes a new [layouts.name] table. It errors if the name exists.
func AddLayout(path, name string, l Layout) error {
	name = strings.TrimSpace(name)
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	if _, ok := f.Layouts[name]; ok {
		return fmt.Errorf("layout %q already exists", name)
	}
	return UpsertLayout(path, name, l)
}

// RemoveLayout deletes [layouts.name].
func RemoveLayout(path, name string) error {
	path = strings.TrimSpace(path)
	name = strings.TrimSpace(name)
	if path == "" {
		return fmt.Errorf("no config path")
	}
	if name == "" {
		return fmt.Errorf("layout name is required")
	}
	src, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	f, err := Parse(path, src)
	if err != nil {
		return err
	}
	if _, ok := f.Layouts[name]; !ok {
		return fmt.Errorf("layout %q not found", name)
	}
	return commit(path, stripTables(src, "layouts", name))
}

// AddViewAction appends one [[views.name.actions]] entry. Duplicate keys error.
func AddViewAction(path, view string, a Action) error {
	view = strings.TrimSpace(view)
	if view == "" {
		return fmt.Errorf("view name is required")
	}
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	v, ok := f.Views[view]
	if !ok {
		return fmt.Errorf("view %q not found", view)
	}
	a.Key = strings.TrimSpace(a.Key)
	for _, existing := range v.Actions {
		if existing.Key == a.Key {
			return fmt.Errorf("action key %q already exists", a.Key)
		}
	}
	v.Actions = append(v.Actions, a)
	return UpsertView(path, view, v)
}

// RemoveViewAction deletes the action with key from [views.name].
func RemoveViewAction(path, view, key string) error {
	view = strings.TrimSpace(view)
	key = strings.TrimSpace(key)
	if view == "" {
		return fmt.Errorf("view name is required")
	}
	if key == "" {
		return fmt.Errorf("action key is required")
	}
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	v, ok := f.Views[view]
	if !ok {
		return fmt.Errorf("view %q not found", view)
	}
	next := make([]Action, 0, len(v.Actions))
	found := false
	for _, a := range v.Actions {
		if a.Key == key {
			found = true
			continue
		}
		next = append(next, a)
	}
	if !found {
		return fmt.Errorf("action %q not found", key)
	}
	v.Actions = next
	return UpsertView(path, view, v)
}

// SetCreateKey writes one [create.keys] pin (key = type).
func SetCreateKey(path, key, typeName string) error {
	key = strings.TrimSpace(key)
	typeName = strings.TrimSpace(typeName)
	if key == "" {
		return fmt.Errorf("create key is required")
	}
	if typeName == "" {
		return fmt.Errorf("type is required")
	}
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	keys := map[string]string{}
	for k, v := range f.Create.Keys {
		keys[k] = v
	}
	keys[key] = typeName
	c, issues := normalizeCreate(Create{Keys: keys})
	for _, is := range issues {
		if is.Level != IssueWarning {
			return fmt.Errorf("%s", is.Message)
		}
	}
	return writeCreateKeys(path, c.Keys)
}

// RemoveCreateKey deletes one [create.keys] pin.
func RemoveCreateKey(path, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("create key is required")
	}
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	if _, ok := f.Create.Keys[key]; !ok {
		return fmt.Errorf("create key %q not found", key)
	}
	keys := map[string]string{}
	for k, v := range f.Create.Keys {
		if k == key {
			continue
		}
		keys[k] = v
	}
	return writeCreateKeys(path, keys)
}

func writeCreateKeys(path string, keys map[string]string) error {
	src, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return commit(path, stripTables(src, "create", "keys"))
	}
	return commit(path, replaceOrAppend(src, "create", "keys", encodeCreateKeys(keys)))
}

// SetAfterCreate writes the top-level after_create key (select, open, edit).
func SetAfterCreate(path, mode string) error {
	n, err := NormalizeAfterCreate(mode)
	if err != nil {
		return err
	}
	src, err := readOrEmpty(path)
	if err != nil {
		return err
	}
	return commit(path, setTopLevelString(src, "after_create", n))
}

// SetViewAfterCreate writes views.name.after_create (select, open, edit).
func SetViewAfterCreate(path, view, mode string) error {
	view = strings.TrimSpace(view)
	if view == "" {
		return fmt.Errorf("view name is required")
	}
	n, err := NormalizeAfterCreate(mode)
	if err != nil {
		return err
	}
	f, err := loadForWrite(path)
	if err != nil {
		return err
	}
	v, ok := f.Views[view]
	if !ok {
		return fmt.Errorf("view %q not found", view)
	}
	v.AfterCreate = n
	return UpsertView(path, view, v)
}

func encodeCreateKeys(keys map[string]string) string {
	names := make([]string, 0, len(keys))
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("[create.keys]\n")
	for _, k := range names {
		fmt.Fprintf(&b, "%s = %s\n", tomlKey(k), tomlString(keys[k]))
	}
	return b.String()
}

func setTopLevelString(src, key, value string) string {
	line := key + " = " + tomlString(value)
	if strings.TrimSpace(src) == "" {
		return line + "\n"
	}
	lines := strings.Split(src, "\n")
	inTable := false
	found := false
	out := make([]string, 0, len(lines)+1)
	for _, l := range lines {
		trim := strings.TrimSpace(l)
		if strings.HasPrefix(trim, "[") {
			inTable = true
		}
		if !inTable && isTopLevelAssign(trim, key) {
			if !found {
				out = append(out, line)
				found = true
			}
			continue
		}
		out = append(out, l)
	}
	joined := strings.Join(out, "\n")
	if found {
		return joined
	}
	return insertBeforeFirstTable(joined, line)
}

func isTopLevelAssign(trim, key string) bool {
	if trim == "" || strings.HasPrefix(trim, "#") {
		return false
	}
	rest, ok := strings.CutPrefix(trim, key)
	if !ok {
		return false
	}
	rest = strings.TrimLeft(rest, " \t")
	return strings.HasPrefix(rest, "=")
}

func insertBeforeFirstTable(src, line string) string {
	lines := strings.Split(src, "\n")
	idx := -1
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "[") {
			idx = i
			break
		}
	}
	if idx < 0 {
		body := strings.TrimRight(src, "\n")
		if body == "" {
			return line + "\n"
		}
		return body + "\n" + line + "\n"
	}
	var out []string
	out = append(out, lines[:idx]...)
	if idx > 0 && strings.TrimSpace(lines[idx-1]) != "" {
		out = append(out, "")
	}
	out = append(out, line, "")
	out = append(out, lines[idx:]...)
	return strings.Join(out, "\n")
}

func loadForWrite(path string) (*File, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("no config path")
	}
	src, err := readOrEmpty(path)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(src) == "" {
		return &File{Path: path, Views: map[string]View{}, Layouts: map[string]Layout{}}, nil
	}
	return Parse(path, src)
}

func readOrEmpty(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		return string(data), nil
	}
	if os.IsNotExist(err) {
		return "", nil
	}
	return "", err
}

// commit validates next with the existing loader and writes it atomically.
func commit(path, next string) error {
	if next != "" && !strings.HasSuffix(next, "\n") {
		next += "\n"
	}
	if _, err := Parse(path, next); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return atomicWrite(path, []byte(next))
}

func atomicWrite(path string, data []byte) error {
	perm := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		perm = st.Mode().Perm()
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	_ = tmp.Chmod(perm)
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	ok = true
	return nil
}

// EncodeView renders a [views.name] table with flat renderer keys.
func EncodeView(name string, v View) (string, error) {
	nv, err := v.normalize()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "[views.%s]\n", tomlKey(name))
	if nv.Type != "" {
		fmt.Fprintf(&b, "type = %s\n", tomlString(nv.Type))
	}
	if nv.Query != "" {
		fmt.Fprintf(&b, "query = %s\n", tomlString(nv.Query))
	}
	if len(nv.Inputs) > 0 {
		keys := make([]string, 0, len(nv.Inputs))
		for k := range nv.Inputs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("inputs = { ")
		for i, k := range keys {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s = %s", tomlKey(k), tomlString(nv.Inputs[k]))
		}
		b.WriteString(" }\n")
	}
	if nv.AfterCreate != "" {
		fmt.Fprintf(&b, "after_create = %s\n", tomlString(nv.AfterCreate))
	}
	for _, line := range presentKV(nv.Present) {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteString(encodeActions(name, nv.Actions))
	return b.String(), nil
}

// EncodeLayout renders a [layouts.name] table.
func EncodeLayout(name string, l Layout) (string, error) {
	nl, err := l.normalize()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "[layouts.%s]\n", tomlKey(name))
	fmt.Fprintf(&b, "split = %s\n", tomlString(nl.Split))
	b.WriteString("panels = [\n")
	b.WriteString(encodePanels(nl.Panels, "  "))
	b.WriteString("]\n")
	return b.String(), nil
}

func encodePanels(ps []Panel, indent string) string {
	var b strings.Builder
	for i, p := range ps {
		b.WriteString(indent)
		b.WriteString(encodePanel(p, indent))
		if i+1 < len(ps) {
			b.WriteString(",")
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func encodePanel(p Panel, indent string) string {
	if p.IsLeaf() {
		return encodeLeafPanel(p)
	}
	var b strings.Builder
	b.WriteString("{ split = " + tomlString(p.Split))
	if p.Weight > 1 {
		fmt.Fprintf(&b, ", weight = %d", p.Weight)
	}
	b.WriteString(", panels = [\n")
	inner := indent + "    "
	b.WriteString(encodePanels(p.Panels, inner))
	b.WriteString(indent)
	b.WriteString("  ] }")
	return b.String()
}

func encodeLeafPanel(p Panel) string {
	var parts []string
	if p.View != "" {
		parts = append(parts, "view = "+tomlString(p.View))
	}
	if p.Type != "" {
		parts = append(parts, "type = "+tomlString(p.Type))
	}
	if p.Query != "" {
		parts = append(parts, "query = "+tomlString(p.Query))
	}
	if p.ID != "" {
		parts = append(parts, "id = "+tomlString(p.ID))
	} else if p.Name != "" {
		parts = append(parts, "name = "+tomlString(p.Name))
	}
	if p.Bind != "" {
		parts = append(parts, "bind = "+tomlString(p.Bind))
	}
	if len(p.Inputs) > 0 {
		parts = append(parts, "inputs = "+encodeInlineMap(p.Inputs))
	}
	if p.View == "" {
		parts = append(parts, presentKV(p.Present)...)
	} else {
		parts = append(parts, overlayKV(p.Present)...)
	}
	if p.Weight > 1 {
		parts = append(parts, fmt.Sprintf("weight = %d", p.Weight))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func encodeInlineMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("{ ")
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s = %s", tomlKey(k), tomlString(m[k]))
	}
	b.WriteString(" }")
	return b.String()
}

func encodeProject(m map[string]api.Projection) string {
	parts := make([]string, 0, len(m))
	for _, name := range sortedKeys(m) {
		parts = append(parts, fmt.Sprintf("%s = { query = %s, select = %s }", tomlKey(name), tomlString(m[name].Query), tomlString(m[name].Select)))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func encodeTOMLStringArray(key string, names []string) string {
	var b strings.Builder
	b.WriteString(key + " = [")
	for i, f := range names {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(tomlString(f))
	}
	b.WriteString("]")
	return b.String()
}

func presentKV(p Present) []string {
	kind := p.Kind
	if kind == "" {
		kind = KindList
	}
	parts := []string{"kind = " + tomlString(kind)}
	if p.GroupBy != "" {
		parts = append(parts, "group_by = "+tomlString(p.GroupBy))
	}
	if len(p.Fields) > 0 {
		parts = append(parts, encodeTOMLStringArray("fields", p.Fields))
	}
	if len(p.Hide) > 0 {
		parts = append(parts, encodeTOMLStringArray("hide", p.Hide))
	}
	if p.Sort != "" {
		parts = append(parts, "sort = "+tomlString(p.Sort))
	}
	if p.Filter != "" {
		parts = append(parts, "filter = "+tomlString(p.Filter))
	}
	if p.Granularity != "" && kind == KindDate {
		parts = append(parts, "granularity = "+tomlString(p.Granularity))
	}
	if p.Limit > 0 {
		parts = append(parts, fmt.Sprintf("limit = %d", p.Limit))
	}
	if len(p.Project) > 0 {
		parts = append(parts, "project = "+encodeProject(p.Project))
	}
	return parts
}

func overlayKV(p Present) []string {
	var parts []string
	if p.Kind != "" {
		parts = append(parts, "kind = "+tomlString(p.Kind))
	}
	if p.GroupBy != "" {
		parts = append(parts, "group_by = "+tomlString(p.GroupBy))
	}
	if len(p.Fields) > 0 {
		parts = append(parts, encodeTOMLStringArray("fields", p.Fields))
	}
	if len(p.Hide) > 0 {
		parts = append(parts, encodeTOMLStringArray("hide", p.Hide))
	}
	if p.Sort != "" {
		parts = append(parts, "sort = "+tomlString(p.Sort))
	}
	if p.Filter != "" {
		parts = append(parts, "filter = "+tomlString(p.Filter))
	}
	if p.Granularity != "" {
		parts = append(parts, "granularity = "+tomlString(p.Granularity))
	}
	if p.Limit > 0 {
		parts = append(parts, fmt.Sprintf("limit = %d", p.Limit))
	}
	if len(p.Project) > 0 {
		parts = append(parts, "project = "+encodeProject(p.Project))
	}
	return parts
}

func stripViewFromLayout(l Layout, view string) Layout {
	removed := map[string]struct{}{}
	collectRemovedPanelIDs(l.Panels, view, removed)
	l.Panels = stripViewFromPanels(l.Panels, view, removed)
	return l
}

func collectRemovedPanelIDs(ps []Panel, view string, removed map[string]struct{}) {
	for _, p := range ps {
		if p.View == view {
			removed[p.LeafID()] = struct{}{}
			continue
		}
		collectRemovedPanelIDs(p.Panels, view, removed)
	}
}

func stripViewFromPanels(ps []Panel, view string, removed map[string]struct{}) []Panel {
	var out []Panel
	for _, p := range ps {
		if p.View == view {
			continue
		}
		if !p.IsLeaf() && len(p.Panels) > 0 {
			p.Panels = stripViewFromPanels(p.Panels, view, removed)
			if len(p.Panels) == 0 {
				continue
			}
		}
		if _, ok := removed[p.Bind]; ok {
			p.Bind = ""
		}
		out = append(out, p)
	}
	return out
}

func tomlKey(name string) string {
	if isBareTOMLKey(name) {
		return name
	}
	return tomlString(name)
}

func isBareTOMLKey(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func tomlString(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func replaceOrAppend(src, kind, name, block string) string {
	body := strings.TrimRight(stripTables(src, kind, name), "\n")
	if body == "" {
		return block
	}
	return body + "\n\n" + block
}

func stripTables(src, kind, name string) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	lines := strings.Split(src, "\n")
	var out []string
	skip := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") {
			if isKindTableHeader(trim, kind, name) {
				skip = true
				continue
			}
			skip = false
		}
		if skip {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func isKindTableHeader(trim, kind, name string) bool {
	s := strings.TrimSpace(trim)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	prefix := kind + "."
	if !strings.HasPrefix(s, prefix) {
		return false
	}
	inner := strings.TrimPrefix(s, prefix)
	if inner == name || strings.HasPrefix(inner, name+".") {
		return true
	}
	q := tomlString(name)
	return inner == q || strings.HasPrefix(inner, q+".")
}
