package roma_api_go

import (
	"fmt"
)

func (c *RomaApiClient) CreateRouter(config *RouterConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.CreateResource("router", data, role, spaceID)
}

func (c *RomaApiClient) DelRouter(id int64) error {
	return c.DelResource("router", []int64{id})
}

func (c *RomaApiClient) UpdateRouter(config *RouterConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.UpdateResource("router", data, role, spaceID)
}

func (c *RomaApiClient) GetRouter(id int64) (*RouterConfig, error) {
	configs, err := c.GetRouters()
	if err != nil {
		return nil, err
	}
	for _, cfg := range configs {
		if cfg.ID == id {
			return &cfg, nil
		}
	}
	return nil, fmt.Errorf("router resource not found: id=%d", id)
}

func (c *RomaApiClient) GetRouters() ([]RouterConfig, error) {
	resources, err := c.GetResource("router")
	if err != nil {
		return nil, err
	}
	var configs []RouterConfig
	for _, r := range resources {
		var cfg RouterConfig
		if err := fromLowercaseJSON(r, &cfg); err == nil {
			configs = append(configs, cfg)
		}
	}
	return configs, nil
}
