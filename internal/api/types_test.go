package api

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEventUnmarshal(t *testing.T) {
	raw := `{
		"id": 123,
		"timestamp": "2026-04-04T09:00:00.000000+00:00",
		"duration": 120.5,
		"data": {"app": "Firefox", "title": "GitHub"}
	}`

	var e Event
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if e.ID != 123 {
		t.Errorf("ID = %d, want 123", e.ID)
	}
	if e.Duration != 120*time.Second+500*time.Millisecond {
		t.Errorf("Duration = %v, want 2m0.5s", e.Duration)
	}
	if e.Data["app"] != "Firefox" {
		t.Errorf("Data[app] = %v, want Firefox", e.Data["app"])
	}
}

func TestBucketUnmarshal(t *testing.T) {
	raw := `{
		"id": "aw-watcher-window_pop-os",
		"type": "currentwindow",
		"hostname": "pop-os",
		"created": "2024-01-01T00:00:00+00:00"
	}`

	var b Bucket
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if b.ID != "aw-watcher-window_pop-os" {
		t.Errorf("ID = %s", b.ID)
	}
	if b.Type != "currentwindow" {
		t.Errorf("Type = %s", b.Type)
	}
	if b.Hostname != "pop-os" {
		t.Errorf("Hostname = %s", b.Hostname)
	}
}

func TestCategoryClassUnmarshal(t *testing.T) {
	raw := `{
		"id": 0,
		"name": ["Work", "Samlla"],
		"rule": {"type": "regex", "regex": "samlla|SAM", "ignore_case": false},
		"data": {"color": "#E91E63"}
	}`

	var c CategoryClass
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(c.Name) != 2 || c.Name[0] != "Work" || c.Name[1] != "Samlla" {
		t.Errorf("Name = %v", c.Name)
	}
	if c.Rule.Regex != "samlla|SAM" {
		t.Errorf("Rule.Regex = %s", c.Rule.Regex)
	}
}
