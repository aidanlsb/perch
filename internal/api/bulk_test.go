package api

import (
	"encoding/json"
	"testing"
)

func TestBulkResultDecodesPreviewAndApplySkipped(t *testing.T) {
	var preview BulkResult
	if err := json.Unmarshal([]byte(`{
		"preview": true, "action": "set", "total": 2,
		"items": [{"id": "a", "action": "set"}],
		"skipped": [{"id": "b", "status": "skipped", "reason": "not found"}]
	}`), &preview); err != nil {
		t.Fatal(err)
	}
	if !preview.Preview || preview.SkippedCount != 1 || preview.Skipped[0].ID != "b" {
		t.Fatalf("%+v", preview)
	}

	var apply BulkResult
	if err := json.Unmarshal([]byte(`{
		"ok": true, "action": "set", "total": 2, "modified": 1, "errors": 1, "skipped": 0,
		"items": [
			{"id": "a", "status": "modified"},
			{"id": "b", "status": "error", "reason": "nope"}
		]
	}`), &apply); err != nil {
		t.Fatal(err)
	}
	if apply.Preview || apply.SkippedCount != 0 || apply.Modified != 1 {
		t.Fatalf("%+v", apply)
	}
	failed := apply.Failed()
	if len(failed) != 1 || failed[0].ID != "b" {
		t.Fatalf("failed %+v", failed)
	}
	if apply.AppliedCount() != 1 {
		t.Fatalf("applied %d", apply.AppliedCount())
	}
}
