package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type queryRequest struct {
	Timeperiods []string `json:"timeperiods"`
	Query       []string `json:"query"`
}

func (c *Client) Query(tr TimeRange, query string) ([]Event, error) {
	period := fmt.Sprintf("%s/%s", tr.Start.Format("2006-01-02T15:04:05-07:00"), tr.Stop.Format("2006-01-02T15:04:05-07:00"))
	req := queryRequest{Timeperiods: []string{period}, Query: []string{query}}
	body, err := json.Marshal(req)
	if err != nil { return nil, fmt.Errorf("marshaling query: %w", err) }

	resp, err := c.httpClient.Post(c.baseURL+"/api/0/query/", "application/json", bytes.NewReader(body))
	if err != nil { return nil, fmt.Errorf("query request failed: %w", err) }
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil { return nil, fmt.Errorf("reading query response: %w", err) }
	if resp.StatusCode != http.StatusOK { return nil, fmt.Errorf("query returned status %d: %s", resp.StatusCode, string(respBody)) }

	var results []json.RawMessage
	if err := json.Unmarshal(respBody, &results); err != nil { return nil, fmt.Errorf("parsing query results: %w", err) }
	if len(results) == 0 { return nil, nil }

	var events []Event
	if err := json.Unmarshal(results[0], &events); err != nil { return nil, fmt.Errorf("parsing events: %w", err) }
	return events, nil
}

func (c *Client) QueryMap(tr TimeRange, query string) (map[string][]Event, error) {
	period := fmt.Sprintf("%s/%s", tr.Start.Format("2006-01-02T15:04:05-07:00"), tr.Stop.Format("2006-01-02T15:04:05-07:00"))
	req := queryRequest{Timeperiods: []string{period}, Query: []string{query}}
	body, err := json.Marshal(req)
	if err != nil { return nil, fmt.Errorf("marshaling query: %w", err) }

	resp, err := c.httpClient.Post(c.baseURL+"/api/0/query/", "application/json", bytes.NewReader(body))
	if err != nil { return nil, fmt.Errorf("query request failed: %w", err) }
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil { return nil, fmt.Errorf("reading query response: %w", err) }
	if resp.StatusCode != http.StatusOK { return nil, fmt.Errorf("query returned status %d: %s", resp.StatusCode, string(respBody)) }

	var results []json.RawMessage
	if err := json.Unmarshal(respBody, &results); err != nil { return nil, fmt.Errorf("parsing query results: %w", err) }
	if len(results) == 0 { return nil, nil }

	var resultMap map[string][]Event
	if err := json.Unmarshal(results[0], &resultMap); err != nil { return nil, fmt.Errorf("parsing result map: %w", err) }
	return resultMap, nil
}

func (c *Client) GetCategories() ([]CategoryClass, error) {
	data, err := c.get("/api/0/settings")
	if err != nil { return nil, err }

	var settings map[string]json.RawMessage
	if err := json.Unmarshal(data, &settings); err != nil { return nil, fmt.Errorf("parsing settings: %w", err) }

	classesRaw, ok := settings["classes"]
	if !ok { return nil, nil }

	var classes []CategoryClass
	if err := json.Unmarshal(classesRaw, &classes); err != nil { return nil, fmt.Errorf("parsing classes: %w", err) }
	return classes, nil
}
