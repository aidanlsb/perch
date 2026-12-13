package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

func TestIndexSessionSharesFirstRefreshAcrossPanes(t *testing.T) {
	var refreshes, indexed atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Args map[string]any }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Args["no-refresh"] == true {
			indexed.Add(1)
		} else {
			refreshes.Add(1)
		}
		writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{}})
	}))
	defer srv.Close()
	base := NewClient(srv.URL, "t")
	c := base.WithIndexSession()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, _, err := c.Query(t.Context(), "type:project", 10); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if refreshes.Load() != 1 || indexed.Load() != 7 {
		t.Fatalf("refreshes=%d indexed=%d", refreshes.Load(), indexed.Load())
	}
	for _, other := range []*Client{base, c.WithIndexSession()} {
		if _, _, err := other.Query(t.Context(), "type:project", 10); err != nil {
			t.Fatal(err)
		}
	}
	if refreshes.Load() != 3 {
		t.Fatalf("refresh state leaked across clients: %d refreshes", refreshes.Load())
	}
}

func TestIndexSessionRetriesAfterFailedFirstRead(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Args map[string]any }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		n := calls.Add(1)
		if (req.Args["no-refresh"] == true) != (n > 2) {
			t.Errorf("call %d: unexpected args %v", n, req.Args)
		}
		if n == 1 {
			writeEnv(w, 200, map[string]any{"ok": false, "error": map[string]any{"code": "COMMAND_NOT_ALLOWED"}})
			return
		}
		writeEnv(w, 200, map[string]any{"ok": true, "data": map[string]any{}})
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "t").WithIndexSession()
	if _, err := c.Objects(t.Context(), 200, 0); err == nil {
		t.Fatal("expected unsupported objects")
	}
	for _, name := range []string{"project", "person"} {
		if _, _, err := c.Query(t.Context(), "type:"+name, 10); err != nil {
			t.Fatal(err)
		}
	}
}
