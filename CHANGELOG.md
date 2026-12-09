# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/). While the version is `0.x`,
configuration keys and behaviour may still change; every such change is listed here.

## [Unreleased]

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
