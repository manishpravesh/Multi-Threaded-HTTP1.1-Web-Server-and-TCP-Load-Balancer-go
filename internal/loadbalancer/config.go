package loadbalancer

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Backends                   []Backend `json:"backends"`
	HealthCheckIntervalSeconds int       `json:"healthCheckIntervalSeconds"`
	HealthCheckTimeoutSeconds  int       `json:"healthCheckTimeoutSeconds"`
	ThreadPoolSize             int       `json:"threadPoolSize"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("Could not read %s; using localhost defaults\n", path)
		config := defaultConfig()
		return &config, nil
	}

	config, err := configFromJSON(data)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func configFromJSON(data []byte) (Config, error) {
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}
	if len(config.Backends) == 0 {
		return Config{}, fmt.Errorf("config must contain at least one backend")
	}
	if config.HealthCheckIntervalSeconds == 0 {
		config.HealthCheckIntervalSeconds = 5
	}
	if config.HealthCheckTimeoutSeconds == 0 {
		config.HealthCheckTimeoutSeconds = 2
	}
	if config.ThreadPoolSize == 0 {
		config.ThreadPoolSize = 20
	}
	return config, nil
}

func defaultConfig() Config {
	return Config{
		Backends: []Backend{
			{Host: "localhost", Port: 8081},
			{Host: "localhost", Port: 8082},
			{Host: "localhost", Port: 8083},
		},
		HealthCheckIntervalSeconds: 5,
		HealthCheckTimeoutSeconds:  2,
		ThreadPoolSize:             20,
	}
}
