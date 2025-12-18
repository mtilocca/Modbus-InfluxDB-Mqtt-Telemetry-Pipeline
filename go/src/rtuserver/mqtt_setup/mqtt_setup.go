package mqtt_setup

import (
	"encoding/json"

	"rtuserver/logger"
	"rtuserver/rtu_server"
	"rtuserver/types"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func StartMqttClient(state *types.RTUState) {
	opts := mqtt.NewClientOptions().
		AddBroker("tcp://localhost:1883").
		SetClientID("modbus-rtu-server").
		SetAutoReconnect(true)

	opts.OnConnect = func(c mqtt.Client) {
		logger.DebugLogger.Println("✅ Connected to Mosquitto MQTT broker")
		token := c.Subscribe("modbus/segment1", 0, func(client mqtt.Client, msg mqtt.Message) {
			logger.DebugLogger.Printf("📥 Received MQTT message on topic '%s'", msg.Topic())

			var payload []types.MQTTValue
			if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
				logger.DebugLogger.Printf("❌ Failed to parse JSON payload: %v", err)
				return
			}

			state.Mutex.Lock()
			defer state.Mutex.Unlock()

			for _, item := range payload {
				addr, exists := (*state.NameToAddressMap)[item.Name]
				if !exists {
					logger.DebugLogger.Printf("⚠️ Unknown register name: %s", item.Name)
					continue
				}

				scale := (*state.ScalingFactors)[addr]
				if scale == 0.0 {
					scale = 1.0
				}

				if (*state.AddressTypeMap)[addr] == "float32" && addr+1 < len(*state.HoldingRegs) {
					scaled := float32(item.Value * scale)
					rtu_server.WriteFloat32ToRegisters(state, addr, scaled)
					logger.DebugLogger.Printf("📡 Float register [%d,%d] set to %f (scaled)", addr, addr+1, scaled)
				} else {
					scaled := int16(item.Value * scale)
					(*state.HoldingRegs)[addr] = scaled
					logger.DebugLogger.Printf("📡 Int register [%d] set to %d (scaled)", addr, scaled)
				}
			}
		})

		if token.Wait() && token.Error() != nil {
			logger.ErrorLogger.Fatalf("❌ MQTT subscribe error: %v", token.Error())
		}
		logger.DebugLogger.Println("📡 Subscribed to topic: modbus/segment1")
	}

	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		logger.DebugLogger.Printf("⚠️ MQTT connection lost: %v", err)
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		logger.ErrorLogger.Fatalf("❌ MQTT connection failed: %v", token.Error())
	}
}
