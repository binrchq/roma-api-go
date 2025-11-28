package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
)

func (c *RomaApiClient) GetDatabaseConnectionInfo(id int64) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/connectors/database/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) ExecuteDatabaseQuery(id int64, query string) (map[string]interface{}, error) {
	body := map[string]interface{}{"query": query}
	resp, err := c.doRequest(context.Background(), http.MethodPost, fmt.Sprintf("/api/v1/connectors/database/%d/query", id), nil, body)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) GetDockerConnectionInfo(id int64) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/connectors/docker/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) ExecuteDockerCommand(id int64, command string) (map[string]interface{}, error) {
	body := map[string]interface{}{"command": command}
	resp, err := c.doRequest(context.Background(), http.MethodPost, fmt.Sprintf("/api/v1/connectors/docker/%d/command", id), nil, body)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) GetWindowsConnectionInfo(id int64) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/connectors/windows/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) GetRouterConnectionInfo(id int64) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/connectors/router/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) ExecuteRouterCommand(id int64, command string) (map[string]interface{}, error) {
	body := map[string]interface{}{"command": command}
	resp, err := c.doRequest(context.Background(), http.MethodPost, fmt.Sprintf("/api/v1/connectors/router/%d/command", id), nil, body)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) GetSwitchConnectionInfo(id int64) (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, fmt.Sprintf("/api/v1/connectors/switch/%d", id), nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) ExecuteSwitchCommand(id int64, command string) (map[string]interface{}, error) {
	body := map[string]interface{}{"command": command}
	resp, err := c.doRequest(context.Background(), http.MethodPost, fmt.Sprintf("/api/v1/connectors/switch/%d/command", id), nil, body)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

