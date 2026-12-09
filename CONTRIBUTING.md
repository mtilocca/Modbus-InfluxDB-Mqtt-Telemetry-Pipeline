# Contributing

Thanks for helping. Docs live in [docs/](docs/README.md).

## Development setup

You need Go 1.22+ (and Python 3.10+ with `pandas` for the tools). The Go code is a
[workspace](https://go.dev/doc/tutorial/workspaces) in `go/`.

```bash
cd go
go vet ./pkg/... ./src/modbusmqtt/... ./src/rtuserver/...
go test -race ./pkg/... ./src/modbusmqtt/... ./src/rtuserver/...
gofmt -l .        # must print nothing

cd src/modbusmqtt
cp config.json.example config.json   # gitignored; fill in your values
go run .
```

Build the Docker images from the repository root:

```bash
docker build -f docker/Dockerfile --build-arg APP=modbusmqtt -t modbusmqtt .
```

## Pull requests

- Keep changes focused; add tests where the code is testable.
- CI must pass (gofmt, vet, tests, cross-compile, Docker build).
- Add a line under `Unreleased` in [CHANGELOG.md](CHANGELOG.md) for user-visible changes.
- Never commit credentials, tokens, `config.json` or built binaries.

## Reporting bugs

Open an issue with the version or commit, the (redacted) config, and logs.
Security problems: see [SECURITY.md](SECURITY.md) instead.
