package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *RomaApiClient) GetAccessLogs(username, resourceType string, limit int) (map[string]interface{}, error) {
	params := url.Values{}
	if username != "" {
		params.Set("username", username)
	}
	if resourceType != "" {
		params.Set("resource_type", resourceType)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/logs/access", params, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) GetCredentialLogs(username string, limit int) (map[string]interface{}, error) {
	params := url.Values{}
	if username != "" {
		params.Set("username", username)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/logs/credential", params, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) GetAuditLogs(username, resourceType string, limit int) (map[string]interface{}, error) {
	params := url.Values{}
	if username != "" {
		params.Set("username", username)
	}
	if resourceType != "" {
		params.Set("resource_type", resourceType)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/logs/audit", params, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

