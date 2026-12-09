# InfluxDB access

Back to the [docs index](README.md).

InfluxDB writes are performed directly by `modbusmqtt` — no Telegraf required.

| Endpoint | URL |
|----------|-----|
| Local | `http://localhost:8086` |
| Remote (VPN) | `http://192.168.x.x:8086` |
| Cloud | Configured in `config.json` influxdb array |

Use the InfluxDB UI or the cheatsheet at [influxdb-cheatsheet.md](influxdb-cheatsheet.md) to query and visualise data.
