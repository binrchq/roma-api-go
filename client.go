package roma_api_go

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type RomaApiClientOptions struct {
	APIKey     string
	Host       string
	Port       int
	TLS        bool
	Timeout    time.Duration
	HTTPClient *http.Client
	BaseURL    string
}

type RomaApiClient struct {
	apiKey  string
	host    string
	port    int
	tls     bool
	client  *http.Client
	baseURL string
}

func NewRomaApiClient(opts RomaApiClientOptions) *RomaApiClient {
	if opts.Host == "" {
		opts.Host = "localhost"
	}
	if opts.Port == 0 {
		opts.Port = 6999
	}
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}

	var baseURL string
	if opts.BaseURL != "" {
		baseURL = opts.BaseURL
	} else {
		scheme := "http"
		if opts.TLS {
			scheme = "https"
		}
		baseURL = fmt.Sprintf("%s://%s:%d", scheme, opts.Host, opts.Port)
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: opts.Timeout}
	}

	return &RomaApiClient{
		apiKey:  opts.APIKey,
		host:    opts.Host,
		port:    opts.Port,
		tls:     opts.TLS,
		client:  httpClient,
		baseURL: baseURL,
	}
}

type APIResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
	URI  string `json:"uri,omitempty"`
}

func (c *RomaApiClient) doRequest(ctx context.Context, method, path string, params url.Values, body interface{}) (*APIResponse, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	fullURL := c.baseURL + path
	if len(params) > 0 {
		fullURL += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("apikey", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if apiResp.Code != 200 {
		return nil, &APIError{
			Code:    apiResp.Code,
			Message: apiResp.Msg,
			URI:     apiResp.URI,
		}
	}

	return &apiResp, nil
}
