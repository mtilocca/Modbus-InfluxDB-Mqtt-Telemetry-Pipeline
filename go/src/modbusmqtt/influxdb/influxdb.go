// influxdb/influxdb.go — InfluxDB v2 write client for modbusmqtt.
package influxdb

import (
	"context"
	"fmt"
	"time"

	"modpipeline.local/pkg/logger"
	"modpipeline.local/pkg/types"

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

// NewInfluxClient creates and health-checks a new InfluxDB client.
func NewInfluxClient(config InfluxConfig) (*InfluxClient, error) {
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}

	client := influxdb2.NewClient(config.URL, config.Token)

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

	return &InfluxClient{client: client, writeAPI: writeAPI, config: config}, nil
}

// WriteBatch writes multiple segments to InfluxDB in a single context.
func (ic *InfluxClient) WriteBatch(segmentValues map[string][]types.DecodedValue) error {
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
				map[string]string{"name": val.Name, "segment": segment},
				map[string]interface{}{"value": val.Value},
				timestamp,
			)
			if err := ic.writeAPI.WritePoint(ctx, point); err != nil {
				return fmt.Errorf("failed to write point to InfluxDB: %v", err)
			}
			totalValues++
		}
	}

	logger.DebugLogger.Printf("📊 Batch wrote %d points from %d segments to InfluxDB in %s",
		totalValues, len(segmentValues), time.Since(start))
	return nil
}

// Close closes the InfluxDB client connection.
func (ic *InfluxClient) Close() {
	if ic.client != nil {
		ic.client.Close()
		logger.DebugLogger.Printf("🔌 InfluxDB client closed")
	}
}
