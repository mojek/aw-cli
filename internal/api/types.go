package api

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID        int            `json:"id"`
	Timestamp time.Time      `json:"timestamp"`
	Duration  time.Duration  `json:"-"`
	Data      map[string]any `json:"data"`
}

func (e *Event) UnmarshalJSON(data []byte) error {
	type Alias Event
	aux := &struct {
		*Alias
		Duration float64 `json:"duration"`
	}{Alias: (*Alias)(e)}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	e.Duration = time.Duration(aux.Duration * float64(time.Second))
	return nil
}

func (e Event) MarshalJSON() ([]byte, error) {
	type Alias Event
	return json.Marshal(&struct {
		Alias
		Duration float64 `json:"duration"`
	}{
		Alias:    Alias(e),
		Duration: e.Duration.Seconds(),
	})
}

type Bucket struct {
	ID       string    `json:"id"`
	Type     string    `json:"type"`
	Hostname string    `json:"hostname"`
	Created  time.Time `json:"created"`
}

type CategoryRule struct {
	Type       string `json:"type"`
	Regex      string `json:"regex"`
	IgnoreCase bool   `json:"ignore_case"`
}

type CategoryClass struct {
	ID   int            `json:"id"`
	Name []string       `json:"name"`
	Rule CategoryRule   `json:"rule"`
	Data map[string]any `json:"data"`
}

type ServerInfo struct {
	Hostname string `json:"hostname"`
	Version  string `json:"version"`
	Testing  bool   `json:"testing"`
	DeviceID string `json:"device_id"`
}

type TimeRange struct {
	Start time.Time
	Stop  time.Time
}
