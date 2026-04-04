package api

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestQuery(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/0/query/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { t.Errorf("method = %s, want POST", r.Method) }
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		if _, ok := req["timeperiods"]; !ok { t.Error("missing timeperiods in request") }

		result := []json.RawMessage{
			json.RawMessage(`[
				{"id": 1, "timestamp": "2026-04-04T09:00:00+00:00", "duration": 3600.0, "data": {"app": "Firefox", "title": "GitHub"}},
				{"id": 2, "timestamp": "2026-04-04T10:00:00+00:00", "duration": 1800.0, "data": {"app": "Terminal", "title": "zsh"}}
			]`),
		}
		json.NewEncoder(w).Encode(result)
	})

	srv, client := newTestServer(mux)
	defer srv.Close()

	tr := TimeRange{Start: time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC), Stop: time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)}
	result, err := client.Query(tr, `RETURN = query_bucket("test");`)
	if err != nil { t.Fatalf("Query: %v", err) }
	if len(result) != 2 { t.Fatalf("len(result) = %d, want 2", len(result)) }
	if result[0].Data["app"] != "Firefox" { t.Errorf("result[0].Data[app] = %v", result[0].Data["app"]) }
}

func TestGetCategories(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/0/settings", func(w http.ResponseWriter, r *http.Request) {
		settings := map[string]any{
			"classes": []CategoryClass{{ID: 0, Name: []string{"Work", "Coding"}, Rule: CategoryRule{Type: "regex", Regex: "vscode|terminal"}}},
		}
		json.NewEncoder(w).Encode(settings)
	})

	srv, client := newTestServer(mux)
	defer srv.Close()

	cats, err := client.GetCategories()
	if err != nil { t.Fatalf("GetCategories: %v", err) }
	if len(cats) != 1 { t.Fatalf("len(cats) = %d, want 1", len(cats)) }
	if cats[0].Name[1] != "Coding" { t.Errorf("Name[1] = %s, want Coding", cats[0].Name[1]) }
}
