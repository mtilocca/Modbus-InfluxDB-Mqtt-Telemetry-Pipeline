# Modbus-Mqtt-Influx-Telemtry Pipeline Project

## 1. Background and Overview

Modbus-Mqtt-Influx-Telemtry Pipeline is an industrial edge-to-cloud platform that bridges legacy Modbus-based devices with modern cloud services. Designed for systems like Battery Energy Storage Systems (BESS), it combines:

- Real-time Modbus TCP/RTU data acquisition
- MQTT-based data publishing
- Cloud and local storage using InfluxDB
- Local processing on embedded Linux devices such as the i.MX8

The backend is developed in Go to maximize performance, concurrency, and modularity. CSV-based configuration makes the system dynamically reconfigurable and scalable.

---

## 2. Modbus Input Preprocessing

The `config/utils/` directory provides preprocessing tools to transform full Modbus maps into lean, segment-optimized register files:

- `full_modbus_map.csv`: Master register dump from Modbus devices
- `input_map.csv`: List of desired variables to retain
- `filtered_modbus_map.csv`: Output of filtered relevant registers
- `main_csv_processing.py`: Main filtering and transformation script
- `ModbusCSVAdvanced.py` & `ModbusCSVTelegrafBase.py`: Tools for splitting, scaling, and segmenting registers for Telegraf or Go ingestion

These tools enable segment-wise optimization, simplifying Modbus block polling and MQTT topic separation.

---

## 3. Golang Backend Architecture

The `go` directory includes:

### `modbusmqtt/`: Modbus TCP to MQTT Bridge

Handles Modbus TCP polling and MQTT publishing:

- Concurrent polling of up to 4500 registers in 750-register chunks
- Handles int16 and float32 decoding with scaling
- Publishes to MQTT in `{ "name": "var", "value": val }` format

**Structure:**

- `main.go`: Launches Modbus pollers and MQTT publishers
- `modbus/modbus.go`: Polls and decodes Modbus data
- `mqtt/mqtt.go`: Publishes values to MQTT topics
- `types/types.go`: Data models for registers and decoded values
- `logger/logger.go`: Debug and error logging with file-based output

### `rtuserver/`: Modbus RTU Server

Implements a full-featured Modbus RTU slave over RS-485:

- Uses `segment1.csv` to define register layout
- Updates registers dynamically from MQTT or simulation
- Responds to Modbus function codes FC=3 (Read Holding Registers), FC=6 (Write Single Register), and FC=16 (Write Multiple Registers)

**Modules:**

- `main.go`: Initializes logger, loads register definitions, starts MQTT client and RTU server
- `rtu_server/rtu_server.go`: Implements Modbus RTU handling (read/write, CRC, float encoding)
- `mqtt_setup/mqtt_setup.go`: Subscribes to MQTT and updates internal registers
- `data/data.go`: Loads register mappings from CSV
- `types/types.go`: Defines shared RTU state, including synchronized register map
- `logger/logger.go`: Centralized logging module for debug and error logs

**Features:**

- Float32 and Int16 support
- Scalable and segment-aware register mapping
- Thread-safe shared memory using mutex
- Periodic random simulation mode for offline testing
- Pointer-based modular state management for MQTT ↔ RTU sync

**Running the RTU Server:**

```bash
cd go/src/rtuserver
go build -o rtuserver
./rtuserver
```

Cross-compilation for Embedded Linux ARM64:

```bash
GOOS=linux GOARCH=arm64 go build -o rtuserver
```

**Serial Port:** The RTU server defaults to `/dev/ttyRS485_A` at `115200-8N1`. Adjust `serial.Config` in `rtu_server.go` if needed.

**CSV Location:** CSV file must reside at `data/segment1.csv` relative to the project root.

---

## 4. Telegraf & InfluxDB Integration (Local and Azure)

The `telegraf/` and `docs/` directories include configuration files for integrating the system with InfluxDB:

- `telegraf.conf`: MQTT input & InfluxDB output for both local and cloud deployments
- `telegraf_start.sh` & `telegraf_start.service`: Shell script and systemd unit file for automatic startup
- `influx_cheatsheet.txt`: Useful queries and syntax for debugging

### Accessing InfluxDB

- **Local**: [http://localhost:8086](http://localhost:8086)
- **Remote over VPN**: e.g., [http://192.168.1.12:8086](http://192.168.1.12:8086)

Use the InfluxDB UI to query metrics and visualize data collected from the edge.

---

## 5. Summary: Modular Edge-to-Cloud Pipeline

```mermaid
graph TD
A(Modbus TCP/RTU Devices) --> B(Golang Backend)
B -->|MQTT JSON| C(Telegraf Collector)
B -->|MQTT JSON| F(Modbus RTU Server)
F --> G(Modbus RTU Slave)
C --> D(InfluxDB - Local or Azure)
D --> E(Grafana or Custom UI)
```
## 6. Dockerization and CI/CD Automation

To streamline deployment to embedded edge devices (e.g., i.MX8), we containerized both backend components:

### Dockerized Services

- **modbusmqtt**: Modbus TCP to MQTT bridge  
- **rtuserver**: MQTT to Modbus RTU slave server

### Dockerfiles

Each component uses a minimal `alpine:3.20` base image with the Go binary copied in. This ensures lightweight images suitable for low-resource environments.

### GitHub Container Registry (GHCR)

Images are pushed to:


Images are linked to this repository and visible in the Packages section of your container registry.

### Build and Push Example

Replace `your-org` with your GitHub username or organization:

```bash
docker build -f dockerfile \
  -t ghcr.io/your-org/modbus-influxdb-mqtt-telemetry-pipeline/modbusmqtt:v1.1 \
  --label org.opencontainers.image.source="https://github.com/your-org/modbus-influxdb-mqtt-telemetry-pipeline" \
  .

docker push ghcr.io/your-org/modbus-influxdb-mqtt-telemetry-pipeline/modbusmqtt:v1.1
