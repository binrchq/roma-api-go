package roma_api_go

import (
	"context"
	"fmt"
	"net/http"
)

func (c *RomaApiClient) GetMySSHKey() (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodGet, "/api/v1/ssh-keys/me", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

func (c *RomaApiClient) UploadSSHKey(publicKey string) error {
	body := map[string]interface{}{"public_key": publicKey}
	_, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/ssh-keys/me/upload", nil, body)
	return err
}

func (c *RomaApiClient) GenerateSSHKey() (map[string]interface{}, error) {
	resp, err := c.doRequest(context.Background(), http.MethodPost, "/api/v1/ssh-keys/me/generate", nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response data type")
	}
	return data, nil
}

