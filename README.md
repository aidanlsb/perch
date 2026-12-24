# Perch

A terminal UI for [Raven](https://github.com/aidanlsb/raven).
Markdown stays the source of truth. Every read and mutation goes through
`rvn api` (`POST /v1/invoke`). Perch does not import Raven internals and
does not write vault files itself.

## Install

Requires Go 1.27.5+ and a `rvn` binary on `PATH`.

```bash
go install github.com/aidanlsb/perch/cmd/perch@latest
```

Or from a checkout:

```bash
git clone https://github.com/aidanlsb/perch
cd perch
make build
./perch --help
```

## Run

From a vault, or with an explicit path:

```bash
perch
perch todos
perch home
perch --vault-path /path/to/vault
perch --url http://127.0.0.1:7438 --token "$RAVEN_API_TOKEN" --no-start
perch --poll-interval 2s
```

`--url` must be `http` or `https` to a loopback IP (`127.0.0.0/8` or `::1`).
Hostnames such as `localhost` are rejected so DNS cannot steer the bearer
token off-box.

`--ascii` (or `PERCH_ASCII=1`, or `ascii = true` in config) swaps rounded
borders, brand, and cursor glyphs for ASCII so a limited terminal still
lines up. Success toasts auto-dismiss in the top bar; errors stay there
until the next action. `?` help lists this view’s actions plus keys for
the current screen, not the whole keymap. Help, the footer, and key
dispatch share one binding table. Help wraps long lines, uses extra
columns when the terminal is wide, and scrolls; it is not capped at 80
columns. The footer packs the most relevant keys into the terminal width.

Perch requires an `rvn api` that reports an index revision (`GET /v1/revision`,
Raven PR 312). Trait writes use Raven's create-or-replace `update` (PR 344),
which needs Raven 0.3.0, as do projections (`project` on a view). Older servers
are a startup error when revision is missing; `update` against 0.2.0 fails
because the old two-arg form is gone. The TUI polls that endpoint
about once a second (`--poll-interval`, or `PERCH_POLL_INTERVAL`) and refreshes
visible panels when the vault changes. Set `PERCH_DEBUG_LOG` to a file path
to append a line for any command that takes longer than a second.

If nothing is listening, Perch starts `rvn api --json --port 0` as a child
and sends SIGTERM to that child on exit. If a server is already up and you
pass a token, Perch connects and leaves it running.

## Views and layouts

A **view** has **type** (a schema type name) and/or **query** (a Raven
saved query name), plus one presentation: **list**, **board**
(grouped by an enum or ref field), or **date** (grouped by a
date/datetime field). `kind` is required; it is not inferred from
`group_by`. Query is the source when set; type names the schema used
for columns and grouping. Query views that need a schema must set
`type` (Perch does not parse `type:` out of a saved-query body).
Inline RQL is not allowed on a view except as
`open.query` on a `[[views.*.actions]]` entry; `:` in the
TUI runs an ad-hoc query. `S` saves that query in Raven
(`query_saved_set`) and writes `[views.<name>]` with `query = "<name>"`.
Optional `inputs` are
sent with saved-query `query` calls. `{{selected}}` in `inputs` or
`filter` is filled from another panel's current selection.
For trait, section, and link rows this is the containing file object
(`object_id` / `file_object_id` / `source_id`), not the row id. A
section-scoped id (`fileObject#slug`) is bound as the file object.

Trait query rows (`query_kind: "trait"`) show the trait `content` as the
primary label in list, board, and date views. Wiki-links in content are
shown as their alias or target, not `[[…]]`. When content is empty, the
parent note title or object id is used so the row is not blank. List
columns then show `trait`, `value`, and `source` (`file_path:line`) as
secondary context unless `fields` or `hide` says otherwise; the raw
trait id (`path.md:trait:N`) is not a column. Preview of a nested row
leads with that same label.

`fields` is the full column list, in order, for every row kind. `hide`
drops names from that list, or from the source default when `fields` is
unset. With neither set, object lists show title, id, and schema fields
as they do today; trait lists show content, trait, value, and source.
Layout panels inherit `fields` and `hide` from their view. Unknown names
are a `perch config check` error when they are empty or not a column
identifier; against a live schema, names that are neither reserved nor a
field the source can return are warnings.

Reserved column names (row model, not vault fields):

| Name | Cell |
| --- | --- |
| `title` / `content` | Primary label |
| `id` | Row id |
| `type` | Schema type or trait type |
| `trait` | Trait name (`trait_type`) |
| `value` | Trait value |
| `path` | `file_path` |
| `line` | Source line |
| `source` | `file_path:line` |

Vault field names (`due`, `state`, …) are extra columns, not reserved.
`hide = ["trait", "value"]` is enough for a single-trait todos query.
Narrow terminals still drop secondary columns from the right; the
selected-row highlight still spans the full pane width.

### Columns from related rows

`project` adds values from related rows, such as the due date on the same
line as a todo. Each entry names a column and gives a Raven
[projection](https://github.com/aidanlsb/raven/blob/main/docs/querying/query-language.md#projections):
an RQL query and the field to select from it.

```toml
[views.todos]
query = "todos"      # trait:todo as $t .value==true
kind = "list"
fields = ["content", "due", "priority"]
sort = "due"

[views.todos.project]
due = { query = "trait:due at($t)", select = "value" }
priority = { query = "trait:priority at($t)", select = "value" }
```

- Each projection query must use the source's row binding. A saved query
  declares its own (`as $t` after the root). For a `type` source, Perch names
  the row `$row`.
- A projected name works in `fields`, `hide`, `sort`, and `group_by`. With
  `fields` unset, projected columns are added to the source default. If a vault
  field has the same name, the projection is shown.
- Several matches are joined with commas in a cell, and put the row in several
  board columns. Rows with no match sort last in either direction.
- Projected values are read-only: `H` / `L` do not move cards on a board
  grouped by one.
- Use Raven 0.3.1 or later for relationship projections such as
  `type:project contains($t)`. On 0.3.0 they can exceed Perch's 20-second query
  limit in a large vault.
- Reserved column names are rejected. `perch config check --vault` warns when
  the saved query declares no binding.
- `project` on a `{ view = "…" }` panel replaces the view's whole table.

A **layout** is a nested split of panels. Each leaf is a named `view`, or
a `type` / `query` inline (with optional `inputs`, `kind` / `group_by` /
`fields` / `hide`, `sort`, `limit`, and `id` / `name` so other panels can `bind` to it). `split` is
`row` (side by side) or `col` (stacked). `weight` is relative split size
(default 1). A `{ view = "…" }` panel may override present keys from the
named view. `bind` names the panel whose
selection fills `{{selected}}` in that panel. Bound panels update as the
driving selection moves. Enter in the driving panel moves focus to the
bound panel. A view opens on its own as a one-panel layout; you do not
need a `[layouts.*]` table just to look at a `[views.*]`.

`sort` accepts comma-separated keys, such as `"due, name desc"`. Later
keys break ties. Each key defaults to ascending. Set an explicit value
order with `"due, priority order high medium low"`. Unlisted values sort
after listed values, and missing values for projections sort last.
Perch sorts loaded rows. `[ui] limit` is the query page size
(0 or omitted = 500). A view or panel may override it with `limit`.
`ctrl-f` loads the next page.

List, board, and date presentations work the same whether the source is
a schema type or a saved query.

`Space t` lists every schema type as a plain list unless `[ui]
omit_types` names some to hide (empty by default; Raven cannot query
`type:section`, so examples list it there). `[ui]` also sets `density`
(`compact`, the default, or `comfortable`), poll timing
(`poll_interval` default 1s, plus `refresh_debounce`, `max_poll_backoff`,
`poll_timeout`), and an optional `theme` palette (`accent` plus `light` /
`dark` colors). Unset keys keep the defaults in `examples/config.toml`.
`--poll-interval` / `PERCH_POLL_INTERVAL` override `poll_interval`.
Perch does not invent board
or date views from the schema. `.` still cycles date granularity
(day → week → month) inside a date view. There is no sidebar:
navigation is the Space leader, pickers, and hotkeys. Preview opens
only with `p` or an explicit view key, never because a query returned
trait rows.

Bare `perch` opens the first `[layouts.*]` in config file order. With no
layouts, the first `[views.*]` as a one-panel layout. Home is seeded
under that first screen, so backing out lands on Home. If neither is
configured, Perch starts on **Home**, with panels for views and layouts
and for vault types. Enter opens the selected item. `Space q` opens the
saved query picker. `Space v`
(and `Space l`) lists views and layouts. It does not pick a schema type
on its own. `Space h` / `gh` jump to Home from anywhere.
`perch <target>` (or `perch open <target>`) opens Home, a named view,
layout, saved query, or type; Home still sits under that screen.

## Config

Defaults live in Perch's own file (Raven never reads it), defaulting to
`~/.config/perch/config.toml`. See `examples/config.toml`. Type, query,
and field names in examples are not special.

```toml
[views.projects]
type = "item"
kind = "board"
group_by = "state"
fields = ["state", "when"]

[views.tasks]
type = "task"
inputs = { item = "{{selected}}" }
kind = "list"

[layouts.workspace]
split = "row"
panels = [ { view = "projects" }, { view = "tasks", bind = "projects" } ]

[layouts.direct]
split = "row"
panels = [
  { type = "item", id = "projects", kind = "board", group_by = "state" },
  { query = "inbox", bind = "projects", kind = "list" },
]
```

### View actions

`[[views.<name>.actions]]` declares per-view hotkeys. Perch assumes nothing
about a vault schema; every vault-specific command is this config. Each
action has a `key`, a `label`, and exactly one of `invoke` (an `rvn api`
`POST /v1/invoke` command) or `open` (`query` of inline RQL, or `view` of
another named view). `args` values are templates:
`{{id}}`, `{{path}}`, `{{line}}`, `{{type}}`, `{{value}}` (trait value),
`{{fields.<name>}}`, `{{input.<name>}}`. Unknown variables are a config error. There are no
conditionals or loops. Actions never run a shell.

```toml
[views.todos]
query = "open-todos"
kind = "list"

[[views.todos.actions]]
key = "d"
label = "done"
invoke = "update"
args = { trait = "todo", value = "done" }
after = "exit"

[[views.todos.actions]]
key = "D"
label = "due"
invoke = "update"
args = { trait = "due", value = "{{input.date}}" }
inputs = [ { name = "date", schema = "trait:due", prompt = "Due date" } ]

[views.projects]
type = "item"
kind = "board"
group_by = "state"

[[views.projects.actions]]
key = "n"
label = "new todo"
create = { type = "todo", fields = { project = "{{id}}" } }

[[views.projects.actions]]
key = "o"
label = "open"
invoke = "set"
args = { state = "open" }

[[views.projects.actions]]
key = "t"
label = "open todos"
open = { query = "trait:todo refs:{{id}}" }
```

`create = { type, fields }` opens the same create form as `Space n`, with
templated fields prefilled. The view's `key` is the only create binding
on that view; with no create action there is no create key. `Space n`
still works from every screen.

Pinned create shortcuts live under `[create.keys]` (single characters
that are not already `Space n` bindings: `n` is the type picker). Example:
`t = "todo"` so `Space n t` opens the todo form. If no keys are pinned,
`Space n` still opens the which-key group (`Space n n` is the picker).
`new` passes the type's declared `default_template` when the schema binds
one; it does not pick among `templates` when no default is set. The create
form shows that template id when bound.
`after_create` is
`select` (default), `open`, or `edit`, globally or per view. After
create, matching visible views (same pane type name) overlay the new
object and put the cursor on it. A toast offers `enter` to open it in
Perch and `e` for the configured editor.

The create form lists required fields first (title/name first when the
schema or `new` needs it), then optional. Each field uses `WidgetForType`.
Tab / shift-tab and j/k move; enter edits; ctrl+s submits; esc cancels
(confirms if anything was entered). Optional fields may stay empty.
`new` is create-only: if the object exists, the error stays on the form
with what you typed.

Each action sets exactly one of `invoke`, `open`, or `create`.

Each `inputs` entry sets exactly one of `schema` or `kind`. Schema bindings
are explicit (`trait:<name>` or `field:<type>.<field>`) and never inferred
from arg names. The widget comes from the schema's declared type:

| schema type | widget |
|---|---|
| `date`, `datetime` | date picker |
| `enum` | single-choice list of the schema's `values` |
| `bool` / `boolean` | yes/no list |
| `ref` / `ref[]` | object picker limited to `target` (one pick; `ref[]` still one id, comma-separated if typed) |
| `number` | numeric prompt |
| `string`, `url`, other | text prompt, with type validation |
| empty (valueless trait) | no input; that entry is skipped |

`required` and `default` come from the schema when it declares them. An
input `default` overrides (templates like `{{value}}`, or a literal such
as `today`). Kind-only inputs stay for values that are not schema fields:
`text`, `date`, `choice` (explicit `options`), `ref` (explicit `query` of
a saved query). Inputs are collected once per invocation, then applied to
every selected row. Esc cancels with no writes. Entered values are
validated against the schema type before invoke; the widget shows the
error inline.

The built-in `s` set-field flow uses the same type-to-widget map.

`perch config check` validates binding syntax, kinds, choice options, and
that every `{{input.<name>}}` names a declared input. It does not talk to
a vault, so it cannot prove a trait or field exists. The TUI's
`File.Validate` (schema load and `r` refresh, which re-fetches
`GET /v1/schema`) warns when a bound element is missing.

`confirm` defaults to false. Destructive commands (`delete`, `move`,
schema-remove, …) still use the existing dry-run then confirm path.
`after` is `refresh` (default), `exit` (quit after a successful apply —
`perch todos`, mark done, leave), or `none`. With a multi-select,
invoke uses Raven bulk when the command has a bulk form (`update` with
`trait_ids`, `set`/`delete`/`reclassify` with `references`), otherwise
a bounded worker pool; one confirmation, per-object overlay, one
refresh, cursor preserved; partial failures stay on screen. `open`
always uses the cursor row.

Custom keys override built-in single-key bindings (`x`, `n`, `H`, `L`, …)
for that view only. `j`/`k`/`q`/`esc`/`Space`/`enter`/`tab`/`v`/`?`/`a`/`s`
and other navigation keys are reserved (`a` and `s` are `Space a`
add-trait and set-field). `perch config check` errors on
reserved keys, duplicate keys, missing `key`/`label`, both or neither
of `invoke`/`open`/`create`, bad templates, and unknown command names (checked
against the known `rvn api` surface). Collisions with overridable
builtins are warnings. Layout panels inherit actions from their named
view. `Space a` lists this view's actions first, then add trait / set
field / move / reclassify / delete / trash. After delete, `u` restores
the last trashed object (one-shot; Raven `restore`). Move does not go to
trash. `Space n` is create.
`Space S` is schema add/rename/remove. `?` help and the footer list them too.

Identity args are filled in when missing: `update` gets `ref` (the selected
row identity: trait id, `file.md:N`, section, or object id),
`set`/`unset`/`delete`/`reclassify` get `reference`, `move` gets
`source`. Extra `set` keys become `fields-json`. Multi-select `update` on
trait ids uses one bulk call (`trait_ids`, `trait`, `value`, `confirm`);
multi-select `set` / `delete` / `reclassify` use `references` + `confirm`;
multi-select `move` uses `object_ids` when the destination ends in `/`.
Other per-row invokes run concurrently (bounded worker pool).

Exactly one of `type` or `query` is required on a view. Renderer keys
(`kind`, `group_by`, `fields`, `hide`, `sort`, `filter`, `granularity`,
`limit`, `project`) sit
directly on the view or inline panel. A layout panel is a named `view`,
or that same `type` / `query` plus those keys inline. A `source` key is a
startup error. `kind` is `list`, `board`, or `date`. Board `group_by` is
an enum or ref field. Date `group_by` is a date/datetime field;
`granularity` is `day`, `week`, or `month`. Optional `filter` is an RQL
predicate appended to the type query or saved-query body.

`[[types.*.layouts]]` and `[[queries.*.layouts]]` are a startup error
pointing at this shape. Nested `layout = { … }` on a view or panel, the
old single `layout =` form, and `[[views]]` array of tables are likewise
rejected. The word `layout` means only `[layouts.<name>]`.

At startup Perch validates views against `GET /v1/schema` and
`query_saved_list`, and shows warnings in the footer (with line numbers)
for unknown types, queries, or fields.

`,` opens the config file in the editor from `GET /v1/session`, jumping
to the current view's table where the editor supports a line argument.
On return Perch reloads and validates; errors include line numbers and
the last good config is kept. `S` prompts for a name and writes the
on-screen view (`type` or `query` plus `kind` / `group_by` / `fields` / `hide`) as
`[views.x]`, which is then openable from Home and `Space v`. Ad-hoc `:`
queries are saved with `query_saved_set` then referenced by name. Config
writes go only to Perch's config, never the vault.

## CLI (for agents)

Do not edit `config.toml` by hand and do not drive the TUI. The CLI is the
stable way to list, add, and remove views, layouts, per-view actions,
`[create.keys]` pins, and `after_create`. Bare `perch` still
opens the TUI. `perch <target>` and `perch open <target>` open the TUI on
that target: `home`, a named view, a named layout, a saved query from
`/v1/schema`, or a schema type, in that order. Views win if a layout
shares the name. Built-in subcommands (`views`, `layouts`, `config`,
`open`, `skill`) win over a target of the same name. Saved queries accept
trailing `key=value` or positional args; missing args open a prompt.
Home sits under the opened screen. Unknown targets are `NOT_FOUND`.

```bash
perch views list
perch views show projects
perch views add projects --type item --present kind=board,group_by=state,fields=state,when
perch views add tasks --type task --inputs item='{{selected}}' --present kind=list
perch views add inbox --query inbox --present kind=list
perch views rm projects            # errors if a layout references it
perch views rm projects --force    # drops those panels (and empty layouts)
perch views action add todos --key d --label done --invoke update --args trait=todo,value=done --after exit
perch views action add todos --key D --label due --invoke update --args trait=due,value='{{input.date}}' --input name=date,schema=trait:due,prompt=Due
perch views action add projects --key n --label 'new todo' --create type=todo --fields project='{{id}}'
perch views action rm todos --key d
perch views after-create todos select

perch layouts list
perch layouts show workspace
perch layouts add workspace --split row --panel view=projects --panel view=tasks,bind=projects
perch layouts add direct --split row --panel type=item,id=projects,kind=board,group_by=state --panel query=inbox,bind=projects,kind=list
perch layouts add nested --from 'split = "row"
panels = [ { view = "projects" }, { split = "col", panels = [ { view = "tasks", bind = "projects" } ] } ]'
perch layouts rm workspace

perch config path
perch config check
perch config check --url http://127.0.0.1:7438
perch config check --vault --no-start --url http://127.0.0.1:7438 --token "$RAVEN_API_TOKEN"
perch config pin t=todo
perch config unpin t
perch config after-create select
perch home
perch todos
perch open projects
perch open workspace
perch person

perch skill list
perch skill install --confirm --json
perch skill remove perch --confirm --json
perch skill doctor
```

Every command accepts `--json` (anywhere) and `--config path`. On success the
envelope is `{ "ok": true, "data": ... }`. On failure it is
`{ "ok": false, "error": { "code": "...", "message": "..." } }` and the
process exits nonzero. `error.details` may add line numbers or names.

| Code | When |
| --- | --- |
| `INVALID_ARGS` | Bad flags or extra arguments |
| `MISSING_ARGUMENT` | Required name or `--type` / `--query` / `--panel` missing |
| `NOT_FOUND` | Unknown view, layout, saved query, type, or `open` target |
| `DUPLICATE_NAME` | `add` when the name already exists |
| `VALIDATION_FAILED` | Config fails the existing loader (kinds, `group_by`, layout trees) |
| `CONFIG_INVALID` | (reserved; decode failures are reported as `VALIDATION_FAILED` with a line) |
| `FILE_READ_ERROR` | Config or `--from` file could not be read |
| `FILE_WRITE_ERROR` | Atomic write failed |
| `CONFIRMATION_REQUIRED` | `views rm` while a layout still references the view; pass `--force` |
| `COMMAND_NOT_FOUND` | Unknown subcommand |
| `INVALID_INPUT` | Bad `--present`, `--inputs`, `--panel`, `--open`, `--create`, `--input`, or `--from` TOML |
| `INVALID_JSON` | `--from` JSON did not parse |
| `MULTIPLE_MATCHES` | (reserved) |
| `SKILL_NOT_FOUND` | Unknown shipped skill name |
| `SKILL_NOT_INSTALLED` | `skill remove` of a skill that is not installed |
| `SKILL_PATH_UNRESOLVED` | Install root could not be resolved; pass `--dest` |

`config check` prints `path:line: message` and, with `--json`, puts the same
list in `error.details.errors` (warnings in `data.warnings` when `valid` is
true). Invoke names are checked against the snapshot `rvn api` command
surface, or against live `GET /v1/commands` with `--url` (snapshot is the
fallback if that fetch fails). `--vault` also runs live `Validate` and
`ValidateCommands` against schema and commands. Writes are temp-file + rename, keep
comments on untouched tables, and refuse to save anything the validator
would reject.

`--present` is `kind=board,group_by=state,fields=title,state,hide=id`. It
may include `sort=when desc` and `limit=N`. `--layout` was renamed to
`--present`. Commas inside `fields` and `hide` belong to the list.
`--from` is a TOML or JSON snippet, a file path, or `-` for stdin.

## Agent skill

Perch ships an [Agent Skills](https://agentskills.io) file at
`skills/perch/SKILL.md`. It teaches the CLI above: `--json`, `config check`,
`{{selected}}` bindings, and the rule that Perch does not assume a vault
schema. Install it the same way Raven installs skills:

```bash
perch skill list --json
perch skill install --confirm --json
perch skill install perch --scope project --confirm --json
perch skill remove perch --confirm --json
perch skill doctor --json
```

`perch skills` is an alias. User scope writes `~/.agents/skills`. Project
scope writes `.agents/skills` in the current directory. `--dest` overrides
the root.

Install and remove preview by default (`ok: true` with `needs_confirm: true`)
and write nothing. Agents cannot answer a y/N prompt; Perch never asks for
one. Pass `--confirm` to apply. A `.perch-skill-receipt.json` marks
Perch-managed files. A skill directory without that receipt is left alone.

## Pickers and search

Navigation keys use `Space` as a leader in browse and note mode. Press
`Space` once to enter a pending leader state (the footer lists the
keys). `esc` or an unknown key cancels. Bare `t` `d` `f` `c`
do nothing in normal mode so they cannot fire by accident. Bare `n` is
next search hit (`Space n` is create). Bare `S` saves the on-screen
view (`Space S` is schema). Bare `q`
quits; `Space q` is still saved queries. Bare `v`
toggles multi-select; `Space v` is the views picker. Bare `s`
edits a field or trait; `Space s` is content search. `ctrl-p` and
`,` still work without the leader.

With no view or layout loaded, Perch starts on Home. `Space Space` is
the navigation menu (Home is the first item).

| Key | Opens |
| --- | --- |
| `Space Space` | Navigation menu: home, views, types, queries, daily, notes, search, new, schema, actions, config |
| `Space h` / `gh` | Home dashboard |
| `Space t` | Types from `GET /v1/schema` (fuzzy). Selecting fills the main pane with that type's objects as a plain list. |
| `Space d` | Daily-note date picker, starting on today (`GET /v1/session` `daily.today_id` when present). `h`/`l` move a day, `j`/`k` a week, `t` today. Enter resolves or creates that day's daily note via `daily`. |
| `Space q` | Saved queries (fuzzy). `x` removes the selected query (`query_saved_remove`) after confirm. Bare `q` quits; `ctrl+c` always quits, including while a request is pending. |
| `Space v` | Saved views and layouts |
| `ctrl-p` / `Space f` | Notes: fuzzy over the `objects` corpus (paginated, cached, background), plus Raven `search` after two characters |
| `Space s` | Full-text content search (`POST /v1/invoke` command `search`) |
| `Space a` | Actions: this view's config actions, then add trait (`a`), set field (`s`), move, reclassify, delete, trash (`t`) |
| `Space n` | New object (every screen): pinned types from `[create.keys]`, `n` type picker. Always the which-key group, even with no pins. Applies the type's declared `default_template` when the schema binds one. |
| `Space S` | Schema definition (every screen): `T`/`f`/`A` add type/field/trait, `r`/`F` rename type/field, `x`/`d`/`t` remove type/field/trait |
| `/` | Fuzzy search in the current view; `n` / `N` next/previous hit |
| `:` | Ad-hoc RQL |
| `,` / `Space ,` | Config at the current view's entry |
| `S` | Save the on-screen view as `[views.name]` (ad-hoc RQL is saved in Raven first) |
| `s` | Set / edit the selected object's field or a trait value (schema-typed widget). With a multi-selection, the field picker lists only fields common to every selected object's type. |
| `x` | Fast-toggle a trait row (`bool`, two-value `enum`, or open the value picker). With a multi-selection, every row is set to the same target derived from the first selected item (see Keys). |
| `H` / `L` | Move the selected board card to the previous / next column (`set` / `unset` the group-by field). With a multi-selection, every selected card moves one column. |
| `v` | Toggle selection on the cursor row and move down |
| `V` | Range-select: anchor at the cursor, `j`/`k` extend, `v` or `V` commits the range into the selection |
| `ctrl-a` | Select all visible (filtered) rows in the focused pane |

Saved queries that declare `args` open an argument prompt. Values are sent as
`query` `inputs` (`{{args.*}}`). Esc steps back one argument, then returns to
the query picker if that is how you got here.

## Preview and editor

`p` toggles a preview pane of the selected row's rendered Markdown.
Trait, section, and link rows preview the containing object, scrolled to
the row's source line, with the target line marked. Opening a trait view
(`query_kind: "trait"`) turns preview on unless you have toggled it off
with `p`. Reads are cached; moving the cursor does not block the UI.

`e` opens the selected row's file in the editor from browse, preview, note
view, or the notes picker. When the row carries `file_path` and `line`
(as trait queries do), the editor jumps to that location. Perch does not
wait on `read` when `file_path` is already on the row.

Enter on a nested row opens the containing object's note view, scrolled
to the row's line. `S` saves the on-screen view's type or query and
layout; it does not treat the selected row as an object. Ad-hoc RQL is
saved into Raven as a named query, then referenced from config.

## Keys

`?` lists this table inside the TUI. History is one stack across Home,
browse views, and notes. `[` / `ctrl-o` go back, `]` / `ctrl-i` forward.
`esc` / `backspace` unwind local state first (multi-select, search, preview focus,
zoom, bound panel, backlinks pane), then pop that stack, and land on
Home rather than an empty pane. `esc` clears an active selection before
any of those other layers. Overlays step back with `esc` (`q` types
into a fuzzy picker; it does not close it). Bare `q` quits from browse, Home, and note. `ctrl+c` always quits, even while a request is pending.

| Key | Action |
| --- | --- |
| `hjkl` / arrows | Move inside the focused panel |
| `ctrl-h/j/k/l` | Move focus among panels |
| `ctrl-w h/j/k/l` | Same as `ctrl-h/j/k/l` |
| `tab` / `shift-tab` | Cycle focus among panels |
| `ctrl-w o` | Zoom the focused panel |
| `ctrl-w =` | Restore splits |
| `gg` / `G` | Top / bottom |
| `ctrl-d` / `ctrl-u` | Half-page down / up |
| `enter` | Open note / follow link / move to the bound panel |
| `Space` | Leader for navigation keys |
| `Space Space` | Navigation menu |
| `Space h` / `gh` | Home |
| `Space t` | Type picker |
| `Space d` | Daily-note date picker |
| `Space q` | Saved query picker |
| `q` | Quit (browse / home / note) |
| `Space v` | Views and layouts |
| `ctrl-p` / `Space f` | Notes picker |
| `Space s` | Full-text content search |
| `Space a` | Actions menu (this view first, then add trait / set field / move / delete / trash) |
| `Space a a` | Add a trait to the selected row (`update`) |
| `Space a s` | Set a field on the cursor object |
| `Space a t` | Trash listing (`trash_list`); enter restores with preview then confirm |
| `u` | Restore the last trashed object (one-shot; `restore` with confirm) |
| `Space n` | New object: pinned `[create.keys]`, `n` type picker |
| `Space S` | Schema: add/rename/remove type, field, trait |
| view keys | Config `[[views.*.actions]]` hotkeys; override builtins in that view. A `create` action binds that view's create key; with none, there is no create key. |
| `v` | Toggle selection and move down |
| `V` | Range-select (`j`/`k` extend; `v`/`V` commit) |
| `ctrl-a` | Select all visible rows |
| `s` | Set / edit field or trait (the selection if any, else the cursor) |
| `x` | Toggle / cycle trait (the selection if any, else the cursor) |
| `H` / `L` | Move board card(s) to previous / next column |
| `/` | Fuzzy search in view |
| `n` / `N` | Next / previous search hit |
| `.` | Cycle date granularity |
| `p` | Toggle preview |
| `:` | Ad-hoc RQL |
| `,` / `Space ,` | Open config at this view |
| `S` | Save on-screen view |
| `e` | Open in editor |
| `r` | Refresh (and reload config) |
| `[` `]` `ctrl-o` `ctrl-i` | History back / forward (Home, browse, notes) |
| `[d` `]d` | Previous / next daily note (in a daily note; creates if missing) |
| `?` | Help |
| `esc` / `backspace` | Clear selection, then close overlay / unwind focus / previous screen, or Home at the start of history |
| `ctrl+c` | Quit (always, even while a request is pending) |

Focus follows the panel. The focused panel has a highlighted border.
Help and the status line show keys for that panel. In-panel movement is
unchanged (`hjkl` in a board still moves columns and rows). In-panel
scrolling is `ctrl-d` / `ctrl-u` only.

### Multi-select

Browse panes (list, board, date, including trait query rows) keep a
per-pane selection keyed by object id (row id for traits). It survives
cursor movement and `/` search. It is cleared when the pane's source
changes, when you navigate away in history, and after a mutation
applies. Bound child panes still follow the driver's **cursor**, not
the multi-selection. `{{selected}}` is unchanged.

Selected rows show a `┃` gutter marker (accent), distinct from the
cursor `▸`. The panel header adds `· N selected`. The footer switches
to selection keys while a selection is active.

Mutations apply to the selection when it is non-empty, otherwise to the
cursor row:

- `s` offers only fields common to every selected object's type (from
  `/v1/schema`). If none are common, the status line says so. The value
  widget is shared. Shared `set` / `delete` / `reclassify` values use
  one Raven bulk invoke (`references` + `confirm`). `unset` has no bulk
  form. Trait `update` on trait ids uses `trait_ids` as before.
- `x` on a multi-selection sets every trait to the same target, derived
  from the **first** selected item: a bool becomes all true or all
  false (the first item's toggled value); a two-value enum becomes the
  other value of the first item's current value; larger enums open the
  picker once and apply that choice to all.
- `H`/`L` move every selected board card one column relative to its
  own column. Cards that share a destination value use one bulk `set`;
  mixed columns and `unset` (empty column) run concurrently.
- `Space a` add trait, set field, move, reclassify, and delete apply to the set.
  Capture and view `create` actions stay single-target. Multi-move uses
  Raven bulk (`object_ids`) when the destination is a directory ending
  in `/`; otherwise each id is moved concurrently to `dest/` + its last
  path segment.

Before any multi-object mutation Perch shows one confirmation
(`set status → done on 5 objects`). Destructive and multi-file ops reuse
the existing dry-run preview, aggregated across items with totals.
Applies use Raven bulk where it exists; everything else is a bounded
worker pool (8 concurrent `/v1/invoke` calls) and one aggregated
result. Partial failure is `4/5 applied, 1 failed` on the status line;
failed ids are listed in the result modal. After apply, affected panes
refresh once, the selection clears, and the cursor stays on the same
object (or the nearest neighbor if that row left the view).

## Editor

`GET /v1/session` supplies `vault_path`, `editor`, and `editor_mode`
(`auto`, `terminal`, or `gui`), matching `rvn open`.

- `terminal`: suspend the TUI, run the editor in the foreground, refresh on return.
- `gui`: spawn the editor detached and keep the TUI running.
- `auto`: same heuristic as `rvn open` (vim/nvim/helix/nano/emacs/… in the
  foreground; `code`, `quill`, and other GUI commands in the background).

Line jumps use editor-specific arguments: vim-family `+N`, Helix `path:line`,
VS Code `-g path:line`. quill (`quill path:line`, GUI, no suspend) is treated
as a GUI editor, so `auto` does not suspend the TUI.

If `editor` is empty, or the server has no `/v1/session` (older `rvn`),
Perch falls back to `$VISUAL`, then `$EDITOR`.

## Architecture

```
perch  →  HTTP 127.0.0.1  →  rvn api  →  commandexec.Invoker
```

Endpoints used: `GET /v1/health`, `GET /v1/session` (including `daily` and
`revision`), `GET /v1/revision`, `GET /v1/schema`, `POST /v1/invoke` with
`query` (and `inputs` for saved-query args), `query_saved_list`,
`query_saved_set`, `objects`, `read`, `search`, `date`, `daily`, `backlinks`,
and mutations (`set`, `unset`, `update`, `new`, `add`, `delete`, `move`,
`reclassify`, `schema_*`). Action `inputs` with `schema = "trait:…"` /
`schema = "field:<type>.<field>"` and the `s` set-field widgets are driven
only by `GET /v1/schema` (`FieldSchema` / `TraitSchema`); Perch does not
hardcode vault field, type, or trait names. `r` refresh re-fetches schema.

Query, `read`, and `objects` rows are cached in memory. The notes picker is
backed by paginated `objects` loaded in the background. Older `rvn` without
`objects` falls back to per-type query prefetch.

The first view query (or the first `objects` page on Home) lets Raven
check the vault for changes. Subsequent views, picker pages, and vault
stats use `no-refresh` to read the index maintained by the API's file
watcher. Switching views still runs the query. If a file change hasn't
shown up, press `r` to repeat the initial check and reload visible panels.
Perch also repeats the check when the index generation changes.

Daily notes use Raven's
`date` hub, then `daily` to create a missing note. The picker anchors
"today" on `session.daily.today_id` when present. Perch never guesses a
type or directory. After an applied mutation it refetches visible panes
and any open note, keeping cursor by object id (or the nearest neighbor
if that object left the view).

Live refresh polls `GET /v1/revision` for `{generation, counter}`. A new
generation drops the in-memory cache and refetches schema plus every visible
panel. A higher counter refetches visible panels and any open note, debounced,
keeping cursor, selection, and scroll by object id. Bound panels re-resolve
`{{selected}}` after that refetch. Poll and refresh failures show a short
status-line mark and back off; they do not take over the footer.

The note view renders Markdown, shows frontmatter as a header, and cycles
wiki links from `read --json` `data.links` using UTF-8 byte offsets. Perch
does not parse `[[links]]` itself. Enter follows a resolved `object_id`.
A backlinks pane lists `data.backlinks` with source labels, context
snippets, and a live preview of the selected source around the
referencing line.

## Raven API gaps

1. **`open` is not allowlisted.** Perch launches the editor itself using
   session `editor` / `editor_mode` and `vault_path` + `data.path`.
2. **Query sort.** There is no `sort:` in RQL yet. Perch sorts
   client-side from the view `sort` field.

Closed by Raven PR 344 (consumed here): `update` is create-or-replace
(`ref`, `trait`, optional `value`; bulk `trait_ids` + `confirm`). Perch's
Space a add-trait, `x`/`s` on trait rows, and the todos done/due examples
all use `update`. `TRAIT_EXISTS` (`details.existing_trait_ids`) and
`INVALID_LINE` (`details.reason`) surface as status messages. Needs Raven
0.3.0.

Closed by Raven PR 354 (consumed here): `query` `project`, for columns from
related rows. Needs Raven 0.3.0.

Closed by Raven PR 308 (consumed here): `GET /v1/session` `daily`, `query`
`inputs` for saved-query args, and the paginated `objects` corpus.
`Space d` / `[d` / `]d` invoke `daily` when the note is missing.

Closed by Raven PR 312 (consumed here): `GET /v1/revision` and
`session.revision`. Perch will not start against an `rvn api` that omits them.

## Develop

```bash
make test
make vet
make build
```

License: MIT, matching Raven.
