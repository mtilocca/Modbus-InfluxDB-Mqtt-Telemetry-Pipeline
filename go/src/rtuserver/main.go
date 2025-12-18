package main

import (
	"rtuserver/data"
	"rtuserver/logger"
	"rtuserver/mqtt_setup"
	"rtuserver/rtu_server"
	"rtuserver/types"
)

func main() {
	// Initialize logger with file and debug flag
	logger.InitLogger("rtu.log", false)

	// Create shared RTU state
	state := types.NewRTUState(0)

	// Load register definitions from CSV
	err := data.LoadRegisterDefinition("data/segment1.csv", state)
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to load register definitions: %v", err)
	}

	// Start MQTT client (subscriber)
	go mqtt_setup.StartMqttClient(state)

	// Start Modbus RTU server
	rtu_server.StartRTUServer(state)
}
