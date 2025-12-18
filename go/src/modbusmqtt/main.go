package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	appconfig "modbusmqtt/config"
	influxdbclient "modbusmqtt/influxdb"
	logger "modbusmqtt/logger"
	modbuscustom "modbusmqtt/modbus"
	modbusmqttclient "modbusmqtt/mqtt"
	modbustypes "modbusmqtt/types"

	modbuslib "github.com/goburrow/modbus"
)

func main() {
	// Command line flags
	configFile := flag.String("config", "config.json", "Path to configuration file")
	generateConfig := flag.Bool("generate-config", false, "Generate a default configuration file and exit")
	flag.Parse()

	// Generate default config if requested
	if *generateConfig {
		defaultConfig := appconfig.GetDefaultConfig()
		if err := defaultConfig.SaveConfig(*configFile); err != nil {
			logger.ErrorLogger.Fatalf("❌ Failed to generate config file: %v", err)
		}
		logger.DebugLogger.Printf("✅ Generated default configuration file: %s", *configFile)
		return
	}

	// Load configuration
	config, err := appconfig.LoadConfig(*configFile)
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to load configuration: %v", err)
	}

	// Initialize logger with config settings
	logger.InitLogger(config.Logging.File, config.Logging.Debug)
	logger.DebugLogger.Printf("🚀 Starting ModbusMQTT with config from %s", *configFile)

	// Get polling interval
	pollingInterval, err := config.GetPollingInterval()
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Invalid polling interval: %v", err)
	}

	// discover all CSV segments
	basePath := "./data"
	entries, err := os.ReadDir(basePath)
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to read data directory: %v", err)
	}

	// single shared MQTT client
	mqttClient := modbusmqttclient.InitMQTT(config.MQTT.Broker, config.MQTT.ClientID)

	// InfluxDB clients from configuration
	var influxClients []*influxdbclient.InfluxClient
	for _, idbConfig := range config.InfluxDB {
		timeout, err := idbConfig.GetTimeout()
		if err != nil {
			logger.ErrorLogger.Printf("❌ Invalid timeout for InfluxDB '%s': %v", idbConfig.Name, err)
			continue
		}

		influxConfig := influxdbclient.InfluxConfig{
			URL:          idbConfig.URL,
			Token:        idbConfig.Token,
			Organization: idbConfig.Organization,
			Bucket:       idbConfig.Bucket,
			Timeout:      timeout,
		}

		client, err := influxdbclient.NewInfluxClient(influxConfig)
		if err != nil {
			logger.ErrorLogger.Printf("❌ Failed to connect to InfluxDB '%s' (%s): %v", idbConfig.Name, idbConfig.URL, err)
			continue
		}
		influxClients = append(influxClients, client)
		defer client.Close()
		logger.DebugLogger.Printf("✅ Connected to InfluxDB '%s' at %s", idbConfig.Name, idbConfig.URL)
	}

	if len(influxClients) == 0 {
		logger.ErrorLogger.Printf("⚠️  No InfluxDB clients available - continuing with MQTT only")
	} else {
		logger.DebugLogger.Printf("✅ Connected to %d InfluxDB instances", len(influxClients))
	}

	// load definitions from each CSV once
	segmentMap := make(map[string][]modbustypes.RegisterDefinition)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".csv") {
			continue
		}
		path := filepath.Join(basePath, entry.Name())
		defs, err := modbuscustom.LoadCSV(path)
		if err != nil {
			logger.ErrorLogger.Printf("❌ CSV load error (%s): %v", entry.Name(), err)
			continue
		}
		segmentMap[entry.Name()] = defs
	}

	// one shared Modbus TCP connection
	modbusTimeout, err := config.GetModbusTimeout()
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Invalid modbus timeout: %v", err)
	}

	handler := modbuslib.NewTCPClientHandler(config.Modbus.Host)
	handler.SlaveId = config.Modbus.SlaveID
	handler.Timeout = modbusTimeout
	if err := handler.Connect(); err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to connect to Modbus TCP server: %v", err)
	}
	defer handler.Close()
	client := modbuslib.NewClient(handler)

	// mutex to serialize all ReadHoldingRegisters calls
	mutex := &sync.Mutex{}

	for {
		start := time.Now()

		// collect all segment data for batch writing to InfluxDB
		segmentValues := make(map[string][]modbustypes.DecodedValue)
		var segmentMutex sync.Mutex

		var wg sync.WaitGroup
		for filename, defs := range segmentMap {
			wg.Add(1)

			go func(filename string, defs []modbustypes.RegisterDefinition) {
				defer wg.Done()

				topic := strings.TrimSuffix(filename, ".csv")
				values, err := modbuscustom.DecodeRegisters(client, defs, mutex)
				if err != nil {
					logger.ErrorLogger.Printf("❌ Decode error (%s): %v", filename, err)
					return
				}

				// Store for batch InfluxDB write
				segmentMutex.Lock()
				segmentValues[topic] = values
				segmentMutex.Unlock()

				// Publish to MQTT
				logger.DebugLogger.Printf("📤 Publishing %d values to topic %s", len(values), topic)
				modbusmqttclient.PublishDecodedValues(mqttClient, "modbus/"+topic, convertDecodedValues(values))

			}(filename, defs)
		}

		wg.Wait()

		// Write to all InfluxDB instances in parallel
		var influxWg sync.WaitGroup
		for i, influxClient := range influxClients {
			influxWg.Add(1)
			go func(client *influxdbclient.InfluxClient, clientID int) {
				defer influxWg.Done()
				if err := client.WriteBatch(segmentValues); err != nil {
					logger.ErrorLogger.Printf("❌ InfluxDB write error (client #%d): %v", clientID+1, err)
				}
			}(influxClient, i)
		}
		influxWg.Wait()

		elapsed := time.Since(start)
		totalPoints := 0
		for _, values := range segmentValues {
			totalPoints += len(values)
		}
		logger.DebugLogger.Printf("⏱️ Total time to process %d points across %d segments: %s",
			totalPoints, len(segmentValues), elapsed)

		time.Sleep(pollingInterval)
	}
}

func convertDecodedValues(values []modbustypes.DecodedValue) []map[string]interface{} {
	var result []map[string]interface{}
	for _, v := range values {
		result = append(result, map[string]interface{}{
			"name":  v.Name,
			"value": v.Value,
		})
	}
	return result
}
