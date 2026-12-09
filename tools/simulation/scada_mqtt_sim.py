import pandas as pd
import json
import random
import time
import paho.mqtt.client as mqtt


# csv path
csv_path = "../../data/segment1.csv"
df = pd.read_csv(csv_path)

# MQTT Setup
broker_address = "127.0.0.1"
topic = "modbus/segment1"
client = mqtt.Client()
client.connect(broker_address)

# Helper to generate random and scaled value
def generate_scaled_value(row):
    if row["type"] == "int16":
        raw_value = random.randint(1, 32767)
    elif row["type"] == "float32":
        raw_value = random.uniform(1.0, 1000.0)
    else:
        raw_value = 0
    return round(raw_value / row["scale"], 3) if row["scale"] != 1.0 else round(raw_value, 3)

# Main loop: publish all values in a single JSON list
def publish_chunked_json():
    while True:
        payload_list = []
        for _, row in df.iterrows():
            payload_list.append({
                "name": row["name"],
                "value": generate_scaled_value(row)
            })
        client.publish(topic, json.dumps(payload_list))
        time.sleep(1)

if __name__ == "__main__":
    publish_chunked_json()