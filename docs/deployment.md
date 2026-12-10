# Deployment

Back to the [docs index](README.md). Four ways to run the pipeline.

## Docker (recommended)

Multi-arch images (`linux/amd64`, `linux/arm64`, `linux/arm/v7`) are published to GHCR on every release:

| Image | Purpose |
|-------|---------|
| `ghcr.io/mtilocca/modbusmqtt` | Modbus TCP → MQTT + InfluxDB |
| `ghcr.io/mtilocca/rtuserver` | MQTT → Modbus RTU slave over RS-485 |

Images are Alpine-based (about 15 MB), run as a non-root user, and read their
config from `/app/config/config.json`. The default register map
(`data/segment1.csv`) is baked in at `/app/data`; mount your own over it to replace it.

```bash
cp deploy/docker/config/modbusmqtt.json.example deploy/docker/config/modbusmqtt.json
cp deploy/docker/config/rtuserver.json.example  deploy/docker/config/rtuserver.json
# edit both files: Modbus host, MQTT broker, InfluxDB URL/token/org/bucket

docker compose -f deploy/docker/docker-compose.yml up -d                  # modbusmqtt
docker compose -f deploy/docker/docker-compose.yml --profile rtu up -d    # + rtuserver
```

Pin a version with `IMAGE_TAG=0.1.0`. `rtuserver` needs the RS-485 device
passed through and its group added: set `SERIAL_GID` to
`stat -c %g /dev/ttyRS485_A`.

### Build the images yourself

```bash
docker build -f docker/Dockerfile --build-arg APP=modbusmqtt -t modbusmqtt .
docker build -f docker/Dockerfile --build-arg APP=rtuserver  -t rtuserver  .

# multi-arch
docker buildx build -f docker/Dockerfile --build-arg APP=modbusmqtt \
  --platform linux/amd64,linux/arm64,linux/arm/v7 -t ghcr.io/<you>/modbusmqtt:dev .
```

## Static binaries

Each GitHub Release attaches static binaries (`CGO_ENABLED=0`) for linux
amd64, arm64 and armv7, plus `SHA256SUMS`:

```bash
sha256sum -c SHA256SUMS --ignore-missing
./modbusmqtt-linux-arm64 -config /etc/modbus-pipeline/modbusmqtt.json
```

Or build from source (Go 1.22+):

```bash
cd go
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o modbusmqtt_arm64 ./src/modbusmqtt
```

## Debian / Ubuntu packages (.deb)

Each release attaches one package per service for `amd64`, `arm64` and `armhf`
(Debian 12+, Ubuntu 22.04+, and Debian-based embedded images such as i.MX8 Yocto/Debian):

```bash
sudo apt install ./modbusmqtt_0.2.0_arm64.deb ./rtuserver_0.2.0_arm64.deb
sudoedit /etc/modbus-pipeline/modbusmqtt.json     # Modbus host, MQTT broker, InfluxDB token...
sudo systemctl enable --now modbusmqtt
journalctl -u modbusmqtt -f
```

| Item | Location |
|------|----------|
| Binary | `/usr/bin/modbusmqtt`, `/usr/bin/rtuserver` |
| Config (kept on upgrade, mode 0640) | `/etc/modbus-pipeline/<service>.json` |
| Default register map | `/usr/share/<service>/data/segment1.csv` |
| systemd unit | `/lib/systemd/system/<service>.service` (installed, **not** enabled) |
| State and logs | `/var/lib/<service>/` |
| Runs as | system user `<service>` (`rtuserver` is also in `dialout` for the serial port) |

`apt remove` keeps your config; `apt purge` removes the config, state and user.
Verify downloads with `sha256sum -c SHA256SUMS --ignore-missing`.

## systemd by hand (embedded Linux)

Unit files are in [deploy/systemd/](../deploy/systemd/):

| Service | Purpose |
|---------|---------|
| `modbus_mqtt.service` | Runs `modbusmqtt` |
| `rtu_server.service` | Runs `rtuserver` |
| `gpio_enable.service` | Enables the RS-485 GPIO on boot (i.MX8 boards) |

The units expect the binaries in `/opt/modbus-pipeline/bin/`. Adjust paths for your layout.

```bash
sudo cp deploy/systemd/*.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now modbus_mqtt rtu_server gpio_enable
journalctl -u modbus_mqtt -f
```

## Releasing (maintainers)

1. Move the `Unreleased` entries in [CHANGELOG.md](../CHANGELOG.md) under a new `## [X.Y.Z]` heading.
2. `git tag vX.Y.Z && git push origin vX.Y.Z`.
3. The [release workflow](../.github/workflows/release.yml) builds the binaries, `.deb` packages and multi-arch images, pushes the images to GHCR and creates the GitHub Release.

Try it without publishing: Actions → Release → Run workflow (leave "publish" unticked). Run on a tag ref with "publish" ticked to publish a tag whose push didn't trigger the workflow.
