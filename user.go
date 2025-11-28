package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
)

func (c *RomaApiClient) CreateUser(req *CreateUserRequest) (*User, error) {
	lowercaseReq, err := toLowercaseJSON(req)
	if err != nil {
		return nil, fmt.Errorf("convert request: %w", err)
	}
	resp, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/users", nil, lowercaseReq)
	if err != nil {
		return nil, err
	}

	userData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}

	var user User
	if err := fromLowercaseJSON(userData, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *RomaApiClient) DelUser(id uint) error {
	_, err := c.doRequest(context.Background(), http.MethodDelete, fmt.Sprintf("/api/v1/users/%d", id), nil, nil)
	return err
}

func (c *RomaApiClient) UpdateUser(id uint, req *CreateUserRequest) (*User, error) {
	lowercaseReq, err := toLowercaseJSON(req)
	if err != nil {
		return nil, fmt.Errorf("convert request: %w", err)
	}
	resp, err := c.doRequest(context.Background(), http.MethodPut, fmt.Sprintf("/api/v1/users/%d", id), nil, lowercaseReq)
	if err != nil {
		return nil, err
	}

	userData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}

	var user User
	if err := fromLowercaseJSON(userData, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *RomaApiClient) GetUser(id uint) (*User, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/users/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}

	userData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}

	var user User
	if err := fromLowercaseJSON(userData, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *RomaApiClient) GetUsers() ([]User, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/users", nil, nil)
	if err != nil {
		return nil, err
	}

	data, ok := resp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}

	var users []User
	for _, item := range data {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		var user User
		if err := fromLowercaseJSON(itemMap, &user); err == nil {
			users = append(users, user)
		}
	}
	return users, nil
}

func (c *RomaApiClient) GetCurrentUser() (*User, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/users/me", nil, nil)
	if err != nil {
		return nil, err
	}
	userData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var user User
	if err := fromLowercaseJSON(userData, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *RomaApiClient) UpdateProfile(req *CreateUserRequest) (*User, error) {
	lowercaseReq, err := toLowercaseJSON(req)
	if err != nil {
		return nil, fmt.Errorf("convert request: %w", err)
	}
	resp, err := c.doRequest(context.Background(), http.MethodPut, "/api/v1/users/me", nil, lowercaseReq)
	if err != nil {
		return nil, err
	}
	userData, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	var user User
	if err := fromLowercaseJSON(userData, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

