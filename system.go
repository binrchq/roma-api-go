package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
)

func (c *RomaApiClient) GetSystemInfo() (*SystemInfo, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/system/info", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var info SystemInfo
	if err := fromLowercaseJSON(data, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (c *RomaApiClient) GetHealth() (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/system/health", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

