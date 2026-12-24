---
name: perch
description: "Manage Perch views, panel layouts, and per-view actions through the perch CLI. Use when listing, adding, showing, or removing views/layouts, adding or removing [[views.name.actions]] hotkeys, pinning [create.keys], setting after_create, validating config.toml, opening a named view, layout, saved query, type, or Home (`perch <target>`), or wiring {{selected}} bindings. Do not assume a vault schema. Never hand-edit TOML."
version: 2
---

# Perch

Perch is a TUI for Raven. Markdown stays the source of truth. Every read
and mutation goes through `rvn api`. Perch never writes vault files
itself; `set` / `unset` / `new` / `daily` / `schema_*` and the rest go
through `POST /v1/invoke`.

Use this skill whenever the user wants Perch views, layouts, or per-view
actions created, listed, changed, validated, or opened. Drive every
config write through the CLI (`views`, `layouts`, `config pin` /
`after-create`, `views action add/rm`). Never hand-edit TOML. Do not
operate the TUI.

## Operating rules

- Use `perch` with `--json` for deterministic output. Flags may appear anywhere.
- The envelope is Raven's: `{ "ok": true, "data": ... }` or
  `{ "ok": false, "error": { "code": "...", "message": "..." } }` with a
  nonzero exit. `error.details` may add line numbers or names.
- Prefer `perch views` / `perch layouts` / `perch config` over rewriting
  `~/.config/perch/config.toml` or driving the TUI. Per-view actions go
  through `perch views action add|rm --json`. Pins are
  `perch config pin t=todo --json`. Then `perch config check --json`.
- `perch config check --json` is structural. Invoke names use the snapshot
  catalog unless you pass `--url` (live `GET /v1/commands`, snapshot on
  fetch failure) or `--vault` (live schema Validate + ValidateCommands).
- Do not assume a vault schema. Type, query, field, and trait names in
  examples (`item`, `task`, `state`, `when`, `todo`) are not reserved.
  Discover names with `rvn schema --json` or `rvn query` if the user has
  not given them.
- The TUI type picker (`Space t`) lists every schema type as a plain list
  except names in `[ui] omit_types` (empty by default). `[ui]` also sets
  `density` (`compact` or `comfortable`), poll timing (`poll_interval`
  default 1s), and an optional `theme` palette. Unset keys keep the
  defaults in `examples/config.toml`. Do not invent
  board or date views from the schema. kind is required on every view
  and inline type/query panel. Only views the user (or you, via the CLI)
  declare exist. List, board, and date work over both a type and a saved
  query. Query views that need a schema must set `type`.
- Writes are temp-file + rename. The existing validator runs before replace.
  Invalid config is not written.

## TUI navigation

Prefer the CLI. There is no sidebar. `--ascii` / `PERCH_ASCII=1` /
`ascii = true` in config force ASCII chrome. If the user is already in the TUI,
navigation keys use `Space` as a leader: `Space h` Home, `Space t` types, `Space d`
daily, `Space q` saved queries, `Space v` views/layouts, `Space f` notes
(`ctrl-p` stays), `Space s` full-text search, `Space a` actions
(view actions, then add trait / set field / move / delete / trash),
`Space n` new object (pinned `[create.keys]`, `n` type picker),
`Space S` schema (add/rename/remove type, field, trait; `x`/`d`/`t` remove),
`Space q` then `x` removes a saved query,
`Space Space` the navigation menu. `,` / `Space ,` opens config at the
current view. Bare `t` `d` `f` `c` do nothing in normal mode (on Home,
`d`/`f`/`s`/`a` are shortcuts; `Space n` is create, `Space S` is schema). Bare `v` toggles multi-select (`V`
range-select, `ctrl-a` select all visible); `Space v` is still the views
picker. Bare
`s` sets a field or trait, `x` toggles a trait,
`H`/`L` move a board card. `?` help, the footer, and key dispatch share
one binding table; help wraps and uses the full terminal width. Config `[[views.*.actions]]` keys override
those builtins in that view only (`a` and `s` are reserved). A `create` action binds that view's
create key; with none, there is no create key (`Space n` still works).
Pinned types are `[create.keys]` (e.g. `t = "todo"` → `Space n t`).
`Space n` always opens the which-key group, even with no pins (`Space n n` is the picker).
`new` uses the type's declared `default_template` when the schema binds one
(no picking among `templates`).
`after_create` is `select` (default), `open`, or `edit`. With a non-empty selection those
mutations (and `Space a` add trait / set field / move / reclassify / delete, and
invoke actions) apply to every selected row after one confirmation;
create and `open` actions stay single-target (cursor row). After delete, `u`
restores the last trashed object (Raven `restore`, confirm). `Space a t` lists
trash. `x` on several traits uses the first item's toggled
value (bool: all true or all false; two-value enum: the other value;
larger enums: one picker). Bare `q` quits from browse, Home, and note
(`Space q` is still saved queries). `ctrl+c` always quits, even while a
request is pending. `esc` /
`backspace` unwind local focus then pop Home/browse/note history; `esc`
clears an active selection before search, preview, zoom, or history. Panel motions (`ctrl-h/j/k/l`, `ctrl-w` plus a
direction, tab) move among main panels. In-panel scrolling is `ctrl-d` /
`ctrl-u` only. Field widgets follow `GET /v1/schema` only; do not assume
vault field, type, or trait names.

## Views

A view has **type** (a schema type name) and/or **query** (a Raven
saved query name), plus one presentation: **list**, **board** (grouped by an
enum or ref field), or **date** (grouped by a date/datetime field). `kind`
is required. Query is the source when set; type names the schema for
columns and grouping. Query views that need a schema must set `--type`
(do not parse `type:` from a saved-query body). Inline
RQL is not allowed on a view except as `open.query` on an action. Optional `inputs` are sent with saved-query
`query` calls. At least one of `--type` or `--query` is required; both is
allowed. `--source` is rejected.

```bash
perch views list --json
perch views show projects --json
perch views add projects --type item --present kind=board,group_by=state,fields=state,when --json
perch views add tasks --type task --inputs item='{{selected}}' --present kind=list --json
perch views add inbox --query inbox --type item --present kind=list --json
perch views add todos --query open-todos --after-create select --json
perch views rm projects --json
perch views rm projects --force --json
perch views after-create todos open --json
```

`--present` is `kind=board,group_by=state,fields=title,state,hide=id`. It
may include `sort=when desc` and `limit=N`. `--layout` was renamed to
`--present`. Commas inside `fields` and `hide` belong to the list.
`--present` is an inline spec, not a layout name.

`fields` is the full column list, in order. `hide` drops names from that
list, or from the source default when `fields` is unset. Reserved column
names (not vault fields): `title`/`content`, `id`, `type`, `trait`,
`value`, `path`, `line`, `source`. Vault field names are extra columns.
Unknown empty or invalid names fail `config check`. Against a live schema,
names that are neither reserved nor a field the source can return are
warnings. Layout panels inherit `fields` and `hide` from the view.

`--project` adds columns from related rows. It takes the same JSON object as
`rvn query --project` and needs Raven 0.3.0:

```bash
perch views add todos --query open-todos --present 'kind=list,fields=content,due,sort=due' \
  --project '{"due":{"query":"trait:due at($t)","select":"value"}}' --json
```

The saved query must name its row after the root (`trait:todo as $t ...`), and
every projection must use that name. For a `--type` view the name is `$row`.
Projected names work in `fields`, `hide`, `sort`, and `group_by`; they cannot be
reserved column names. They are read-only, so board cards grouped by one do not
move. Inline layout panels take `project` through `--from`.

`views rm` of a view a layout still names is `CONFIRMATION_REQUIRED`. Pass
`--force` to drop those panels (and any layout left with no leaves).

## Layouts

A layout is a nested split of panels. Each leaf is a named `view`, or a
`type` / `query` inline (optional `inputs`, `kind`/`group_by`/`fields`/`hide`,
`sort`, `limit`, and `id`/`name` for `bind`). `split` is `row` (side by side) or `col`
(stacked). `weight` is relative split size (default 1). A `view=` panel
may override present keys from the named view. `bind` names the panel whose selection fills `{{selected}}` in
that panel. List, board, and date work over both a type and a saved
query. A view opens on its own as a one-panel layout; do not add a
`[layouts.*]` table just so the user can look at a `[views.*]`.

`sort` is `"field"` or `"field desc"`. `[ui] limit` is the query page
size (0 or omitted = 500). A view or panel may set `limit` to override.
`ctrl-f` loads the next page.

```bash
perch layouts list --json
perch layouts show workspace --json
perch layouts add workspace --split row --panel view=projects --panel view=tasks,bind=projects --json
perch layouts add direct --split row --panel type=item,id=projects,kind=board,group_by=state --panel query=inbox,bind=projects,kind=list --json
perch layouts add nested --from 'split = "row"
panels = [ { view = "projects" }, { split = "col", panels = [ { view = "tasks", bind = "projects" } ] } ]' --json
perch layouts rm workspace --json
```

`--from` is a TOML or JSON snippet, a file path, or `-` for stdin. Nested
splits belong in `--from`.

## Bindings and `{{selected}}`

`{{selected}}` in a view's `inputs` or `filter` is filled from another panel's
current selection. The bound panel names that driver in `bind`. For trait,
section, and link rows this is the containing file object, not the row id.

```bash
perch views add tasks --type task --inputs item='{{selected}}' --present kind=list --json
perch layouts add workspace --split row --panel view=projects --panel view=tasks,bind=projects --json
```

Bound panels update as the driving selection moves. Enter in the driving panel
moves focus to the bound panel. Do not invent a bind target the layout does
not name.

## View actions

Perch does not know any vault's types, traits, or fields. Custom workflows
are `[[views.<name>.actions]]` on a view, written only through
`perch views action add|rm`. Layout panels inherit from that view. Each
action has `key`, `label`, and exactly one of `invoke`, `open`, or
`create`. No shell. Pins and global `after_create` go through
`perch config pin|unpin` and `perch config after-create`.

```bash
perch config after-create select --json
perch config pin t=todo --json
perch config pin p=project --json

perch views action add todos --key d --label done --invoke update \
  --args trait=todo,value=done --after exit --json
perch views action add todos --key D --label due --invoke update \
  --args trait=due,value='{{input.date}}' \
  --input name=date,schema=trait:due,prompt=Due date --json
perch views action add projects --key n --label 'new todo' --create type=todo \
  --fields project='{{id}}' --json
perch views action add projects --key o --label open --invoke set \
  --args state=open --json
perch views action add projects --key t --label 'open todos' \
  --open 'query=trait:todo refs:{{id}}' --json
perch views action rm todos --key d --json
```

- `invoke` is a `POST /v1/invoke` command (`update`, `set`, `unset`,
  `delete`, …). Missing identity args are filled from the
  row: `update` gets `ref`, `set`/`unset`/`delete`/`reclassify`
  get `reference`, `move` gets `source`. Extra `set` keys
  become `fields-json`. Trait writes are create-or-replace `update`
  (`ref`, `trait`, optional `value`); several trait ids use one bulk
  call (`trait_ids`, `trait`, `value`, `confirm`). Multi-select `set` /
  `delete` / `reclassify` use Raven bulk (`references` + `confirm`);
  `move` uses `object_ids` when the destination is a directory ending
  in `/`. `unset` and mixed board `H`/`L` targets have no bulk form and
  run concurrently. Needs Raven 0.3.0.
  `TRAIT_EXISTS` and `INVALID_LINE` are status errors.
- `create = { type, fields }` opens the create form with templated
  prefills. It binds only the declared key. `Space n` is still available.
- `open.query` is inline RQL (the one exception to "no RQL in config").
  `open.view` opens a named view as a new history pane.
- Templates substitute values only: `{{id}}`, `{{path}}`, `{{line}}`,
  `{{type}}`, `{{value}}`, `{{fields.<name>}}`, `{{input.<name>}}`.
  Unknown names fail `config check`.
- Collect user input with `inputs = [ { name, schema | kind, … } ]`.
  Exactly one of `schema` (`trait:<name>` or `field:<type>.<field>`) or
  `kind` (`text`, `date`, `choice` with `options`, `ref` with `query`).
  Never infer a binding from arg names. The widget follows the schema
  type: date/datetime picker, enum list, bool yes/no, ref picker,
  number, text. Valueless traits skip the input. `required`/`default`
  come from the schema; an input `default` overrides. Values are
  validated before invoke. Collect once, apply to every selected row;
  Esc cancels. `perch config check` validates syntax and template
  names, not vault existence (the TUI warns on schema load / `r`
  refresh).
- `confirm` defaults to false. Destructive commands still dry-run then
  confirm. Multi-select invoke: Raven bulk when the command has a bulk
  form, otherwise a bounded worker pool; one confirmation, partial
  failures reported, one refresh, cursor kept. `open` uses the cursor.
- `after` is `refresh` (default), `exit` (quit after success; a triage
  loop is `perch todos` then `d`), or `none`.
- Reserved keys (`j`/`k`/`q`/`esc`/`Space`/`enter`/`tab`/`v`/`?`/`a`/`s`/…) are
  errors (`a`/`s` are Space a add-trait and set-field). Overriding `x`/`n`/`H`/`L`/… warns. `Space a` lists this
  view's actions first, then add trait / set field / move / delete / trash.
  Create is `Space n`. Schema is `Space S` (add/rename/remove). `Space q` then `x` removes a saved query.

Discover real command names with `rvn api` / `GET /v1/commands`. Do not
invent trait or field names. After CLI writes, `perch config check
--json`. `valid` is true when only warnings remain (`data.warnings`).

## Config

```bash
perch config path --json
perch config check --json
perch config check --url http://127.0.0.1:7438 --json
perch config check --vault --url http://127.0.0.1:7438 --token "$RAVEN_API_TOKEN" --no-start --json
perch config pin t=todo --json
perch config unpin t --json
perch config after-create select --json
```

Default path is `~/.config/perch/config.toml` (`--config` or `PERCH_CONFIG`
override). `check` prints `path:line: message` and, with `--json`, the same
list in `error.details.errors` (warnings in `data.warnings`). It validates
kinds, `group_by`, layout trees, unknown view references, view actions
(keys, templates, invoke vs open, known command names), and `fields`/`hide`
entries (empty or invalid names; reserved column names are always valid).
Without `--url`/`--vault` it does not call Raven. `--url` types invoke
names against `GET /v1/commands` (snapshot fallback). `--vault` also runs
live schema Validate and ValidateCommands.

After writes, run `perch config check --json`. If it fails, fix through the
CLI; never patch the TOML.

## Open

Bare `perch` launches the TUI on the first `[layouts.*]` in config file
order, with Home underneath in history. With no layouts, the first
`[views.*]` as a one-panel layout. With neither, Home. `Space v` (and
`Space l`) and Home list both so either can be opened with enter.

`perch <target>` and `perch open <target>` open a named target. Resolution
order: `home`, a `[views.<target>]` view, a `[layouts.<target>]` layout, a
saved query from `/v1/schema`, then a schema type. Views win if a layout
shares the name. Subcommands (`views`, `layouts`, `config`, `open`,
`skill`) win over a target of the same name. Saved queries accept trailing
`key=value` or positional args; missing args open a prompt. Home sits
under the opened screen so `esc` / `backspace` / `[` land there. Unknown
targets are `NOT_FOUND` before the TUI starts.

```bash
perch home --json
perch todos --json
perch open projects --json
perch person --json
```

`--json` on `open` / a bare target only affects launch errors. A successful
open is the TUI.

## Editor

The TUI opens files with the session `editor` / `editor_mode` from
`GET /v1/session` (`$VISUAL`, then `$EDITOR` if empty). `terminal` suspends
the TUI; `gui` does not; `auto` uses the same heuristic as `rvn open`.

Line jumps are editor-specific. quill (`quill path:line`, GUI, no suspend)
is not a terminal editor, so `auto` does not suspend the TUI.

## Error codes

| Code | When |
| --- | --- |
| `INVALID_ARGS` | Bad flags or extra arguments |
| `MISSING_ARGUMENT` | Required name or `--type` / `--query` / `--panel` missing |
| `NOT_FOUND` | Unknown view, layout, saved query, type, or `open` target |
| `DUPLICATE_NAME` | `add` when the name already exists |
| `VALIDATION_FAILED` | Config fails the loader (kinds, `group_by`, layout trees) |
| `FILE_READ_ERROR` | Config or `--from` file could not be read |
| `FILE_WRITE_ERROR` | Atomic write failed |
| `CONFIRMATION_REQUIRED` | `views rm` while a layout still references the view; pass `--force` |
| `COMMAND_NOT_FOUND` | Unknown subcommand |
| `INVALID_INPUT` | Bad `--present`, `--inputs`, `--panel`, `--open`, `--create`, `--input`, `--from`, or `--scope` |
| `INVALID_JSON` | `--from` JSON did not parse |
| `SKILL_NOT_FOUND` | Unknown shipped skill name |
| `SKILL_NOT_INSTALLED` | `skill remove` of a skill that is not installed |
| `SKILL_PATH_UNRESOLVED` | Install root could not be resolved; pass `--dest` |

## This skill

Perch ships this file. Install it the same way Raven installs skills:

```bash
perch skill list --json
perch skill install --confirm --json
perch skill install perch --scope project --confirm --json
perch skill remove perch --confirm --json
perch skill doctor --json
```

`perch skills` is an alias. Preview is the default (`ok: true` with
`needs_confirm: true`). Agents cannot answer a y/N prompt; Perch never asks
for one. Pass `--confirm --json` to apply.

User scope writes `~/.agents/skills/perch`. Project scope writes
`.agents/skills/perch`. `--dest` overrides the root. A receipt
(`.perch-skill-receipt.json`) marks Perch-managed files. Directories without
that receipt are left alone.

## Typical flow

1. `perch config path --json` and `perch config check --json`.
2. Discover real type/query/field/trait names with Raven if the user did not give them.
   Do not reuse example names from this skill unless they exist in the vault.
3. `perch views add … --json` and `perch layouts add … --json`.
4. If the user wants per-view hotkeys, `perch views action add … --json`.
   Pins: `perch config pin t=todo --json`. Then `perch config check --json`.
5. `perch <target>` (or `perch open <target>`) only if the user wants the TUI.

## Safety

- Do not `sed`, `awk`, or overwrite `config.toml`. Never hand-edit TOML.
  Use `perch views`, `perch layouts`, `perch views action`, and `perch config`.
- Do not write to the Raven vault from Perch.
- Do not assume `type:section` or any other type exists. Types are hidden
  from pickers only when `[ui] omit_types` lists them (empty by default).
- Do not create board or date views unless the user named a `group_by` field
  that is actually an enum/ref (board) or date/datetime (date).
