# Architecture

How the pieces fit together. Back to the [docs index](README.md).

## Full Pipeline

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

## Go Module Structure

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

## Data Flow — modbusmqtt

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

## Data Flow — rtuserver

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

## Shared Module — `go/pkg/`

Both binaries share a common Go module to eliminate duplication:

| Package | Contents |
|---------|----------|
| `pkg/types` | `RegisterDefinition`, `DecodedValue`, `MQTTValue`, `RTUState` |
| `pkg/logger` | `InitLogger`, `ErrorLogger`, `DebugLogger` |
| `pkg/csvloader` | `LoadRegisters(path)` — parses `name, address, type, scale` CSV |

The workspace is declared in `go/go.work` — run `go work sync` from `go/` after cloning.

## `modbusmqtt/` — Modbus TCP to MQTT + InfluxDB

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

## `rtuserver/` — MQTT to Modbus RTU Slave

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
