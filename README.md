<!-- markdownlint-disable MD033 MD041 -->
<p align="center">
  <img src="docs/assets/logo.svg" alt="Modbus telemetry pipeline logo" width="200">
</p>

<h1 align="center">Modbus → MQTT → InfluxDB Telemetry Pipeline</h1>

<p align="center">
  <a href="https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/releases/latest"><img alt="latest release" src="https://img.shields.io/github/v/release/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline?label=release"></a>
  <a href="#license"><img alt="license: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <img alt="Go 1.22+" src="https://img.shields.io/badge/go-1.22%2B-00ADD8?logo=go">
  <img alt="MQTT" src="https://img.shields.io/badge/MQTT-3.1.1-660066?logo=mqtt">
  <img alt="InfluxDB v2" src="https://img.shields.io/badge/InfluxDB-v2-22ADF6?logo=influxdb">
  <br>
  <img alt="targets" src="https://img.shields.io/badge/targets-amd64%20%C2%B7%20arm64%20%C2%B7%20armv7-informational">
  <img alt="docker image about 15 MB" src="https://img.shields.io/badge/image-~15%20MB-brightgreen">
  <img alt="0.x preview" src="https://img.shields.io/badge/stage-0.x%20preview-yellow">
</p>

<p align="center">
  <b>Lightweight Modbus TCP/RTU telemetry for embedded Linux: poll devices, publish to MQTT, write to InfluxDB.</b>
</p>

An edge-to-cloud pipeline that bridges legacy Modbus devices with modern
infrastructure. Two small Go binaries, configured entirely by JSON and CSV
register maps, built for gateways such as the i.MX8. Typical uses are battery
energy storage systems (BESS), smart-grid monitoring and SCADA integration.

> [!NOTE]
> **Preview.** The pipeline runs in production-style deployments but is
> versioned `0.x`: configuration keys may still change between releases (the
> [changelog](CHANGELOG.md) lists every change).

## Why this pipeline

- **No middleware.** `modbusmqtt` writes straight to InfluxDB v2 (local and
  cloud, in parallel) and to MQTT; no Telegraf needed.
- **Config, not code.** Register maps are CSV, settings are JSON. Change the
  device, not the binary.
- **Small and portable.** Static Go binaries, `.deb` packages and ~15 MB multi-arch
  Docker images for amd64, arm64 and armv7.
- **Efficient polling.** Contiguous registers are batched into blocks of up to
  125, and segments are polled concurrently.
- **Both directions.** `rtuserver` feeds MQTT values back out as a Modbus RTU
  slave over RS-485 for legacy PLC/SCADA equipment.

## Components

| Binary | Role |
|--------|------|
| [`modbusmqtt`](go/src/modbusmqtt) | Polls Modbus TCP servers, decodes `int16` / `uint16` / `float32` with scaling, publishes JSON to MQTT and writes to InfluxDB |
| [`rtuserver`](go/src/rtuserver) | Subscribes to MQTT and serves the values as a Modbus RTU slave (FC 3 / 6 / 16) |

```mermaid
graph LR
    A[Modbus TCP devices] -->|TCP/502| B[modbusmqtt]
    B -->|JSON| C[MQTT broker]
    B -->|write API| D[(InfluxDB local)]
    B -->|write API| E[(InfluxDB cloud)]
    C --> F[rtuserver]
    F -->|RS-485 RTU| G[Modbus RTU devices]
```

More in [docs/architecture.md](docs/architecture.md).

## Install

**Docker** (amd64, arm64, armv7):

```bash
docker pull ghcr.io/mtilocca/modbusmqtt:latest
docker pull ghcr.io/mtilocca/rtuserver:latest
```

**Debian / Ubuntu**: `sudo apt install ./modbusmqtt_<version>_arm64.deb` (packages for amd64, arm64, armhf; see [deployment](docs/deployment.md#debian--ubuntu-packages-deb)).

**Static binaries** and `SHA256SUMS` are attached to each
[release](https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/releases/latest).

**From source** (Go 1.22+):

```bash
git clone https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline && cd Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/go
go build -o modbusmqtt ./src/modbusmqtt
go build -o rtuserver  ./src/rtuserver
```

## Quick start

```bash
cp deploy/docker/config/modbusmqtt.json.example deploy/docker/config/modbusmqtt.json
# edit: Modbus host, MQTT broker, InfluxDB url / token / org / bucket
docker compose -f deploy/docker/docker-compose.yml up -d
```

No Modbus device handy? `tools/simulation/scada_mqtt_sim.py` publishes random
values on `modbus/segment1` for testing `rtuserver` and your dashboards.

## Configuration

Each binary takes a JSON file via `-config`. Minimal `modbusmqtt` example:

```json
{
  "modbus":   { "host": "192.168.1.5:502", "slaveId": 1, "timeout": "5s" },
  "mqtt":     { "broker": "tcp://localhost:1883", "clientId": "modbusmqtt" },
  "influxdb": [{ "name": "local", "url": "http://localhost:8086", "token": "your-token",
                 "organization": "your-org", "bucket": "your-bucket", "timeout": "5s" }],
  "data":     { "path": "data" },
  "polling":  { "interval": "1s" }
}
```

Full reference: [docs/configuration.md](docs/configuration.md). Register maps:
[docs/register-maps.md](docs/register-maps.md).

## Repository layout

| Path | Contents |
|------|----------|
| `go/` | Go workspace: `pkg/` (shared), `src/modbusmqtt`, `src/rtuserver` |
| `data/` | CSV register maps |
| `docker/` | Multi-stage, multi-arch `Dockerfile` for both services |
| `packaging/` | `.deb` definitions (nfpm), systemd units, maintainer scripts |
| `deploy/` | Compose file, example configs, systemd units |
| `tools/` | Python register-map preprocessing and a MQTT simulator |
| `contrib/` | Legacy Telegraf setup (kept for reference) |
| `docs/` | Documentation |

## Documentation

See the [docs index](docs/README.md): [architecture](docs/architecture.md),
[configuration](docs/configuration.md), [deployment](docs/deployment.md),
[register maps](docs/register-maps.md), [InfluxDB](docs/influxdb.md).

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md)
and the [code of conduct](CODE_OF_CONDUCT.md).

## Security

Report vulnerabilities privately; see [SECURITY.md](SECURITY.md). Never commit
`config.json` files: they hold InfluxDB tokens and are gitignored.

## License

Apache-2.0. See [LICENSE](LICENSE).
