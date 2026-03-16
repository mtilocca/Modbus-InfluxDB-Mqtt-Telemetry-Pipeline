package main

import (
	"flag"
	"log"

	rtuconfig "rtuserver/config"
	"rtuserver/data"
	"rtuserver/mqtt_setup"
	"rtuserver/rtu_server"

	"modpipeline.local/pkg/logger"
	"modpipeline.local/pkg/types"
)

func main() {
	configFile := flag.String("config", "config.json", "Path to configuration file")
	flag.Parse()

	cfg, err := rtuconfig.LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	logger.InitLogger(cfg.Logging.File, cfg.Logging.Debug)
	logger.DebugLogger.Printf("🚀 Starting RTU Server with config from %s", *configFile)

	state := types.NewRTUState(0)

	if err := data.LoadRegisterDefinition(cfg.Data.RegisterFile, state); err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to load register definitions: %v", err)
	}

	go mqtt_setup.StartMqttClient(state, cfg.MQTT.Broker, cfg.MQTT.ClientID, cfg.MQTT.Topic)

	rtu_server.StartRTUServer(state, cfg.Serial.Port, cfg.Serial.Baud, cfg.Serial.SlaveID)
}
