package mqtt

import (
	"encoding/json"
	"time"

	"modpipeline.local/pkg/logger"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func InitMQTT(broker string, clientID string) mqtt.Client {
	opts := mqtt.NewClientOptions().AddBroker(broker).SetClientID(clientID)
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		logger.ErrorLogger.Fatalf("❌ MQTT connection failed: %v", token.Error())
	}
	logger.DebugLogger.Printf("✅ Successfully connected to MQTT broker.")
	return client
}

func PublishDecodedValues(client mqtt.Client, topic string, values []map[string]interface{}) {
	start := time.Now()

	for _, val := range values {
		payload, err := json.Marshal(val)
		if err != nil {
			logger.ErrorLogger.Printf("❌ JSON marshal error: %v", err)
			continue
		}
		token := client.Publish(topic, 0, false, payload)
		token.Wait()
	}

	logger.DebugLogger.Printf("📡 Published %d values to topic %s in %s", len(values), topic, time.Since(start))
}
