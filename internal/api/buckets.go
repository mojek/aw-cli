package api

import ("encoding/json"; "fmt")

func (c *Client) GetBuckets() (map[string]Bucket, error) {
	data, err := c.get("/api/0/buckets/")
	if err != nil { return nil, err }
	var buckets map[string]Bucket
	if err := json.Unmarshal(data, &buckets); err != nil { return nil, fmt.Errorf("parsing buckets: %w", err) }
	return buckets, nil
}
