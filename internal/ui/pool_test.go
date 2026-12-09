package ui

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aidanlsb/perch/internal/api"
)

func TestPoolItemsPreservesOrder(t *testing.T) {
	ids := []string{"c", "a", "b", "d", "e"}
	var running atomic.Int32
	var max atomic.Int32
	items := poolItems(context.Background(), ids, func(_ context.Context, id string) (any, error) {
		n := running.Add(1)
		for {
			old := max.Load()
			if n <= old || max.CompareAndSwap(old, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		running.Add(-1)
		return id + "-ok", nil
	})
	if len(items) != len(ids) {
		t.Fatalf("len %d", len(items))
	}
	for i, id := range ids {
		if items[i].ID != id || items[i].Err != nil || items[i].Data != id+"-ok" {
			t.Fatalf("i=%d %+v", i, items[i])
		}
	}
	if max.Load() < 2 {
		t.Fatalf("expected concurrent workers, max=%d", max.Load())
	}
}

func TestItemsFromBulkPartialFailure(t *testing.T) {
	res := &api.BulkResult{
		Items: []api.BulkRow{
			{ID: "a", Status: "modified"},
			{ID: "b", Status: "error", Reason: "nope"},
		},
	}
	items := itemsFromBulk([]string{"a", "b"}, res)
	if len(items) != 2 || items[0].Err != nil || items[1].Err == nil {
		t.Fatalf("%+v", items)
	}
	if items[1].Err.Error() != "nope" {
		t.Fatalf("err %v", items[1].Err)
	}
}

func TestBulkBacklinkCount(t *testing.T) {
	n := bulkBacklinkCount(api.BulkRow{Details: "⚠ referenced by 2 objects"})
	if n != 2 {
		t.Fatalf("got %d", n)
	}
}
