// Package mqtt_setup subscribes to an MQTT topic and writes incoming values
// into the shared RTUState, keeping the RTU server registers up to date.
package mqtt_setup

import (
	"encoding/json"

	"modpipeline.local/pkg/logger"
	"modpipeline.local/pkg/types"

	"rtuserver/rtu_server"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// StartMqttClient connects to the MQTT broker and subscribes to topic.
// All three connection parameters are taken from config — nothing is hardcoded.
func StartMqttClient(state *types.RTUState, broker, clientID, topic string) {
	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetAutoReconnect(true)

	opts.OnConnect = func(c mqtt.Client) {
		logger.DebugLogger.Printf("✅ Connected to MQTT broker at %s", broker)
		token := c.Subscribe(topic, 0, func(_ mqtt.Client, msg mqtt.Message) {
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
		logger.DebugLogger.Printf("📡 Subscribed to topic: %s", topic)
	}

	opts.OnConnectionLost = func(_ mqtt.Client, err error) {
		logger.DebugLogger.Printf("⚠️ MQTT connection lost: %v", err)
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		logger.ErrorLogger.Fatalf("❌ MQTT connection failed: %v", token.Error())
	}
}
