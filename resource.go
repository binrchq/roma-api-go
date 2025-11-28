package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *RomaApiClient) CreateResource(resourceType string, data []interface{}, role string, spaceID *uint) error {
	body := map[string]interface{}{
		"type": resourceType,
		"data": data,
	}
	if role != "" {
		body["role"] = role
	}
	if spaceID != nil {
		body["space_id"] = *spaceID
	}

	_, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/resources", nil, body)
	return err
}

func (c *RomaApiClient) DelResource(resourceType string, ids []int64) error {
	data := make([]map[string]int64, len(ids))
	for i, id := range ids {
		data[i] = map[string]int64{"id": id}
	}
	body := map[string]interface{}{
		"type": resourceType,
		"data": data,
	}

	_, err := c.doRequest(context.Background(), http.MethodDelete, "/api/v1/resources", nil, body)
	return err
}

func (c *RomaApiClient) UpdateResource(resourceType string, data []interface{}, role string, spaceID *uint) error {
	body := map[string]interface{}{
		"type": resourceType,
		"data": data,
	}
	if role != "" {
		body["role"] = role
	}
	if spaceID != nil {
		body["space_id"] = *spaceID
	}

	_, err := c.doRequest(context.Background(), http.MethodPut, "/api/v1/resources", nil, body)
	return err
}

func (c *RomaApiClient) GetResource(resourceType string) ([]map[string]interface{}, error) {
	params := url.Values{}
	params.Set("type", resourceType)

	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/resources", params, nil)
	if err != nil {
		return nil, err
	}

	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}

	result := make([]map[string]interface{}, len(data))
	for i, item := range data {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("unexpected item type at index %d", i)
		}
		result[i] = itemMap
	}

	return result, nil
}

func (c *RomaApiClient) GetResourceByID(resourceType string, id int64) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/resources/%d?type=%s", id, resourceType), nil, nil)
	if err != nil {
		return nil, err
	}
	resourceData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return resourceData, nil
}

func (c *RomaApiClient) GetDatabaseTypes() ([]string, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/resources/database-types", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	types := make([]string, len(data))
	for i, item := range data {
		if str, ok := item.(string); ok {
			types[i] = str
		}
	}
	return types, nil
}

