package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{baseURL: baseURL, httpClient: &http.Client{Timeout: 5 * time.Second}}
}

func NewFromHostPort(host string, port int) *Client {
	return New(fmt.Sprintf("http://%s:%d", host, port))
}

func (c *Client) get(path string) ([]byte, error) {
	resp, err := c.httpClient.Get(c.baseURL + path)
	if err != nil { return nil, fmt.Errorf("request to %s failed: %w", path, err) }
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil { return nil, fmt.Errorf("reading response from %s: %w", path, err) }
	if resp.StatusCode != http.StatusOK { return nil, fmt.Errorf("%s returned status %d: %s", path, resp.StatusCode, string(body)) }
	return body, nil
}

func (c *Client) GetInfo() (*ServerInfo, error) {
	data, err := c.get("/api/0/info")
	if err != nil { return nil, err }
	var info ServerInfo
	if err := json.Unmarshal(data, &info); err != nil { return nil, fmt.Errorf("parsing server info: %w", err) }
	return &info, nil
}
