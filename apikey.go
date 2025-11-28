package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
)

func (c *RomaApiClient) CreateApikey(req *CreateApikeyRequest) (*Apikey, error) {
	lowercaseReq, err := toLowercaseJSON(req)
	if err != nil {
		return nil, fmt.Errorf("convert request: %w", err)
	}
	resp, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/apikeys", nil, lowercaseReq)
	if err != nil {
		return nil, err
	}
	apikeyData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var apikey Apikey
	if err := fromLowercaseJSON(apikeyData, &apikey); err != nil {
		return nil, err
	}
	return &apikey, nil
}

func (c *RomaApiClient) DelApikey(id uint) error {
	_, err := c.doRequest(context.Background(), http.MethodDelete, fmt.Sprintf("/api/v1/apikeys/%d", id), nil, nil)
	return err
}

func (c *RomaApiClient) GetApikey(id uint) (*Apikey, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/apikeys/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	apikeyData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var apikey Apikey
	if err := fromLowercaseJSON(apikeyData, &apikey); err != nil {
		return nil, err
	}
	return &apikey, nil
}

func (c *RomaApiClient) GetApikeys() ([]Apikey, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/apikeys", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var apikeys []Apikey
	for _, item := range data {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		var apikey Apikey
		if err := fromLowercaseJSON(itemMap, &apikey); err == nil {
			apikeys = append(apikeys, apikey)
		}
	}
	return apikeys, nil
}

