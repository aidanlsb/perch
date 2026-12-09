package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/config"
)

func TestViewsListJSON(t *testing.T) {
	path := writeCfg(t, `
[views.projects]
type = "item"
kind = "board"
group_by = "state"
fields = ["state"]
`)
	env := runJSON(t, "views", "list", "--config", path)
	if !env.OK || env.Error != nil {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	views := asSlice(t, data["views"])
	if len(views) != 1 {
		t.Fatalf("%v", views)
	}
	v := asMap(t, views[0])
	if v["name"] != "projects" || v["type"] != "item" {
		t.Fatalf("%v", v)
	}
	if v["kind"] != "board" || v["group_by"] != "state" {
		t.Fatalf("%v", v)
	}
}

func TestViewsShowAndMissing(t *testing.T) {
	path := writeCfg(t, `
[views.projects]
type = "item"
kind = "list"
`)
	env := runJSON(t, "views", "show", "projects", "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	if asMap(t, env.Data)["type"] != "item" {
		t.Fatalf("%v", env.Data)
	}
	fail := runJSONErr(t, "views", "show", "ghost", "--config", path)
	if fail.OK || fail.Error == nil || fail.Error.Code != CodeNotFound {
		t.Fatalf("%+v", fail)
	}
}

func TestViewsAddAndRMJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	env := runJSON(t, "views", "add", "projects", "--type", "item",
		"--present", "kind=board,group_by=state,fields=state,when",
		"--inputs", "q=1", "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	if data["name"] != "projects" || data["kind"] != "board" || data["group_by"] != "state" {
		t.Fatalf("%v", data)
	}
	if _, ok := data["layout"]; ok {
		t.Fatalf("json still nests layout: %v", data)
	}
	body, _ := os.ReadFile(path)
	s := string(body)
	if !strings.Contains(s, "[views.projects]") || !strings.Contains(s, `kind = "board"`) {
		t.Fatalf("%s", body)
	}
	if strings.Contains(s, "layout =") {
		t.Fatalf("wrote nested layout:\n%s", body)
	}
	dup := runJSONErr(t, "views", "add", "projects", "--type", "item", "--config", path)
	if dup.Error == nil || dup.Error.Code != CodeDuplicateName {
		t.Fatalf("%+v", dup)
	}
	rm := runJSON(t, "views", "rm", "projects", "--config", path)
	if !rm.OK {
		t.Fatalf("%+v", rm)
	}
	f, err := config.Load(path)
	if err != nil || len(f.Views) != 0 {
		t.Fatalf("%v %+v", err, f)
	}
}

func TestViewsAddHideJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	env := runJSON(t, "views", "add", "todos", "--query", "open-todos",
		"--present", "kind=list,hide=trait,value", "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	hide := asSlice(t, data["hide"])
	if len(hide) != 2 || hide[0] != "trait" || hide[1] != "value" {
		t.Fatalf("%v", data)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), `hide = ["trait", "value"]`) {
		t.Fatalf("%s", body)
	}
}

func TestViewsAddMissingTypeOrQuery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	fail := runJSONErr(t, "views", "add", "x", "--config", path)
	if fail.Error == nil || fail.Error.Code != CodeMissingArgument {
		t.Fatalf("%+v", fail)
	}
}

func TestViewsAddRejectsSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	fail := runJSONErr(t, "views", "add", "x", "--source", "item", "--config", path)
	if fail.Error == nil || fail.Error.Code != CodeInvalidArgs {
		t.Fatalf("%+v", fail)
	}
	if !strings.Contains(fail.Error.Message, "--type") || !strings.Contains(fail.Error.Message, "--query") {
		t.Fatalf("%+v", fail)
	}
}

func TestViewsAddTypeAndQuery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	env := runJSON(t, "views", "add", "x", "--type", "item", "--query", "inbox", "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	if data["type"] != "item" || data["query"] != "inbox" {
		t.Fatalf("%v", data)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), `type = "item"`) || !strings.Contains(string(body), `query = "inbox"`) {
		t.Fatalf("%s", body)
	}
}

func TestViewsAddPresentSortLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	env := runJSON(t, "views", "add", "recent", "--type", "item",
		"--present", "kind=list,sort=when desc,limit=10", "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	if data["sort"] != "when desc" {
		t.Fatalf("%v", data)
	}
	if n, ok := data["limit"].(float64); !ok || n != 10 {
		t.Fatalf("limit %v", data["limit"])
	}
	body, _ := os.ReadFile(path)
	s := string(body)
	if !strings.Contains(s, `sort = "when desc"`) || !strings.Contains(s, "limit = 10") {
		t.Fatalf("%s", body)
	}
}

func TestViewsAddRejectsLayoutFlag(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	fail := runJSONErr(t, "views", "add", "x", "--type", "item",
		"--layout", "kind=list", "--config", path)
	if fail.Error == nil || fail.Error.Code != CodeInvalidArgs {
		t.Fatalf("%+v", fail)
	}
	if !strings.Contains(fail.Error.Message, "--present") {
		t.Fatalf("%+v", fail)
	}
}

func TestViewsAddQuery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	env := runJSON(t, "views", "add", "inbox", "--query", "inbox", "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	if data["query"] != "inbox" || data["type"] != nil {
		t.Fatalf("%v", data)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), `query = "inbox"`) || strings.Contains(string(body), "source") {
		t.Fatalf("%s", body)
	}
}

func TestViewsRMRequiresForce(t *testing.T) {
	path := writeCfg(t, `
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
[layouts.ws]
split = "row"
panels = [ { view = "a" }, { view = "b" } ]
`)
	fail := runJSONErr(t, "views", "rm", "a", "--config", path)
	if fail.Error == nil || fail.Error.Code != CodeConfirmationRequired {
		t.Fatalf("%+v", fail)
	}
	ok := runJSON(t, "views", "rm", "a", "--force", "--config", path)
	if !ok.OK {
		t.Fatalf("%+v", ok)
	}
}

func TestLayoutsListShowAddRM(t *testing.T) {
	path := writeCfg(t, `
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
`)
	add := runJSON(t, "layouts", "add", "ws", "--split", "row",
		"--panel", "view=a", "--panel", "view=b,bind=a", "--config", path)
	if !add.OK {
		t.Fatalf("%+v", add)
	}
	data := asMap(t, add.Data)
	if data["name"] != "ws" || data["split"] != "row" {
		t.Fatalf("%v", data)
	}
	list := runJSON(t, "layouts", "list", "--config", path)
	layouts := asSlice(t, asMap(t, list.Data)["layouts"])
	if len(layouts) != 1 {
		t.Fatalf("%v", layouts)
	}
	show := runJSON(t, "layouts", "show", "ws", "--config", path)
	if !show.OK {
		t.Fatalf("%+v", show)
	}
	rm := runJSON(t, "layouts", "rm", "ws", "--config", path)
	if !rm.OK {
		t.Fatalf("%+v", rm)
	}
	missing := runJSONErr(t, "layouts", "show", "ws", "--config", path)
	if missing.Error == nil || missing.Error.Code != CodeNotFound {
		t.Fatalf("%+v", missing)
	}
}

func TestLayoutsAddInlineTypeQueryPanel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	add := runJSON(t, "layouts", "add", "ws", "--split", "row",
		"--panel", "type=item,id=projects,kind=board,group_by=state",
		"--panel", "query=inbox,bind=projects,kind=list",
		"--config", path)
	if !add.OK {
		t.Fatalf("%+v", add)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	leaves := f.Layouts["ws"].Leaves()
	if len(leaves) != 2 {
		t.Fatalf("%+v", leaves)
	}
	if leaves[0].Type != "item" || leaves[0].LeafID() != "projects" || leaves[0].Kind != config.KindBoard {
		t.Fatalf("type panel %+v", leaves[0])
	}
	if leaves[1].Query != "inbox" || leaves[1].Bind != "projects" {
		t.Fatalf("query panel %+v", leaves[1])
	}
}

func TestLayoutsAddPanelWeight(t *testing.T) {
	path := writeCfg(t, `
[views.a]
type = "item"
kind = "list"
[views.b]
type = "item"
kind = "list"
`)
	add := runJSON(t, "layouts", "add", "ws", "--split", "row",
		"--panel", "view=a,weight=2", "--panel", "view=b", "--config", path)
	if !add.OK {
		t.Fatalf("%+v", add)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	leaves := f.Layouts["ws"].Leaves()
	if len(leaves) != 2 || config.PanelWeight(leaves[0]) != 2 || config.PanelWeight(leaves[1]) != 1 {
		t.Fatalf("%+v", leaves)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), "weight = 2") {
		t.Fatalf("%s", body)
	}
}

func TestLayoutsAddFromTOMLAndJSON(t *testing.T) {
	path := writeCfg(t, `
[views.a]
type = "item"
kind = "list"
`)
	tomlAdd := runJSON(t, "layouts", "add", "fromtoml", "--from", `split = "col"
panels = [ { view = "a" } ]`, "--config", path)
	if !tomlAdd.OK {
		t.Fatalf("%+v", tomlAdd)
	}
	if asMap(t, tomlAdd.Data)["split"] != "col" {
		t.Fatalf("%v", tomlAdd.Data)
	}
	jsonAdd := runJSON(t, "layouts", "add", "fromjson", "--from", `{"split":"row","panels":[{"view":"a"}]}`, "--config", path)
	if !jsonAdd.OK {
		t.Fatalf("%+v", jsonAdd)
	}
}

func TestLayoutsAddFromFile(t *testing.T) {
	path := writeCfg(t, `
[views.a]
type = "item"
kind = "list"
`)
	snippet := filepath.Join(t.TempDir(), "lay.json")
	if err := os.WriteFile(snippet, []byte(`{"split":"row","panels":[{"view":"a"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	env := runJSON(t, "layouts", "add", "filelay", "--from", snippet, "--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
}

func TestViewsActionAddAndRM(t *testing.T) {
	path := writeCfg(t, `
[views.todos]
query = "open-todos"
kind = "list"
`)
	env := runJSON(t, "views", "action", "add", "todos",
		"--key", "d", "--label", "done", "--invoke", "update",
		"--args", "trait=todo,value=done", "--after", "exit",
		"--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	data := asMap(t, env.Data)
	acts := asSlice(t, data["actions"])
	if len(acts) != 1 {
		t.Fatalf("%v", data)
	}
	body, _ := os.ReadFile(path)
	s := string(body)
	if !strings.Contains(s, `[[views.todos.actions]]`) || !strings.Contains(s, `after = "exit"`) {
		t.Fatalf("%s", body)
	}
	dup := runJSONErr(t, "views", "action", "add", "todos",
		"--key", "d", "--label", "done", "--invoke", "update", "--config", path)
	if dup.Error == nil || dup.Error.Code != CodeDuplicateName {
		t.Fatalf("%+v", dup)
	}
	open := runJSON(t, "views", "action", "add", "todos",
		"--key", "t", "--label", "todos", "--open", "query=trait:todo refs:{{id}}",
		"--config", path)
	if !open.OK {
		t.Fatalf("%+v", open)
	}
	create := runJSON(t, "views", "action", "add", "todos",
		"--key", "n", "--label", "new todo", "--create", "type=todo",
		"--fields", "project={{id}}", "--config", path)
	if !create.OK {
		t.Fatalf("%+v", create)
	}
	rm := runJSON(t, "views", "action", "rm", "todos", "--key", "d", "--config", path)
	if !rm.OK {
		t.Fatalf("%+v", rm)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Views["todos"].Actions) != 2 {
		t.Fatalf("%+v", f.Views["todos"].Actions)
	}
	missing := runJSONErr(t, "views", "action", "rm", "todos", "--key", "d", "--config", path)
	if missing.Error == nil || missing.Error.Code != CodeNotFound {
		t.Fatalf("%+v", missing)
	}
}

func TestViewsActionAddInput(t *testing.T) {
	path := writeCfg(t, `
[views.todos]
query = "open-todos"
kind = "list"
`)
	env := runJSON(t, "views", "action", "add", "todos",
		"--key", "D", "--label", "due", "--invoke", "update",
		"--args", "trait=due,value={{input.date}}",
		"--input", "name=date,schema=trait:due,prompt=Due date",
		"--config", path)
	if !env.OK {
		t.Fatalf("%+v", env)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a := f.Views["todos"].Actions[0]
	if len(a.Inputs) != 1 || a.Inputs[0].Name != "date" || a.Inputs[0].Schema != "trait:due" {
		t.Fatalf("%+v", a.Inputs)
	}
}

func TestConfigPinUnpinAfterCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	pin := runJSON(t, "config", "pin", "t=todo", "--config", path)
	if !pin.OK {
		t.Fatalf("%+v", pin)
	}
	if asMap(t, pin.Data)["type"] != "todo" {
		t.Fatalf("%v", pin.Data)
	}
	after := runJSON(t, "config", "after-create", "open", "--config", path)
	if !after.OK || asMap(t, after.Data)["after_create"] != "open" {
		t.Fatalf("%+v", after)
	}
	view := runJSON(t, "views", "add", "todos", "--query", "open-todos",
		"--after-create", "edit", "--config", path)
	if !view.OK {
		t.Fatalf("%+v", view)
	}
	setView := runJSON(t, "views", "after-create", "todos", "select", "--config", path)
	if !setView.OK {
		t.Fatalf("%+v", setView)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.AfterCreateMode() != config.AfterCreateOpen {
		t.Fatalf("global %q", f.AfterCreateMode())
	}
	if f.Views["todos"].AfterCreate != config.AfterCreateSelect {
		t.Fatalf("view %q", f.Views["todos"].AfterCreate)
	}
	unpin := runJSON(t, "config", "unpin", "t", "--config", path)
	if !unpin.OK {
		t.Fatalf("%+v", unpin)
	}
	f, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.CreateKeys()) != 0 {
		t.Fatalf("%v", f.CreateKeys())
	}
}

func TestConfigPathAndCheck(t *testing.T) {
	path := writeCfg(t, `
[views.a]
type = "item"
kind = "list"
`)
	got := runJSON(t, "config", "path", "--config", path)
	if !got.OK || asMap(t, got.Data)["path"] != path {
		t.Fatalf("%+v", got)
	}
	ok := runJSON(t, "config", "check", "--config", path)
	if !ok.OK || asMap(t, ok.Data)["valid"] != true {
		t.Fatalf("%+v", ok)
	}
	if asMap(t, ok.Data)["catalog"] != "snapshot" {
		t.Fatalf("catalog %v", ok.Data)
	}
	bad := writeCfg(t, `
[views.board]
type = "item"
kind = "board"
`)
	fail := runJSONErr(t, "config", "check", "--config", bad)
	if fail.OK || fail.Error == nil || fail.Error.Code != CodeValidationFailed {
		t.Fatalf("%+v", fail)
	}
	details := asMap(t, fail.Error.Details)
	errs := asSlice(t, details["errors"])
	if len(errs) == 0 {
		t.Fatalf("%v", details)
	}
	if asMap(t, errs[0])["line"] == nil {
		t.Fatalf("want line in %v", errs[0])
	}
}

func TestConfigCheckActionWarningsAndErrors(t *testing.T) {
	warn := writeCfg(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "x"
label = "done"
invoke = "update"
args = { value = "false" }
`)
	ok := runJSON(t, "config", "check", "--config", warn)
	if !ok.OK || asMap(t, ok.Data)["valid"] != true {
		t.Fatalf("%+v", ok)
	}
	warns := asSlice(t, asMap(t, ok.Data)["warnings"])
	if len(warns) != 1 {
		t.Fatalf("warnings %v", warns)
	}
	if asMap(t, warns[0])["level"] != "warning" {
		t.Fatalf("%v", warns[0])
	}

	bad := writeCfg(t, `
[views.t]
query = "q"
kind = "list"
[[views.t.actions]]
key = "j"
label = "nope"
invoke = "update"
`)
	fail := runJSONErr(t, "config", "check", "--config", bad)
	if fail.OK || fail.Error == nil || fail.Error.Code != CodeValidationFailed {
		t.Fatalf("%+v", fail)
	}
}

func TestConfigCheckLiveCatalogAndVault(t *testing.T) {
	path := writeCfg(t, `
[views.t]
type = "ghost"
kind = "list"

[[views.t.actions]]
key = "d"
label = "links"
invoke = "outlinks_custom"
`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/health":
			_, _ = w.Write([]byte(`{"ok":true,"data":{"status":"ok"}}`))
		case "/v1/commands":
			_, _ = w.Write([]byte(`{"ok":true,"data":{"commands":[{"id":"outlinks_custom"},{"id":"update"}]}}`))
		case "/v1/schema":
			_, _ = w.Write([]byte(`{"ok":true,"data":{"version":1,"types":{"item":{"name":"item"}},"queries":{"q":{"name":"q","query":"type:item"}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	snap := runJSONErr(t, "config", "check", "--config", path)
	if snap.OK || snap.Error == nil {
		t.Fatalf("snapshot should reject outlinks_custom: %+v", snap)
	}

	live := runJSON(t, "config", "check", "--url", srv.URL, "--token", "t", "--config", path)
	if !live.OK {
		t.Fatalf("live: %+v", live)
	}
	if asMap(t, live.Data)["catalog"] != "live" {
		t.Fatalf("catalog %v", live.Data)
	}

	vault := runJSON(t, "config", "check", "--vault", "--url", srv.URL, "--token", "t", "--no-start", "--config", path)
	if !vault.OK {
		t.Fatalf("vault: %+v", vault)
	}
	warns := asSlice(t, asMap(t, vault.Data)["warnings"])
	if len(warns) == 0 {
		t.Fatalf("want schema warnings, got %v", vault.Data)
	}
	found := false
	for _, w := range warns {
		msg, _ := asMap(t, w)["message"].(string)
		if strings.Contains(msg, "unknown type") || strings.Contains(msg, "ghost") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("want unknown type warning, got %v", warns)
	}
}

func TestUnknownCommandJSON(t *testing.T) {
	fail := runJSONErr(t, "views", "explode")
	if fail.Error == nil || fail.Error.Code != CodeCommandNotFound {
		t.Fatalf("%+v", fail)
	}
}

func TestHumanViewsList(t *testing.T) {
	path := writeCfg(t, `
[views.projects]
type = "item"
kind = "list"
`)
	var out, errb bytes.Buffer
	if err := Run([]string{"views", "list", "--config", path}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "projects") {
		t.Fatalf("%s", out.String())
	}
}

func TestErrorEnvelopeShape(t *testing.T) {
	fail := runJSONErr(t, "views", "show", "nope", "--config", filepath.Join(t.TempDir(), "c.toml"))
	if fail.OK || fail.Error == nil || fail.Error.Code == "" || fail.Error.Message == "" {
		t.Fatalf("envelope %+v", fail)
	}
	if fail.Error.Code != CodeNotFound {
		t.Fatalf("code %s", fail.Error.Code)
	}
}

func TestResolveOpen(t *testing.T) {
	path := writeCfg(t, `
[views.projects]
type = "item"
kind = "list"
[layouts.ws]
split = "row"
panels = [ { view = "projects" } ]
`)
	kind, err := ResolveOpen(path, "projects")
	if err != nil || kind != TargetView {
		t.Fatalf("%s %v", kind, err)
	}
	kind, err = ResolveOpen(path, "ws")
	if err != nil || kind != TargetLayout {
		t.Fatalf("%s %v", kind, err)
	}
	kind, err = ResolveOpen(path, "home")
	if err != nil || kind != TargetHome {
		t.Fatalf("%s %v", kind, err)
	}
	if _, err := ResolveOpen(path, "ghost"); err == nil {
		t.Fatal("expected not found")
	}
}

func writeCfg(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runJSON(t *testing.T, args ...string) Response {
	t.Helper()
	var out, errb bytes.Buffer
	if err := Run(append(args, "--json"), &out, &errb); err != nil {
		t.Fatalf("err %v out=%s err=%s", err, out.String(), errb.String())
	}
	return decodeResp(t, out.Bytes())
}

func runJSONErr(t *testing.T, args ...string) Response {
	t.Helper()
	var out, errb bytes.Buffer
	err := Run(append(args, "--json"), &out, &errb)
	if err == nil {
		t.Fatalf("expected error out=%s", out.String())
	}
	return decodeResp(t, out.Bytes())
}

func TestParseTUIPollInterval(t *testing.T) {
	flags, err := ParseTUI([]string{"--poll-interval", "2s", "--url", "http://127.0.0.1:9"})
	if err != nil {
		t.Fatal(err)
	}
	if flags.PollInterval != 2*time.Second {
		t.Fatalf("got %v", flags.PollInterval)
	}
	_, err = ParseTUI([]string{"--poll-interval", "nope"})
	if err == nil || !strings.Contains(err.Error(), "poll-interval") {
		t.Fatalf("got %v", err)
	}
}

func TestParseTUIASCII(t *testing.T) {
	flags, err := ParseTUI([]string{"--ascii"})
	if err != nil {
		t.Fatal(err)
	}
	if !flags.ASCII {
		t.Fatal("ascii")
	}
}

func decodeResp(t *testing.T, raw []byte) Response {
	t.Helper()
	var env Response
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("json %v: %s", err, raw)
	}
	return env
}

func asMap(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("not map: %T %v", v, v)
	}
	return m
}

func asSlice(t *testing.T, v any) []any {
	t.Helper()
	s, ok := v.([]any)
	if !ok {
		t.Fatalf("not slice: %T %v", v, v)
	}
	return s
}
