package ui

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aidanlsb/perch/internal/api"
)

const batchWorkers = 8

var bulkBacklinkRe = regexp.MustCompile(`referenced by (\d+)`)

func poolBudget(n int) time.Duration {
	limit := batchBudget(n)
	if n <= 1 {
		return limit
	}
	waves := (n + batchWorkers - 1) / batchWorkers
	d := perInvokeTimeout * time.Duration(waves)
	if d > limit {
		return limit
	}
	return d
}

func poolN(ctx context.Context, n int, fn func(ctx context.Context, i int) batchItem) []batchItem {
	items := make([]batchItem, n)
	if n == 0 {
		return items
	}
	workers := batchWorkers
	if n < workers {
		workers = n
	}
	ch := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range ch {
				itemCtx, cancel := context.WithTimeout(ctx, perInvokeTimeout)
				items[i] = fn(itemCtx, i)
				cancel()
			}
		}()
	}
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	wg.Wait()
	return items
}

func poolItems(ctx context.Context, ids []string, fn func(ctx context.Context, id string) (any, error)) []batchItem {
	return poolN(ctx, len(ids), func(ctx context.Context, i int) batchItem {
		data, err := fn(ctx, ids[i])
		return batchItem{ID: ids[i], Data: data, Err: err}
	})
}

func itemsFromBulk(ids []string, res *api.BulkResult) []batchItem {
	out := make([]batchItem, 0, len(ids))
	if res == nil {
		for _, id := range ids {
			out = append(out, batchItem{ID: id, Err: fmt.Errorf("empty bulk result")})
		}
		return out
	}
	byID := make(map[string]api.BulkRow, len(res.Items)+len(res.Skipped))
	for _, it := range res.Items {
		byID[it.ID] = it
	}
	for _, it := range res.Skipped {
		if _, ok := byID[it.ID]; !ok {
			byID[it.ID] = it
		}
	}
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			out = append(out, batchItem{ID: id, Err: fmt.Errorf("missing from bulk result")})
			continue
		}
		if err := bulkRowError(row, res.Preview); err != nil {
			out = append(out, batchItem{ID: id, Data: row, Err: err})
			continue
		}
		out = append(out, batchItem{ID: id, Data: row})
	}
	return out
}

func bulkRowError(row api.BulkRow, preview bool) error {
	status := strings.ToLower(strings.TrimSpace(row.Status))
	switch status {
	case "error", "skipped", "failed":
		return fmt.Errorf("%s", bulkReason(row))
	}
	if preview {
		return nil
	}
	switch status {
	case "", "ok", "modified", "deleted", "moved", "reclassified", "updated":
		return nil
	default:
		if status != "" {
			return fmt.Errorf("%s", bulkReason(row))
		}
	}
	return nil
}

func bulkReason(row api.BulkRow) string {
	if s := strings.TrimSpace(row.Reason); s != "" {
		return s
	}
	if s := strings.TrimSpace(row.Details); s != "" {
		return s
	}
	if s := strings.TrimSpace(row.Status); s != "" {
		return s
	}
	return "failed"
}

func bulkBacklinkCount(row api.BulkRow) int {
	m := bulkBacklinkRe.FindStringSubmatch(row.Details)
	if len(m) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func bulkRowOf(data any) (api.BulkRow, bool) {
	switch v := data.(type) {
	case api.BulkRow:
		return v, true
	case *api.BulkRow:
		if v == nil {
			return api.BulkRow{}, false
		}
		return *v, true
	}
	return api.BulkRow{}, false
}
