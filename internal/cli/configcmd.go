package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aidanlsb/perch/internal/config"
)

const configUsage = `perch config path|check|pin|unpin|after-create

  path                 Print the resolved config file path
  check                Validate the file. Errors include line numbers.
  pin <key>=<type>     Write a [create.keys] Space n shortcut
  unpin <key>          Remove a [create.keys] pin
  after-create mode    Global after_create (select, open, edit)

check does not talk to a vault. It reuses the same structural validator
as load (kinds, group_by, layout trees, unknown view references, view
actions, input schema/kind syntax, {{input.<name>}} names). Invoke command
names are checked against the known rvn api surface. Bound schema
elements are existence-checked later against GET /v1/schema (TUI load
and refresh). Collisions with essential nav keys (j/k/q/esc/Space/enter/tab/v/?)
are errors; other built-in keys (s/x/c/H/L/…) warn and are overridden
for that view.
`

func runConfig(args []string, stdout, stderr io.Writer) error {
	p, err := parseArgs(args, argSpec{
		bools: []string{"json", "help", "h"},
		vals:  []string{"config", "type", "key"},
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
		return configCheck(path, stdout, stderr, jsonOut)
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

func configCheck(path string, stdout, stderr io.Writer, jsonOut bool) error {
	_, statErr := os.Stat(path)
	exists := statErr == nil
	issues := config.Check(path)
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
		line := loc + ": " + strings.TrimSpace(is.Message)
		if is.Level == config.IssueWarning {
			item["level"] = config.IssueWarning
			warns = append(warns, item)
			warnLines = append(warnLines, loc+": warning: "+strings.TrimSpace(is.Message))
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

func resolveConfig(p parsedArgs) string {
	if path := configPath(p); path != "" {
		return path
	}
	if v := strings.TrimSpace(os.Getenv("PERCH_CONFIG")); v != "" {
		return v
	}
	return config.DefaultPath()
}
