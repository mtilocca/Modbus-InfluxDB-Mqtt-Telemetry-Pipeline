// config/config.go
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Config struct {
	Modbus   ModbusConfig     `json:"modbus"`
	MQTT     MQTTConfig       `json:"mqtt"`
	InfluxDB []InfluxDBConfig `json:"influxdb"`
	Data     DataConfig       `json:"data"`
	Logging  LoggingConfig    `json:"logging"`
	Polling  PollingConfig    `json:"polling"`
}

// DataConfig holds paths to data files consumed by the pipeline.
type DataConfig struct {
	// Path is the directory containing register-definition CSV segments.
	// Defaults to "../../data" when empty.
	Path string `json:"path"`
}

type ModbusConfig struct {
	Host    string `json:"host"`
	SlaveID uint8  `json:"slaveId"`
	Timeout string `json:"timeout"`
}

type MQTTConfig struct {
	Broker   string `json:"broker"`
	ClientID string `json:"clientId"`
}

type InfluxDBConfig struct {
	Name         string `json:"name"`
	URL          string `json:"url"`
	Token        string `json:"token"`
	Organization string `json:"organization"`
	Bucket       string `json:"bucket"`
	Timeout      string `json:"timeout"`
}

type LoggingConfig struct {
	File  string `json:"file"`
	Debug bool   `json:"debug"`
}

type PollingConfig struct {
	Interval string `json:"interval"`
}

// ParseDuration converts string duration to time.Duration with validation
func (c *Config) GetModbusTimeout() (time.Duration, error) {
	return time.ParseDuration(c.Modbus.Timeout)
}

func (c *Config) GetPollingInterval() (time.Duration, error) {
	return time.ParseDuration(c.Polling.Interval)
}

func (idb *InfluxDBConfig) GetTimeout() (time.Duration, error) {
	return time.ParseDuration(idb.Timeout)
}

// LoadConfig reads and parses the configuration file
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %v", filename, err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %v", filename, err)
	}

	// Validate required fields
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %v", err)
	}

	return &config, nil
}

// Validate checks if all required configuration fields are present and valid
func (c *Config) Validate() error {
	// Validate Modbus config
	if c.Modbus.Host == "" {
		return fmt.Errorf("modbus host is required")
	}
	if _, err := c.GetModbusTimeout(); err != nil {
		return fmt.Errorf("invalid modbus timeout: %v", err)
	}

	// Validate MQTT config
	if c.MQTT.Broker == "" {
		return fmt.Errorf("mqtt broker is required")
	}
	if c.MQTT.ClientID == "" {
		return fmt.Errorf("mqtt clientId is required")
	}

	// Validate InfluxDB configs
	for i, idb := range c.InfluxDB {
		if idb.Name == "" {
			return fmt.Errorf("influxdb[%d] name is required", i)
		}
		if idb.URL == "" {
			return fmt.Errorf("influxdb[%d] url is required", i)
		}
		if idb.Token == "" {
			return fmt.Errorf("influxdb[%d] token is required", i)
		}
		if idb.Organization == "" {
			return fmt.Errorf("influxdb[%d] organization is required", i)
		}
		if idb.Bucket == "" {
			return fmt.Errorf("influxdb[%d] bucket is required", i)
		}
		if _, err := idb.GetTimeout(); err != nil {
			return fmt.Errorf("influxdb[%d] invalid timeout: %v", i, err)
		}
	}

	// Validate Logging config
	if c.Logging.File == "" {
		return fmt.Errorf("logging file is required")
	}

	// Validate Polling config
	if _, err := c.GetPollingInterval(); err != nil {
		return fmt.Errorf("invalid polling interval: %v", err)
	}

	return nil
}

// SaveConfig writes the current configuration to a file (useful for generating default configs)
func (c *Config) SaveConfig(filename string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file %s: %v", filename, err)
	}

	return nil
}

// GetDefaultConfig returns a default configuration structure
func GetDefaultConfig() *Config {
	return &Config{
		Modbus: ModbusConfig{
			Host:    "192.168.1.5:502",
			SlaveID: 1,
			Timeout: "5s",
		},
		MQTT: MQTTConfig{
			Broker:   "tcp://localhost:1883",
			ClientID: "modbusmqtt_parallel",
		},
		InfluxDB: []InfluxDBConfig{
			{
				Name:         "local",
				URL:          "http://localhost:8086",
				Token:        "",
				Organization: "your-org",
				Bucket:       "CoG",
				Timeout:      "5s",
			},
		},
		Logging: LoggingConfig{
			File:  "modbusmqtt.log",
			Debug: false,
		},
		Data: DataConfig{
			Path: "../../data",
		},
		Polling: PollingConfig{
			Interval: "1s",
		},
	}
}
