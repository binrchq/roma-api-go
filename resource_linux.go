package roma_api_go

import (
	"fmt"
)

func (c *RomaApiClient) CreateLinux(config *LinuxConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.CreateResource("linux", data, role, spaceID)
}

func (c *RomaApiClient) DelLinux(id int64) error {
	return c.DelResource("linux", []int64{id})
}

func (c *RomaApiClient) UpdateLinux(config *LinuxConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.UpdateResource("linux", data, role, spaceID)
}

func (c *RomaApiClient) GetLinux(id int64) (*LinuxConfig, error) {
	configs, err := c.GetLinuxs()
	if err != nil {
		return nil, err
	}
	for _, cfg := range configs {
		if cfg.ID == id {
			return &cfg, nil
		}
	}
	return nil, fmt.Errorf("linux resource not found: id=%d", id)
}

func (c *RomaApiClient) GetLinuxs() ([]LinuxConfig, error) {
	resources, err := c.GetResource("linux")
	if err != nil {
		return nil, err
	}

	var configs []LinuxConfig
	for _, r := range resources {
		var cfg LinuxConfig
		if err := fromLowercaseJSON(r, &cfg); err != nil {
			continue
		}
		configs = append(configs, cfg)
	}

	return configs, nil
}
