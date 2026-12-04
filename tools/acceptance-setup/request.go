package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/client"
)

func request[T any](ctx context.Context, c *client.NexusClient, base, path, method string, body any) (T, error) {
	var result T
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return result, fmt.Errorf("encode %s: %w", path, err)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method,
		base+"/api/device/pfsense/localhost/api"+path, bytes.NewReader(data))
	if err != nil {
		return result, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return result, fmt.Errorf("%s %s: %w", method, path, err)
	}
	return decodeResponse[T](resp, method, path)
}

func decodeResponse[T any](resp *http.Response, method, path string) (T, error) {
	var result T
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("%s %s returned HTTP %d", method, path, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return result, fmt.Errorf("read %s: %w", path, err)
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return result, fmt.Errorf("%s returned null", path)
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("decode %s: %w", path, err)
	}
	return result, nil
}
