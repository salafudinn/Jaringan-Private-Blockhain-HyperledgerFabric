package ipfs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestHTTPClientAddRegistersInMFS(t *testing.T) {
	var mu sync.Mutex
	var calls []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.URL.Path+"?"+r.URL.RawQuery)
		mu.Unlock()

		switch r.URL.Path {
		case "/api/v0/add":
			if r.URL.Query().Get("pin") != "true" {
				t.Errorf("expected pin=true, got %q", r.URL.Query().Get("pin"))
			}
			_ = json.NewEncoder(w).Encode(addResponse{Hash: "QmTestCID123"})
		case "/api/v0/files/cp":
			args := r.URL.Query()["arg"]
			if len(args) != 2 || args[0] != "/ipfs/QmTestCID123" || args[1] != "/surat.pdf" {
				t.Errorf("unexpected cp args: %v", args)
			}
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL, 5*time.Second)
	cid, err := client.Add(context.Background(), "surat.pdf", []byte("%PDF-1.4\n"))
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if cid != "QmTestCID123" {
		t.Fatalf("expected CID QmTestCID123, got %q", cid)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 2 {
		t.Fatalf("expected 2 IPFS RPC calls (add, cp), got %d: %v", len(calls), calls)
	}
}

