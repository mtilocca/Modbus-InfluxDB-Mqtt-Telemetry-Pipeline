# Configuration

All settings live in JSON files, so no recompilation is needed. Back to the [docs index](README.md).

Both binaries read a JSON file (`-config path`, default `config.json`). `config.json` is gitignored; copy the example and fill in your values. Run `modbusmqtt -generate-config` to write a default file.

## modbusmqtt — `go/src/modbusmqtt/config.json.example`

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

## rtuserver — `go/src/rtuserver/config.json.example`

```json
{
  "serial":  { "port": "/dev/ttyRS485_A", "baud": 115200, "slaveId": 1 },
  "mqtt":    { "broker": "tcp://localhost:1883", "clientId": "modbus-rtu-server", "topic": "modbus/segment1" },
  "data":    { "registerFile": "../../data/segment1.csv" },
  "logging": { "file": "rtu.log", "debug": false }
}
```
