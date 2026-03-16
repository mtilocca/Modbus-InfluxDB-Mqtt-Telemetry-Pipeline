// Package config loads and validates rtuserver runtime configuration from a
// JSON file.  Use config.json.example as a starting template.
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Serial  SerialConfig  `json:"serial"`
	MQTT    MQTTConfig    `json:"mqtt"`
	Data    DataConfig    `json:"data"`
	Logging LoggingConfig `json:"logging"`
}

type SerialConfig struct {
	Port    string `json:"port"`
	Baud    int    `json:"baud"`
	SlaveID byte   `json:"slaveId"`
}

type MQTTConfig struct {
	Broker   string `json:"broker"`
	ClientID string `json:"clientId"`
	Topic    string `json:"topic"`
}

type DataConfig struct {
	RegisterFile string `json:"registerFile"`
}

type LoggingConfig struct {
	File  string `json:"file"`
	Debug bool   `json:"debug"`
}

// LoadConfig reads and parses the JSON configuration file.
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filename, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filename, err)
	}

	return &cfg, cfg.Validate()
}

// Validate checks that all required fields are present.
func (c *Config) Validate() error {
	if c.Serial.Port == "" {
		return fmt.Errorf("serial.port is required")
	}
	if c.Serial.Baud == 0 {
		return fmt.Errorf("serial.baud is required")
	}
	if c.MQTT.Broker == "" {
		return fmt.Errorf("mqtt.broker is required")
	}
	if c.MQTT.ClientID == "" {
		return fmt.Errorf("mqtt.clientId is required")
	}
	if c.MQTT.Topic == "" {
		return fmt.Errorf("mqtt.topic is required")
	}
	if c.Data.RegisterFile == "" {
		return fmt.Errorf("data.registerFile is required")
	}
	if c.Logging.File == "" {
		return fmt.Errorf("logging.file is required")
	}
	return nil
}
