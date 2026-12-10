# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/). While the version is `0.x`,
configuration keys and behaviour may still change; every such change is listed here.

## [Unreleased]

## [0.2.0] - 2026-12-10

### Added
- `.deb` packages for `modbusmqtt` and `rtuserver` (amd64, arm64, armhf), attached to each release. They install a systemd unit (not enabled), a config in `/etc/modbus-pipeline/` that survives upgrades, and a dedicated system user.
- Manual release runs on a tag now have a `publish` switch (off = dry run).

## [0.1.0] - 2026-12-10

First public release: the Modbus → MQTT → InfluxDB pipeline (`modbusmqtt`, `rtuserver`), now with multi-arch Docker images, static binaries and CI.

### Added
- Multi-stage, multi-arch `docker/Dockerfile` (amd64, arm64, armv7) for both services.
- GitHub Actions: CI (gofmt, vet, tests, cross-compile, Docker build) and a tag-driven release workflow (binaries, GHCR images, GitHub Release).
- `deploy/docker/docker-compose.yml` and example configs.
- `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `LICENSE` (Apache-2.0).

### Changed
- Repository restructured: documentation split into `docs/`, Python tools under `tools/`, systemd units under `deploy/systemd/`, legacy Telegraf files under `contrib/telegraf/`.
- Docker images now compile from source instead of copying prebuilt binaries, run as a non-root user and read config from `/app/config/config.json`.

### Removed
- Prebuilt binaries and a live `config.json` are no longer tracked in git.

[Unreleased]: https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline/releases/tag/v0.1.0
