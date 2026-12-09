package api

import (
	"context"
	"strings"
)

const (
	TrashKindMarkdown = "markdown"
	TrashKindFile     = "file"
)

// TrashEntry is one file in the configured trash directory (`trash_list`).
type TrashEntry struct {
	Reference   string `json:"reference"`
	TrashPath   string `json:"trash_path"`
	RestorePath string `json:"restore_path"`
	Kind        string `json:"kind"`
}

// TrashListResult is the `trash_list` success payload.
type TrashListResult struct {
	Items            []TrashEntry `json:"items"`
	Total            int          `json:"total"`
	TrashDir         string       `json:"trash_dir"`
	DeletionBehavior string       `json:"deletion_behavior"`
}

// RestoreResult is the `restore` preview or applied payload.
type RestoreResult struct {
	Preview     bool   `json:"preview"`
	Reference   string `json:"reference"`
	TrashPath   string `json:"trash_path"`
	RestorePath string `json:"restore_path"`
	Kind        string `json:"kind"`
	Restored    string `json:"restored,omitempty"`
}

// TrashList invokes `trash_list`. Optional reference/kind filter as Raven defines them.
func (c *Client) TrashList(ctx context.Context, reference, kind string) (*TrashListResult, error) {
	args := map[string]any{}
	if s := strings.TrimSpace(reference); s != "" {
		args["reference"] = s
	}
	if s := strings.TrimSpace(kind); s != "" {
		args["kind"] = s
	}
	var out TrashListResult
	if err := c.invokeDecode(ctx, "trash_list", args, &out); err != nil {
		return nil, err
	}
	if out.Items == nil {
		out.Items = []TrashEntry{}
	}
	return &out, nil
}

// RestoreObject invokes `restore`. confirm=false is a preview; confirm=true applies.
func (c *Client) RestoreObject(ctx context.Context, reference string, confirm bool) (*RestoreResult, error) {
	var out RestoreResult
	err := c.invokeDecode(ctx, "restore", map[string]any{
		"reference": reference,
		"confirm":   confirm,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
