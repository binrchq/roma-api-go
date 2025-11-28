package roma_api_go

import (
	"fmt"
)

func (c *RomaApiClient) CreateWindows(config *WindowsConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.CreateResource("windows", data, role, spaceID)
}

func (c *RomaApiClient) DelWindows(id int64) error {
	return c.DelResource("windows", []int64{id})
}

func (c *RomaApiClient) UpdateWindows(config *WindowsConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.UpdateResource("windows", data, role, spaceID)
}

func (c *RomaApiClient) GetWindows(id int64) (*WindowsConfig, error) {
	configs, err := c.GetWindowss()
	if err != nil {
		return nil, err
	}
	for _, cfg := range configs {
		if cfg.ID == id {
			return &cfg, nil
		}
	}
	return nil, fmt.Errorf("windows resource not found: id=%d", id)
}

func (c *RomaApiClient) GetWindowss() ([]WindowsConfig, error) {
	resources, err := c.GetResource("windows")
	if err != nil {
		return nil, err
	}
	var configs []WindowsConfig
	for _, r := range resources {
		var cfg WindowsConfig
		if err := fromLowercaseJSON(r, &cfg); err == nil {
			configs = append(configs, cfg)
		}
	}
	return configs, nil
}

