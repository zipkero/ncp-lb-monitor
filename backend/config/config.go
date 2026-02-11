package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	NCP        NCPConfig        `yaml:"ncp"`
	Monitoring MonitoringConfig `yaml:"monitoring"`
}

type NCPConfig struct {
	AccessKey string `yaml:"accessKey"`
	SecretKey string `yaml:"secretKey"`
	Region    string `yaml:"region"`
}

type MonitoringConfig struct {
	HealthCheckIntervalMs int `yaml:"healthCheckIntervalMs"`
}

const defaultHealthCheckIntervalMs = 5000

func Load() (*Config, error) {
	var configPath string
	var data []byte
	var err error

	workDir, _ := os.Getwd()
	configPath = filepath.Join(workDir, "config.yaml")
	data, err = os.ReadFile(configPath)

	if err != nil {
		execPath, execErr := os.Executable()
		if execErr != nil {
			return nil, fmt.Errorf("config.yaml을 찾을 수 없습니다: %w", err)
		}
		execDir := filepath.Dir(execPath)
		configPath = filepath.Join(execDir, "config.yaml")
		data, err = os.ReadFile(configPath)

		if err != nil {
			return nil, fmt.Errorf("config.yaml 파일을 찾을 수 없습니다 (시도한 경로: %s, %s): %w",
				filepath.Join(workDir, "config.yaml"), configPath, err)
		}
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("config.yaml 파싱 실패: %w", err)
	}

	if config.Monitoring.HealthCheckIntervalMs <= 0 {
		config.Monitoring.HealthCheckIntervalMs = defaultHealthCheckIntervalMs
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("설정 검증 실패: %w", err)
	}

	return &config, nil
}

func (c *Config) Validate() error {
	if c.NCP.AccessKey == "" {
		return fmt.Errorf("ncp.accessKey는 필수값입니다")
	}
	if c.NCP.SecretKey == "" {
		return fmt.Errorf("ncp.secretKey는 필수값입니다")
	}
	if c.NCP.Region == "" {
		return fmt.Errorf("ncp.region은 필수값입니다")
	}
	return nil
}
