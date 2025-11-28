package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *RomaApiClient) CreateSpace(req *CreateSpaceRequest) (*Space, error) {
	lowercaseReq, err := toLowercaseJSON(req)
	if err != nil {
		return nil, fmt.Errorf("convert request: %w", err)
	}
	resp, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/spaces", nil, lowercaseReq)
	if err != nil {
		return nil, err
	}
	spaceData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var space Space
	if err := fromLowercaseJSON(spaceData, &space); err != nil {
		return nil, err
	}
	return &space, nil
}

func (c *RomaApiClient) GetSpace(id uint) (*Space, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/spaces/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	spaceData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var space Space
	if err := fromLowercaseJSON(spaceData, &space); err != nil {
		return nil, err
	}
	return &space, nil
}

func (c *RomaApiClient) GetSpaces() ([]Space, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/spaces", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var spaces []Space
	for _, item := range data {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		var space Space
		if err := fromLowercaseJSON(itemMap, &space); err == nil {
			spaces = append(spaces, space)
		}
	}
	return spaces, nil
}

func (c *RomaApiClient) AddSpaceMember(spaceID uint, userID uint) error {
	body := map[string]interface{}{"user_id": userID}
	_, err := c.doRequest(context.Background(), http.MethodPost, fmt.Sprintf("/api/v1/spaces/%d/members", spaceID), nil, body)
	return err
}

func (c *RomaApiClient) RemoveSpaceMember(spaceID uint, userID uint) error {
	params := url.Values{}
	params.Set("user_id", fmt.Sprintf("%d", userID))
	_, err := c.doRequest(context.Background(), http.MethodDelete, fmt.Sprintf("/api/v1/spaces/%d/members", spaceID), params, nil)
	return err
}

