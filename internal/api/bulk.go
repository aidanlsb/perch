package api

import (
	"context"
	"encoding/json"
	"strings"
)

// BulkRow is one item in a Raven bulk preview or apply payload.
// Preview rows use action/details/changes; apply rows use status/reason.
type BulkRow struct {
	ID            string            `json:"id"`
	Status        string            `json:"status,omitempty"`
	Action        string            `json:"action,omitempty"`
	Reason        string            `json:"reason,omitempty"`
	Details       string            `json:"details,omitempty"`
	Changes       map[string]string `json:"changes,omitempty"`
	ObjectID      string            `json:"object_id,omitempty"`
	OldType       string            `json:"old_type,omitempty"`
	NewType       string            `json:"new_type,omitempty"`
	DroppedFields []string          `json:"dropped_fields,omitempty"`
	NeedsConfirm  bool              `json:"needs_confirm,omitempty"`
}

// BulkResult is a Raven bulk preview or apply payload (set/delete/move/reclassify).
// Preview payloads send skipped as an array; apply payloads send skipped as a count.
type BulkResult struct {
	Preview      bool              `json:"preview"`
	OK           bool              `json:"ok"`
	Action       string            `json:"action"`
	Items        []BulkRow         `json:"items"`
	Skipped      []BulkRow         `json:"-"`
	Total        int               `json:"total"`
	SkippedCount int               `json:"-"`
	Errors       int               `json:"errors"`
	Modified     int               `json:"modified"`
	Deleted      int               `json:"deleted"`
	Moved        int               `json:"moved"`
	Reclassified int               `json:"reclassified"`
	Behavior     string            `json:"behavior,omitempty"`
	Destination  string            `json:"destination,omitempty"`
	NewType      string            `json:"new_type,omitempty"`
	Fields       map[string]string `json:"fields,omitempty"`
}

// UnmarshalJSON accepts preview skipped=[] and apply skipped=int.
func (b *BulkResult) UnmarshalJSON(data []byte) error {
	type alias BulkResult
	aux := struct {
		Skipped json.RawMessage `json:"skipped"`
		*alias
	}{alias: (*alias)(b)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.Skipped) == 0 || string(aux.Skipped) == "null" {
		return nil
	}
	var n int
	if json.Unmarshal(aux.Skipped, &n) == nil {
		b.SkippedCount = n
		return nil
	}
	var rows []BulkRow
	if err := json.Unmarshal(aux.Skipped, &rows); err != nil {
		return err
	}
	b.Skipped = rows
	b.SkippedCount = len(rows)
	return nil
}

// Failed returns apply-row items whose status is not a success.
func (b BulkResult) Failed() []BulkRow {
	var out []BulkRow
	for _, it := range b.Items {
		switch strings.ToLower(strings.TrimSpace(it.Status)) {
		case "", "ok", "modified", "deleted", "moved", "reclassified", "updated":
			continue
		default:
			out = append(out, it)
		}
	}
	return out
}

// AppliedCount is successful apply rows, or preview item count.
func (b BulkResult) AppliedCount() int {
	if b.Preview {
		return len(b.Items)
	}
	n := 0
	for _, it := range b.Items {
		switch strings.ToLower(strings.TrimSpace(it.Status)) {
		case "error", "skipped", "failed":
			continue
		default:
			n++
		}
	}
	return n
}

// SetFieldsBulk invokes `set` with references. confirm=false is a preview.
func (c *Client) SetFieldsBulk(ctx context.Context, refs []string, fields map[string]any, confirm bool) (*BulkResult, error) {
	var out BulkResult
	err := c.invokeDecode(ctx, "set", map[string]any{
		"references":  refs,
		"fields-json": fields,
		"confirm":     confirm,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteObjectsBulk invokes `delete` with references. confirm=false is a preview.
func (c *Client) DeleteObjectsBulk(ctx context.Context, refs []string, confirm bool) (*BulkResult, error) {
	var out BulkResult
	err := c.invokeDecode(ctx, "delete", map[string]any{
		"references": refs,
		"confirm":    confirm,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// MoveObjectsBulk invokes `move` with object_ids. destDir must be a directory
// ending in `/` as Raven requires. confirm=false is a preview.
func (c *Client) MoveObjectsBulk(ctx context.Context, objectIDs []string, destDir string, confirm bool) (*BulkResult, error) {
	var out BulkResult
	err := c.invokeDecode(ctx, "move", map[string]any{
		"object_ids":  objectIDs,
		"destination": destDir,
		"update-refs": true,
		"confirm":     confirm,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ReclassifyObjectsBulk invokes `reclassify` with references. confirm=false is a preview.
func (c *Client) ReclassifyObjectsBulk(ctx context.Context, refs []string, newType string, fields map[string]any, force, confirm bool) (*BulkResult, error) {
	args := map[string]any{
		"references":  refs,
		"new-type":    newType,
		"update-refs": true,
		"force":       force,
		"confirm":     confirm,
	}
	if len(fields) > 0 {
		args["fields-json"] = fields
	}
	var out BulkResult
	if err := c.invokeDecode(ctx, "reclassify", args, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
