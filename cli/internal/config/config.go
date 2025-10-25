package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type VirtualComponentConfig struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
	View string `yaml:"view"`
}

type ScriptConfig struct {
	Name     string                 `yaml:"name"`
	Run      bool                   `yaml:"run,omitempty"`
	Template string                 `yaml:"template"`
	Values   map[string]interface{} `yaml:"values"`
}

type HostConfig struct {
	VirtualComponents []VirtualComponentConfig `yaml:"virtualComponents"`
	Scripts           []ScriptConfig           `yaml:"scripts"`
}

type Config map[string]HostConfig

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %v", err)
	}

	return config, nil
}
