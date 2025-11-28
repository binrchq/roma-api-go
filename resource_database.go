package roma_api_go

import (
	"fmt"
)

func (c *RomaApiClient) CreateDatabase(config *DatabaseConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.CreateResource("database", data, role, spaceID)
}

func (c *RomaApiClient) DelDatabase(id int64) error {
	return c.DelResource("database", []int64{id})
}

func (c *RomaApiClient) UpdateDatabase(config *DatabaseConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.UpdateResource("database", data, role, spaceID)
}

func (c *RomaApiClient) GetDatabase(id int64) (*DatabaseConfig, error) {
	configs, err := c.GetDatabases()
	if err != nil {
		return nil, err
	}
	for _, cfg := range configs {
		if cfg.ID == id {
			return &cfg, nil
		}
	}
	return nil, fmt.Errorf("database resource not found: id=%d", id)
}

func (c *RomaApiClient) GetDatabases() ([]DatabaseConfig, error) {
	resources, err := c.GetResource("database")
	if err != nil {
		return nil, err
	}
	var configs []DatabaseConfig
	for _, r := range resources {
		var cfg DatabaseConfig
		if err := fromLowercaseJSON(r, &cfg); err == nil {
			configs = append(configs, cfg)
		}
	}
	return configs, nil
}
