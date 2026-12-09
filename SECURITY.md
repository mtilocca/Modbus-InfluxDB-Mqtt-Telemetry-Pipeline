# Security Policy

## Supported versions

| Version | Supported |
|---------|-----------|
| latest `0.x` release | yes |
| older releases | no: upgrade to the latest |
| `main` | best effort |

## Reporting a vulnerability

Please do **not** open a public issue. Use GitHub's private vulnerability
reporting ("Security" tab → "Report a vulnerability") on this repository.

Include the affected version or commit, a description, reproduction steps and
the impact you expect. Expect an acknowledgement within 5 working days.

## Deployment notes

- Config files hold InfluxDB tokens: keep them out of git (they are gitignored) and use least-privilege tokens scoped to one bucket.
- Modbus has no authentication or encryption; keep devices on an isolated network or VPN.
- The MQTT client connects without TLS by default (`tcp://`); use `ssl://` and a broker with authentication outside trusted networks.
