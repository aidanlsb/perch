package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aidanlsb/perch/internal/config"
)

const configUsage = `perch config path|check

  path    Print the resolved config file path
  check   Validate the file. Errors include line numbers.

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
		vals:  []string{"config"},
	})
	jsonOut := p.Bool["json"]
	if err != nil {
		return writeErr(stdout, stderr, jsonOut, err)
	}
	if p.Bool["help"] || len(p.Pos) == 0 {
		if jsonOut && len(p.Pos) == 0 && !p.Bool["help"] {
			return writeErr(stdout, stderr, true, fail(CodeInvalidArgs, "usage: perch config path|check"))
		}
		fmt.Fprint(stderr, configUsage)
		return nil
	}
	path := resolveConfig(p)
	sub, rest := p.Pos[0], p.Pos[1:]
	if len(rest) > 0 {
		return writeErr(stdout, stderr, jsonOut, fail(CodeInvalidArgs, "unexpected argument "+rest[0]))
	}
	switch sub {
	case "path":
		_, err := os.Stat(path)
		exists := err == nil
		human := path
		if !exists {
			human = path + " (missing)"
		}
		return writeOK(stdout, jsonOut, map[string]any{"path": path, "exists": exists}, human)
	case "check":
		return configCheck(path, stdout, stderr, jsonOut)
	default:
		return writeErr(stdout, stderr, jsonOut, fail(CodeCommandNotFound, "unknown config command "+sub))
	}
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
