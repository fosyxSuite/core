# Fosyx Core

The central web application of [Fosyx](https://fosyx.com): *Free Open Source, for You, for everything*.

Fosyx Core manages your Proxmox hosts and is the place from which the other Fosyx modules are installed and run.

> **Status: in development.** Not ready for production use. Only the releases of this repository are meant to be used; the `main` branch holds the source of the latest release.

## What it does

- Web interface and REST API (Go backend, TypeScript frontend, one binary)
- Link Proxmox hosts and monitor their capacity
- Create and manage YugabyteDB database clusters
- Users, roles and an audit trail

## Install

Use [FosyxInstaller](https://github.com/fosyxSuite/install), which sets up Fosyx Core on a Proxmox host.

## Build

Requires Go 1.22 or newer. Settings are described in `cmd/server/env.example`.

```
go build -o fosyx-core ./cmd/server
go test ./...
```

## Editions

The Community Edition is free, has all features and runs on a single host. An Enterprise licence key is optional and only adds clustering (multiple hosts).

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## Licence

[Apache License 2.0](LICENSE)
