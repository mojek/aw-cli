package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(mux *http.ServeMux) (*httptest.Server, *Client) {
	srv := httptest.NewServer(mux)
	client := New(srv.URL)
	return srv, client
}

func TestGetInfo(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/0/info", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ServerInfo{Hostname: "test-host", Version: "v0.13.2"})
	})
	srv, client := newTestServer(mux)
	defer srv.Close()

	info, err := client.GetInfo()
	if err != nil { t.Fatalf("GetInfo: %v", err) }
	if info.Hostname != "test-host" { t.Errorf("Hostname = %s, want test-host", info.Hostname) }
}

func TestGetBuckets(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/0/buckets/", func(w http.ResponseWriter, r *http.Request) {
		buckets := map[string]Bucket{"aw-watcher-window_test": {ID: "aw-watcher-window_test", Type: "currentwindow", Hostname: "test"}}
		json.NewEncoder(w).Encode(buckets)
	})
	srv, client := newTestServer(mux)
	defer srv.Close()

	buckets, err := client.GetBuckets()
	if err != nil { t.Fatalf("GetBuckets: %v", err) }
	if len(buckets) != 1 { t.Fatalf("len(buckets) = %d, want 1", len(buckets)) }
	if buckets["aw-watcher-window_test"].Type != "currentwindow" { t.Errorf("Type = %s", buckets["aw-watcher-window_test"].Type) }
}

func TestClientServerUnreachable(t *testing.T) {
	client := New("http://localhost:1")
	_, err := client.GetInfo()
	if err == nil { t.Fatal("expected error for unreachable server") }
}
