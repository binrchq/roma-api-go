package roma_api_go

import (
	"fmt"
)

func (c *RomaApiClient) CreateSwitch(config *SwitchConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.CreateResource("switch", data, role, spaceID)
}

func (c *RomaApiClient) DelSwitch(id int64) error {
	return c.DelResource("switch", []int64{id})
}

func (c *RomaApiClient) UpdateSwitch(config *SwitchConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.UpdateResource("switch", data, role, spaceID)
}

func (c *RomaApiClient) GetSwitch(id int64) (*SwitchConfig, error) {
	configs, err := c.GetSwitches()
	if err != nil {
		return nil, err
	}
	for _, cfg := range configs {
		if cfg.ID == id {
			return &cfg, nil
		}
	}
	return nil, fmt.Errorf("switch resource not found: id=%d", id)
}

func (c *RomaApiClient) GetSwitches() ([]SwitchConfig, error) {
	resources, err := c.GetResource("switch")
	if err != nil {
		return nil, err
	}
	var configs []SwitchConfig
	for _, r := range resources {
		var cfg SwitchConfig
		if err := fromLowercaseJSON(r, &cfg); err == nil {
			configs = append(configs, cfg)
		}
	}
	return configs, nil
}

