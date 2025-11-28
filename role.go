package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
)

func (c *RomaApiClient) CreateRole(role *Role) error {
	lowercaseRole, err := toLowercaseJSON(role)
	if err != nil {
		return fmt.Errorf("convert role: %w", err)
	}
	_, err = c.doRequest(context.Background(), http.MethodPost, "/api/v1/roles", nil, lowercaseRole)
	return err
}

func (c *RomaApiClient) DelRole(id uint) error {
	_, err := c.doRequest(context.Background(), http.MethodDelete, fmt.Sprintf("/api/v1/roles/%d", id), nil, nil)
	return err
}

func (c *RomaApiClient) UpdateRole(id uint, role *Role) error {
	lowercaseRole, err := toLowercaseJSON(role)
	if err != nil {
		return fmt.Errorf("convert role: %w", err)
	}
	_, err = c.doRequest(context.Background(), http.MethodPut, fmt.Sprintf("/api/v1/roles/%d", id), nil, lowercaseRole)
	return err
}

func (c *RomaApiClient) GetRole(id uint) (*Role, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/roles/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	roleData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var role Role
	if err := fromLowercaseJSON(roleData, &role); err != nil {
		return nil, err
	}
	return &role, nil
}

func (c *RomaApiClient) GetRoles() ([]Role, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/roles", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var roles []Role
	for _, item := range data {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		var role Role
		if err := fromLowercaseJSON(itemMap, &role); err == nil {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

