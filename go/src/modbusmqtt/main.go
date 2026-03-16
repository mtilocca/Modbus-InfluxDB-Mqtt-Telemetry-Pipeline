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
	modbuscustom "modbusmqtt/modbus"
	modbusmqttclient "modbusmqtt/mqtt"

	"modpipeline.local/pkg/csvloader"
	"modpipeline.local/pkg/logger"
	"modpipeline.local/pkg/types"

	modbuslib "github.com/goburrow/modbus"
)

func main() {
	configFile := flag.String("config", "config.json", "Path to configuration file")
	generateConfig := flag.Bool("generate-config", false, "Generate a default configuration file and exit")
	flag.Parse()

	if *generateConfig {
		defaultConfig := appconfig.GetDefaultConfig()
		if err := defaultConfig.SaveConfig(*configFile); err != nil {
			// Logger not yet initialised; use standard log
			panic("failed to generate config: " + err.Error())
		}
		return
	}

	config, err := appconfig.LoadConfig(*configFile)
	if err != nil {
		panic("failed to load configuration: " + err.Error())
	}

	logger.InitLogger(config.Logging.File, config.Logging.Debug)
	logger.DebugLogger.Printf("🚀 Starting ModbusMQTT with config from %s", *configFile)

	pollingInterval, err := config.GetPollingInterval()
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Invalid polling interval: %v", err)
	}

	// Resolve data directory — default to "../../data" when not set in config
	dataPath := config.Data.Path
	if dataPath == "" {
		dataPath = "../../data"
	}

	entries, err := os.ReadDir(dataPath)
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to read data directory %s: %v", dataPath, err)
	}

	mqttClient := modbusmqttclient.InitMQTT(config.MQTT.Broker, config.MQTT.ClientID)

	var influxClients []*influxdbclient.InfluxClient
	for _, idbConfig := range config.InfluxDB {
		timeout, err := idbConfig.GetTimeout()
		if err != nil {
			logger.ErrorLogger.Printf("❌ Invalid timeout for InfluxDB '%s': %v", idbConfig.Name, err)
			continue
		}
		client, err := influxdbclient.NewInfluxClient(influxdbclient.InfluxConfig{
			URL:          idbConfig.URL,
			Token:        idbConfig.Token,
			Organization: idbConfig.Organization,
			Bucket:       idbConfig.Bucket,
			Timeout:      timeout,
		})
		if err != nil {
			logger.ErrorLogger.Printf("❌ Failed to connect to InfluxDB '%s' (%s): %v", idbConfig.Name, idbConfig.URL, err)
			continue
		}
		influxClients = append(influxClients, client)
		defer client.Close()
		logger.DebugLogger.Printf("✅ Connected to InfluxDB '%s' at %s", idbConfig.Name, idbConfig.URL)
	}

	if len(influxClients) == 0 {
		logger.ErrorLogger.Printf("⚠️  No InfluxDB clients available — continuing with MQTT only")
	}

	// Load register definitions from every CSV in the data directory
	segmentMap := make(map[string][]types.RegisterDefinition)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".csv") {
			continue
		}
		path := filepath.Join(dataPath, entry.Name())
		defs, err := csvloader.LoadRegisters(path)
		if err != nil {
			logger.ErrorLogger.Printf("❌ CSV load error (%s): %v", entry.Name(), err)
			continue
		}
		logger.DebugLogger.Printf("✅ Loaded %d register definitions from %s", len(defs), entry.Name())
		segmentMap[entry.Name()] = defs
	}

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

	mutex := &sync.Mutex{}

	for {
		start := time.Now()

		segmentValues := make(map[string][]types.DecodedValue)
		var segmentMutex sync.Mutex

		var wg sync.WaitGroup
		for filename, defs := range segmentMap {
			wg.Add(1)
			go func(filename string, defs []types.RegisterDefinition) {
				defer wg.Done()

				topic := strings.TrimSuffix(filename, ".csv")
				values, err := modbuscustom.DecodeRegisters(client, defs, mutex)
				if err != nil {
					logger.ErrorLogger.Printf("❌ Decode error (%s): %v", filename, err)
					return
				}

				segmentMutex.Lock()
				segmentValues[topic] = values
				segmentMutex.Unlock()

				logger.DebugLogger.Printf("📤 Publishing %d values to topic modbus/%s", len(values), topic)
				modbusmqttclient.PublishDecodedValues(mqttClient, "modbus/"+topic, convertDecodedValues(values))
			}(filename, defs)
		}
		wg.Wait()

		// Write to all InfluxDB instances in parallel
		var influxWg sync.WaitGroup
		for i, influxClient := range influxClients {
			influxWg.Add(1)
			go func(c *influxdbclient.InfluxClient, id int) {
				defer influxWg.Done()
				if err := c.WriteBatch(segmentValues); err != nil {
					logger.ErrorLogger.Printf("❌ InfluxDB write error (client #%d): %v", id+1, err)
				}
			}(influxClient, i)
		}
		influxWg.Wait()

		totalPoints := 0
		for _, v := range segmentValues {
			totalPoints += len(v)
		}
		logger.DebugLogger.Printf("⏱️ Cycle: %d points across %d segments in %s",
			totalPoints, len(segmentValues), time.Since(start))

		time.Sleep(pollingInterval)
	}
}

func convertDecodedValues(values []types.DecodedValue) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(values))
	for _, v := range values {
		result = append(result, map[string]interface{}{"name": v.Name, "value": v.Value})
	}
	return result
}
