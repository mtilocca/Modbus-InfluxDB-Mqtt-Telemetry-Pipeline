// influxdb/influxdb.go
package influxdb

import (
	"context"
	"fmt"
	"time"

	logger "modbusmqtt/logger"
	modbustypes "modbusmqtt/types"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

type InfluxConfig struct {
	URL          string
	Token        string
	Organization string
	Bucket       string
	Timeout      time.Duration
}

type InfluxClient struct {
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
	config   InfluxConfig
}

// NewInfluxClient creates a new InfluxDB client
func NewInfluxClient(config InfluxConfig) (*InfluxClient, error) {
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}

	client := influxdb2.NewClient(config.URL, config.Token)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	health, err := client.Health(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to InfluxDB: %v", err)
	}

	if health.Status != "pass" {
		return nil, fmt.Errorf("InfluxDB health check failed: %s", health.Status)
	}

	writeAPI := client.WriteAPIBlocking(config.Organization, config.Bucket)

	logger.DebugLogger.Printf("✅ Successfully connected to InfluxDB at %s", config.URL)

	return &InfluxClient{
		client:   client,
		writeAPI: writeAPI,
		config:   config,
	}, nil
}

// WriteDecodedValues writes decoded modbus values to InfluxDB
func (ic *InfluxClient) WriteDecodedValues(segment string, values []modbustypes.DecodedValue) error {
	if len(values) == 0 {
		return nil
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), ic.config.Timeout)
	defer cancel()

	// Create and write points for each value
	timestamp := time.Now()

	for _, val := range values {
		point := influxdb2.NewPoint(
			"modbus_data", // measurement name
			map[string]string{ // tags
				"name":    val.Name,
				"segment": segment,
			},
			map[string]interface{}{ // fields
				"value": val.Value,
			},
			timestamp,
		)

		// Write each point individually
		err := ic.writeAPI.WritePoint(ctx, point)
		if err != nil {
			return fmt.Errorf("failed to write point to InfluxDB: %v", err)
		}
	}

	logger.DebugLogger.Printf("📊 Wrote %d points to InfluxDB bucket '%s' in %s",
		len(values), ic.config.Bucket, time.Since(start))

	return nil
}

// WriteBatch writes multiple segments at once
func (ic *InfluxClient) WriteBatch(segmentValues map[string][]modbustypes.DecodedValue) error {
	if len(segmentValues) == 0 {
		return nil
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), ic.config.Timeout)
	defer cancel()

	timestamp := time.Now()
	totalValues := 0

	for segment, values := range segmentValues {
		for _, val := range values {
			point := influxdb2.NewPoint(
				"modbus_data",
				map[string]string{
					"name":    val.Name,
					"segment": segment,
				},
				map[string]interface{}{
					"value": val.Value,
				},
				timestamp,
			)

			// Write each point individually
			err := ic.writeAPI.WritePoint(ctx, point)
			if err != nil {
				return fmt.Errorf("failed to write point to InfluxDB: %v", err)
			}
			totalValues++
		}
	}

	logger.DebugLogger.Printf("📊 Batch wrote %d points from %d segments to InfluxDB in %s",
		totalValues, len(segmentValues), time.Since(start))

	return nil
}

// Close closes the InfluxDB client
func (ic *InfluxClient) Close() {
	if ic.client != nil {
		ic.client.Close()
		logger.DebugLogger.Printf("🔌 InfluxDB client closed")
	}
}
