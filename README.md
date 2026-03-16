# Modbus-MQTT-InfluxDB Telemetry Pipeline

## 1. Background and Overview

This pipeline is an industrial edge-to-cloud platform that bridges legacy Modbus-based devices with modern cloud infrastructure. Designed for embedded Linux systems such as the i.MX8, it is suited for applications like Battery Energy Storage Systems (BESS), smart grid monitoring, and modern SCADA deployments.

Core capabilities:

- Real-time Modbus TCP/RTU data acquisition
- MQTT-based data publishing for SCADA integration
- Direct InfluxDB v2 writes (local and cloud) from the Go backend — no middleware required
- Modbus RTU slave emulation over RS-485 for downstream legacy devices
- Fully configurable via JSON files — no recompilation needed

The backend is written in Go for performance, concurrency, and low memory footprint on constrained hardware. CSV-based register maps make the system dynamically reconfigurable without touching code.

---

## 2. Architecture

### Full Pipeline

```mermaid
graph TD
    A[Modbus TCP Devices] -->|TCP/502| B[modbusmqtt - Go]
    B -->|MQTT JSON| C[MQTT Broker - Mosquitto]
    B -->|InfluxDB Write API| D[(InfluxDB Local)]
    B -->|InfluxDB Write API| E[(InfluxDB Cloud)]
    C -->|MQTT JSON| F[rtuserver - Go]
    F -->|RS-485 RTU| G[Modbus RTU Slave Devices]
    D --> H[Grafana / Custom UI]
    E --> H
```

### Go Module Structure

```mermaid
graph TD
    PKG[go/pkg - shared module]
    PKG --> TYPES[pkg/types - RegisterDefinition, DecodedValue, RTUState]
    PKG --> LOGGER[pkg/logger - shared logger]
    PKG --> CSV[pkg/csvloader - shared CSV loader]

    MQTT_APP[modbusmqtt binary]
    MQTT_APP --> PKG
    MQTT_APP --> MODBUS[modbus - Modbus TCP polling]
    MQTT_APP --> MQTTC[mqtt - MQTT publisher]
    MQTT_APP --> INFLUX[influxdb - InfluxDB writer]
    MQTT_APP --> CFG1[config - modbusmqtt config.json]

    RTU_APP[rtuserver binary]
    RTU_APP --> PKG
    RTU_APP --> DATA[data - CSV → RTUState loader]
    RTU_APP --> MQTTS[mqtt_setup - MQTT subscriber]
    RTU_APP --> RTUS[rtu_server - RTU slave handler]
    RTU_APP --> CFG2[config - rtuserver config.json]
```

### Data Flow — modbusmqtt

```mermaid
sequenceDiagram
    participant CSV as data/segment*.csv
    participant MB as Modbus TCP Device
    participant GO as modbusmqtt
    participant MQ as MQTT Broker
    participant IDB as InfluxDB

    GO->>CSV: Load register definitions at startup
    loop Every polling interval
        GO->>MB: ReadHoldingRegisters (≤125 regs/block)
        MB-->>GO: Raw register bytes
        GO->>GO: Decode + scale (int16/uint16/float32)
        GO->>MQ: Publish JSON per register
        GO->>IDB: WriteBatch (all segments, parallel clients)
    end
```

### Data Flow — rtuserver

```mermaid
sequenceDiagram
    participant CSV as data/segment1.csv
    participant MQ as MQTT Broker
    participant RTU as rtuserver
    participant DEV as RS-485 Master

    RTU->>CSV: Load register layout at startup
    RTU->>MQ: Subscribe to modbus/<topic>
    loop On MQTT message
        MQ-->>RTU: JSON payload [name, value]
        RTU->>RTU: Write to HoldingRegs (with scaling)
    end
    loop On RTU request
        DEV->>RTU: FC=03/06/16 over RS-485
        RTU-->>DEV: Register values + CRC
    end
```

---

## 3. Go Backend

### Shared Module — `go/pkg/`

Both binaries share a common Go module to eliminate duplication:

| Package | Contents |
|---------|----------|
| `pkg/types` | `RegisterDefinition`, `DecodedValue`, `MQTTValue`, `RTUState` |
| `pkg/logger` | `InitLogger`, `ErrorLogger`, `DebugLogger` |
| `pkg/csvloader` | `LoadRegisters(path)` — parses `name, address, type, scale` CSV |

The workspace is declared in `go/go.work` — run `go work sync` from `go/` after cloning.

### `modbusmqtt/` — Modbus TCP to MQTT + InfluxDB

Polls one or more Modbus TCP servers and writes every decoded value to both MQTT and InfluxDB simultaneously.

- Concurrent polling of multiple CSV register segments via goroutines
- Block-optimised reads: contiguous registers batched into ≤125-register blocks
- Decodes `int16`, `uint16`, and `float32` with per-register scaling
- Parallel writes to multiple InfluxDB instances (local + cloud)

**Structure:**

| File | Role |
|------|------|
| `main.go` | Orchestrates polling loop, MQTT and InfluxDB clients |
| `modbus/modbus.go` | Modbus TCP polling and register decoding |
| `mqtt/mqtt.go` | MQTT connection and JSON publish |
| `influxdb/influxdb.go` | InfluxDB v2 batch writer |
| `config/config.go` | JSON config loading and validation |

**Running:**

```bash
cd go/src/modbusmqtt
cp config.json.example config.json   # fill in your values
go run .
```

Cross-compile for ARM64:

```bash
GOOS=linux GOARCH=arm64 go build -o modbusmqtt_arm64
```

---

### `rtuserver/` — MQTT to Modbus RTU Slave

Subscribes to MQTT and exposes the received values as a Modbus RTU slave over RS-485. Useful for feeding data back into legacy PLC/SCADA systems.

- Supports FC=3 (Read Holding Registers), FC=6 (Write Single), FC=16 (Write Multiple)
- `float32` and `int16` register types with per-register scaling
- Thread-safe shared register map (mutex-protected)
- Simulation mode: generates random register values when no MQTT is available

**Structure:**

| File | Role |
|------|------|
| `main.go` | Loads config, starts MQTT subscriber and RTU server |
| `rtu_server/rtu_server.go` | RTU slave: serial port, CRC, FC handlers |
| `mqtt_setup/mqtt_setup.go` | MQTT subscriber — writes values into RTUState |
| `data/data.go` | Loads CSV register definitions into RTUState |
| `config/config.go` | JSON config loading and validation |

**Running:**

```bash
cd go/src/rtuserver
cp config.json.example config.json   # fill in your values
go run .
```

Cross-compile for ARM64:

```bash
GOOS=linux GOARCH=arm64 go build -o rtuserver_arm64
```

**Serial port and slave ID are set in `config.json`** — no recompilation needed.

---

## 4. Configuration

Both binaries use a `config.json` file (gitignored). Copy the example and fill in your values:

### modbusmqtt — `go/src/modbusmqtt/config.json.example`

```json
{
  "modbus":   { "host": "192.168.1.5:502", "slaveId": 1, "timeout": "5s" },
  "mqtt":     { "broker": "tcp://localhost:1883", "clientId": "modbusmqtt" },
  "influxdb": [
    { "name": "local",  "url": "http://localhost:8086",            "token": "your-token", "organization": "your-org", "bucket": "your-bucket", "timeout": "5s"  },
    { "name": "cloud",  "url": "https://your-influxdb-cloud-url",  "token": "your-token", "organization": "your-org", "bucket": "your-bucket", "timeout": "10s" }
  ],
  "data":     { "path": "../../data" },
  "logging":  { "file": "modbusmqtt.log", "debug": false },
  "polling":  { "interval": "1s" }
}
```

### rtuserver — `go/src/rtuserver/config.json.example`

```json
{
  "serial":  { "port": "/dev/ttyRS485_A", "baud": 115200, "slaveId": 1 },
  "mqtt":    { "broker": "tcp://localhost:1883", "clientId": "modbus-rtu-server", "topic": "modbus/segment1" },
  "data":    { "registerFile": "../../data/segment1.csv" },
  "logging": { "file": "rtu.log", "debug": false }
}
```

---

## 5. Register Map Preprocessing

The `preprocessing/` directory contains Python tools to transform a full Modbus device map into lean, segment-optimised CSV files consumed by the Go binaries.

| File | Role |
|------|------|
| `data/full_modbus_map.csv` | Master register dump from the Modbus device |
| `data/input_map.csv` | Filter list — which registers to retain |
| `data/segment1.csv` | Canonical output — single source of truth for both binaries |
| `preprocessing/main_csv_processing.py` | Main filter and transform script |
| `preprocessing/ModbusCSVAdvanced.py` | Segment splitting and scaling |
| `preprocessing/ModbusCSVTelegrafBase.py` | Telegraf-compatible format output |

Run preprocessing:

```bash
cd preprocessing
python main_csv_processing.py
```

Output CSVs land in `data/` and are referenced by both `modbusmqtt` and `rtuserver` via their `config.json`.

---

## 6. InfluxDB Access

InfluxDB writes are performed directly by `modbusmqtt` — no Telegraf required.

| Endpoint | URL |
|----------|-----|
| Local | `http://localhost:8086` |
| Remote (VPN) | `http://192.168.x.x:8086` |
| Cloud | Configured in `config.json` influxdb array |

Use the InfluxDB UI or the cheatsheet at [docs/influx_cheatsheet.txt](docs/influx_cheatsheet.txt) to query and visualise data.

---

## 7. Dockerization

Both services are containerised using minimal `alpine:3.20` images.

```bash
# Copy and fill environment file
cp docker/.env.example docker/.env

# Build and run
docker compose --env-file docker/.env up --build
```

### Build and Push to GHCR

Replace `your-org` with your GitHub username or organisation:

```bash
docker build -f dockerfile \
  -t ghcr.io/your-org/modbus-influxdb-mqtt-telemetry-pipeline/modbusmqtt:v1.1 \
  --label org.opencontainers.image.source="https://github.com/your-org/modbus-influxdb-mqtt-telemetry-pipeline" \
  .

docker push ghcr.io/your-org/modbus-influxdb-mqtt-telemetry-pipeline/modbusmqtt:v1.1
```

---

## 8. Systemd Services

Production deployment on embedded Linux uses systemd units in `services/services_automation/`:

| Service | Purpose |
|---------|---------|
| `modbus_mqtt.service` | Runs `modbusmqtt` binary |
| `rtu_server.service` | Runs `rtuserver` binary |
| `gpio_enable.service` | Enables RS-485 GPIO on boot |

Install:

```bash
sudo cp services/services_automation/*.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable modbus_mqtt rtu_server gpio_enable
sudo systemctl start modbus_mqtt rtu_server gpio_enable
```
