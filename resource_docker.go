package roma_api_go

import (
	"fmt"
)

func (c *RomaApiClient) CreateDocker(config *DockerConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.CreateResource("docker", data, role, spaceID)
}

func (c *RomaApiClient) DelDocker(id int64) error {
	return c.DelResource("docker", []int64{id})
}

func (c *RomaApiClient) UpdateDocker(config *DockerConfig, role string, spaceID *uint) error {
	lowercaseConfig, err := toLowercaseJSON(config)
	if err != nil {
		return fmt.Errorf("convert config: %w", err)
	}
	data := []interface{}{lowercaseConfig}
	return c.UpdateResource("docker", data, role, spaceID)
}

func (c *RomaApiClient) GetDocker(id int64) (*DockerConfig, error) {
	configs, err := c.GetDockers()
	if err != nil {
		return nil, err
	}
	for _, cfg := range configs {
		if cfg.ID == id {
			return &cfg, nil
		}
	}
	return nil, fmt.Errorf("docker resource not found: id=%d", id)
}

func (c *RomaApiClient) GetDockers() ([]DockerConfig, error) {
	resources, err := c.GetResource("docker")
	if err != nil {
		return nil, err
	}
	var configs []DockerConfig
	for _, r := range resources {
		var cfg DockerConfig
		if err := fromLowercaseJSON(r, &cfg); err == nil {
			configs = append(configs, cfg)
		}
	}
	return configs, nil
}

