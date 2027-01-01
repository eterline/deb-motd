package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

type DebMotdConfig struct {
	Descriptions   map[string]string `json:"descriptions"`
	DiskTimeoutSec int               `json:"disk_timeout"`
	Baremetal      bool              `json:"baremetal"`
	Docker         bool              `json:"docker"`
	DockerSocket   string            `json:"docker_socket"`
}

var cfgDefault = DebMotdConfig{
	Descriptions:   map[string]string{},
	DiskTimeoutSec: 1,
	Baremetal:      false,
	Docker:         true,
	DockerSocket:   "/var/run/docker.sock",
}

func InitDebMotdConfig(files ...string) *DebMotdConfig {

	if len(files) > 0 {
		for _, file := range files {
			cfg := cfgDefault

			data, err := os.ReadFile(file)
			if err != nil {
				continue
			}

			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()

			if err := dec.Decode(&cfg); err != nil {
				continue
			}

			return &cfg
		}
	}

	return &cfgDefault
}

func GenerateDebMotdConfig(file string) error {

	data, err := json.MarshalIndent(cfgDefault, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	data = append(data, '\n')

	if err := os.WriteFile(file, data, 0640); err != nil {
		return fmt.Errorf("write config %q: %w", file, err)
	}

	return nil
}
