package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *RomaApiClient) GetAllBlacklists(page, pageSize int) (map[string]interface{}, error) {
	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("page_size", fmt.Sprintf("%d", pageSize))
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/blacklist", params, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) AddToBlacklist(ip string) error {
	body := map[string]interface{}{"ip": ip}
	_, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/blacklist", nil, body)
	return err
}

func (c *RomaApiClient) GetBlacklistByIP(ip string) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/blacklist/%s", ip), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) RemoveFromBlacklist(ip string) error {
	_, err := c.doRequest(context.Background(), http.MethodDelete, fmt.Sprintf("/api/v1/blacklist/%s", ip), nil, nil)
	return err
}

func (c *RomaApiClient) GetIPInfo(ip string) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/blacklist/ip-info/%s", ip), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

