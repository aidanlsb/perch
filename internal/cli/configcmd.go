package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/aidanlsb/perch/internal/api"
	"github.com/aidanlsb/perch/internal/config"
	"github.com/aidanlsb/perch/internal/proc"
)

const configUsage = `perch config path|check|pin|unpin|after-create

  path                 Print the resolved config file path
  check                Validate the file. Errors include line numbers.
  pin <key>=<type>     Write a [create.keys] Space n shortcut
  unpin <key>          Remove a [create.keys] pin
  after-create mode    Global after_create (select, open, edit)

check flags:
  --url url            Type invoke names against GET /v1/commands
  --vault              Also run live schema Validate + ValidateCommands
  --token token        Bearer token
  --vault-path path    Vault path if check starts rvn api
  --rvn path           rvn binary
  --no-start           Never start rvn api; only connect

Without --url/--vault, invoke names are checked against the snapshot
catalog. --url uses the live GET /v1/commands list and falls back to the
snapshot if the fetch fails. --vault connects like the TUI, then runs
File.Validate against GET /v1/schema and File.ValidateCommands against
the live command list (warnings). Bound schema elements that are only
existence-checked in the TUI are the --vault warnings.

Collisions with essential nav keys (j/k/q/esc/Space/enter/tab/v/?)
are errors; other built-in keys (s/x/c/H/L/…) warn and are overridden
for that view.
`

func runConfig(args []string, stdout, stderr io.Writer) error {
	p, err := parseArgs(args, argSpec{
		bools: []string{"json", "help", "h", "vault", "no-start"},
		vals:  []string{"config", "type", "key", "url", "token", "vault-path", "rvn"},
	})
	jsonOut := p.Bool["json"]
	if err != nil {
		return writeErr(stdout, stderr, jsonOut, err)
	}
	if p.Bool["help"] || len(p.Pos) == 0 {
		if jsonOut && len(p.Pos) == 0 && !p.Bool["help"] {
			return writeErr(stdout, stderr, true, fail(CodeInvalidArgs, "usage: perch config path|check|pin|unpin|after-create"))
		}
		fmt.Fprint(stderr, configUsage)
		return nil
	}
	path := resolveConfig(p)
	sub, rest := p.Pos[0], p.Pos[1:]
	switch sub {
	case "path":
		if len(rest) > 0 {
			return writeErr(stdout, stderr, jsonOut, fail(CodeInvalidArgs, "unexpected argument "+rest[0]))
		}
		_, err := os.Stat(path)
		exists := err == nil
		human := path
		if !exists {
			human = path + " (missing)"
		}
		return writeOK(stdout, jsonOut, map[string]any{"path": path, "exists": exists}, human)
	case "check":
		if len(rest) > 0 {
			return writeErr(stdout, stderr, jsonOut, fail(CodeInvalidArgs, "unexpected argument "+rest[0]))
		}
		return configCheck(path, p, stdout, stderr, jsonOut)
	case "pin":
		data, human, runErr := configPin(path, rest, p)
		if runErr != nil {
			return writeErr(stdout, stderr, jsonOut, runErr)
		}
		return writeOK(stdout, jsonOut, data, human)
	case "unpin":
		data, human, runErr := configUnpin(path, rest, p)
		if runErr != nil {
			return writeErr(stdout, stderr, jsonOut, runErr)
		}
		return writeOK(stdout, jsonOut, data, human)
	case "after-create", "after_create":
		data, human, runErr := configAfterCreate(path, rest)
		if runErr != nil {
			return writeErr(stdout, stderr, jsonOut, runErr)
		}
		return writeOK(stdout, jsonOut, data, human)
	default:
		return writeErr(stdout, stderr, jsonOut, fail(CodeCommandNotFound, "unknown config command "+sub))
	}
}

func configPin(path string, rest []string, p parsedArgs) (any, string, error) {
	key, typ, err := parsePinArgs(rest, p)
	if err != nil {
		return nil, "", err
	}
	if err := config.SetCreateKey(path, key, typ); err != nil {
		return nil, "", err
	}
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"key": key, "type": typ, "keys": f.CreateKeys()}, "pinned " + key + " = " + typ, nil
}

func configUnpin(path string, rest []string, p parsedArgs) (any, string, error) {
	key := strings.TrimSpace(p.Val["key"])
	switch len(rest) {
	case 0:
		if key == "" {
			return nil, "", fail(CodeMissingArgument, "unpin needs a key")
		}
	case 1:
		if key != "" && strings.TrimSpace(rest[0]) != key {
			return nil, "", fail(CodeInvalidArgs, "pass the key once (--key or a positional)")
		}
		if key == "" {
			key = strings.TrimSpace(rest[0])
		}
	default:
		return nil, "", fail(CodeInvalidArgs, "unexpected argument "+rest[1])
	}
	if err := config.RemoveCreateKey(path, key); err != nil {
		return nil, "", err
	}
	return map[string]any{"key": key, "removed": true}, "unpinned " + key, nil
}

func configAfterCreate(path string, rest []string) (any, string, error) {
	if len(rest) == 0 || strings.TrimSpace(rest[0]) == "" {
		return nil, "", fail(CodeMissingArgument, "usage: perch config after-create <select|open|edit>")
	}
	if len(rest) > 1 {
		return nil, "", fail(CodeInvalidArgs, "unexpected argument "+rest[1])
	}
	mode := strings.TrimSpace(rest[0])
	if err := config.SetAfterCreate(path, mode); err != nil {
		return nil, "", err
	}
	f, err := config.Load(path)
	if err != nil {
		return nil, "", err
	}
	got := f.AfterCreateMode()
	return map[string]any{"after_create": got}, "after_create " + got, nil
}

func parsePinArgs(rest []string, p parsedArgs) (key, typ string, err error) {
	key = strings.TrimSpace(p.Val["key"])
	typ = strings.TrimSpace(p.Val["type"])
	switch len(rest) {
	case 0:
	case 1:
		raw := strings.TrimSpace(rest[0])
		if k, v, ok := strings.Cut(raw, "="); ok {
			if key != "" && strings.TrimSpace(k) != key {
				return "", "", fail(CodeInvalidArgs, "pass the key once")
			}
			if typ != "" && strings.TrimSpace(v) != typ {
				return "", "", fail(CodeInvalidArgs, "pass the type once")
			}
			key = strings.TrimSpace(k)
			typ = strings.TrimSpace(v)
			break
		}
		if key == "" {
			key = raw
		} else if raw != key {
			return "", "", fail(CodeInvalidArgs, "pass the key once")
		}
	case 2:
		if key != "" && strings.TrimSpace(rest[0]) != key {
			return "", "", fail(CodeInvalidArgs, "pass the key once")
		}
		if typ != "" && strings.TrimSpace(rest[1]) != typ {
			return "", "", fail(CodeInvalidArgs, "pass the type once")
		}
		key = strings.TrimSpace(rest[0])
		typ = strings.TrimSpace(rest[1])
	default:
		return "", "", fail(CodeInvalidArgs, "unexpected argument "+rest[2])
	}
	if key == "" {
		return "", "", fail(CodeMissingArgument, "pin needs a key")
	}
	if typ == "" {
		return "", "", fail(CodeMissingArgument, "pin needs a type")
	}
	return key, typ, nil
}

func configCheck(path string, p parsedArgs, stdout, stderr io.Writer, jsonOut bool) error {
	_, statErr := os.Stat(path)
	exists := statErr == nil
	client, closer, liveWarns, liveErr := openCheckClient(p)
	if closer != nil {
		defer closer()
	}
	if liveErr != nil {
		return writeErr(stdout, stderr, jsonOut, liveErr)
	}
	known := config.KnownInvokeCommands
	catalog := "snapshot"
	if client != nil {
		ids, fetchErr := fetchCommandIDs(client)
		if fetchErr != nil {
			liveWarns = append(liveWarns, config.Issue{
				Level:   config.IssueWarning,
				Path:    path,
				Message: "GET /v1/commands failed; using snapshot catalog: " + fetchErr.Error(),
			})
		} else if len(ids) > 0 {
			known = config.CommandSet(ids)
			catalog = "live"
		} else {
			liveWarns = append(liveWarns, config.Issue{
				Level:   config.IssueWarning,
				Path:    path,
				Message: "GET /v1/commands returned no ids; using snapshot catalog",
			})
		}
	}
	issues := config.CheckKnown(path, known)
	issues = append(issues, liveWarns...)
	if p.Bool["vault"] {
		issues = append(issues, vaultValidate(path, client, known)...)
	}
	errs := make([]map[string]any, 0, len(issues))
	warns := make([]map[string]any, 0)
	var errLines, warnLines []string
	for _, is := range issues {
		item := map[string]any{"message": is.Message}
		if is.Line > 0 {
			item["line"] = is.Line
		}
		if is.Path != "" {
			item["path"] = is.Path
		}
		loc := path
		if is.Line > 0 {
			loc = fmt.Sprintf("%s:%d", path, is.Line)
		}
		msg := strings.TrimSpace(is.Message)
		line := loc + ": " + msg
		if is.Line == 0 && (strings.HasPrefix(msg, "perch config ") || strings.Contains(msg, path+":")) {
			line = msg
		}
		if is.Level == config.IssueWarning {
			item["level"] = config.IssueWarning
			warns = append(warns, item)
			warnLine := loc + ": warning: " + msg
			if is.Line == 0 && strings.HasPrefix(msg, "perch config ") {
				warnLine = "warning: " + msg
			}
			warnLines = append(warnLines, warnLine)
			continue
		}
		errs = append(errs, item)
		errLines = append(errLines, line)
	}
	data := map[string]any{
		"path":     path,
		"exists":   exists,
		"valid":    len(errs) == 0,
		"errors":   errs,
		"warnings": warns,
		"catalog":  catalog,
	}
	if len(errs) == 0 {
		human := "ok"
		if len(warns) > 0 {
			human = fmt.Sprintf("ok (%d warning(s))", len(warns))
			if !jsonOut {
				fmt.Fprintln(stderr, strings.Join(warnLines, "\n"))
			}
		}
		return writeOK(stdout, jsonOut, data, human)
	}
	msg := fmt.Sprintf("%d error(s)", len(errs))
	if !jsonOut {
		all := append(append([]string{}, errLines...), warnLines...)
		fmt.Fprintln(stderr, strings.Join(all, "\n"))
		return ErrReported
	}
	return writeErr(stdout, stderr, true, failDetails(CodeValidationFailed, msg, data))
}

func openCheckClient(p parsedArgs) (*api.Client, func(), []config.Issue, error) {
	wantVault := p.Bool["vault"]
	url := firstFlag(p.Val["url"], "")
	if url == "" && !wantVault {
		return nil, nil, nil, nil
	}
	if url != "" {
		if err := api.CheckLoopbackURL(url); err != nil {
			return nil, nil, nil, fail(CodeInvalidArgs, err.Error())
		}
	}
	token := firstFlag(p.Val["token"], envOr("PERCH_TOKEN", os.Getenv("RAVEN_API_TOKEN")))
	if !wantVault {
		if token == "" {
			token = strings.TrimSpace(os.Getenv("RAVEN_API_TOKEN"))
		}
		return api.NewClient(url, token), nil, nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	handle, err := proc.Connect(ctx, proc.Options{
		URL:       firstFlag(url, envOr("PERCH_URL", envOr("RAVEN_API_URL", ""))),
		Token:     token,
		VaultPath: firstFlag(p.Val["vault-path"], os.Getenv("PERCH_VAULT")),
		Rvn:       firstFlag(p.Val["rvn"], envOr("PERCH_RVN", "rvn")),
		NoStart:   p.Bool["no-start"],
	})
	if err != nil {
		return nil, nil, nil, err
	}
	client := api.NewClient(handle.URL, handle.Token)
	return client, func() { _ = handle.Close() }, nil, nil
}

func fetchCommandIDs(client *api.Client) ([]string, error) {
	if client == nil {
		return nil, fail(CodeInvalidArgs, "no rvn api client")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmds, err := client.Commands(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	if cmds != nil {
		for _, c := range cmds.Commands {
			if id := strings.TrimSpace(c.ID); id != "" {
				ids = append(ids, id)
			}
		}
	}
	return ids, nil
}

func vaultValidate(path string, client *api.Client, known map[string]struct{}) []config.Issue {
	if client == nil {
		return []config.Issue{{
			Level:   config.IssueWarning,
			Path:    path,
			Message: "--vault needs a reachable rvn api",
		}}
	}
	f, err := config.Load(path)
	if err != nil {
		return []config.Issue{{Path: path, Message: err.Error()}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	schema, err := client.Schema(ctx)
	if err != nil {
		return []config.Issue{{
			Path:    path,
			Message: "GET /v1/schema failed: " + err.Error(),
		}}
	}
	var issues []config.Issue
	if schema != nil {
		for _, msg := range f.Validate(*schema) {
			issues = append(issues, config.Issue{Level: config.IssueWarning, Path: path, Message: msg})
		}
	}
	for _, msg := range f.ValidateCommands(known) {
		issues = append(issues, config.Issue{Level: config.IssueWarning, Path: path, Message: msg})
	}
	return issues
}

func resolveConfig(p parsedArgs) string {
	if path := configPath(p); path != "" {
		return path
	}
	if v := strings.TrimSpace(os.Getenv("PERCH_CONFIG")); v != "" {
		return v
	}
	return config.DefaultPath()
}
