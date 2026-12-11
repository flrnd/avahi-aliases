# avahi-aliases

A lightweight mDNS CNAME alias publisher written in Go, using Avahi's D-Bus API for local hostname resolution without static IP mappings or DNS server configuration.

## Overview

`avahi-aliases` publishes multiple hostnames as CNAME records pointing to the canonical hostname advertised by Avahi.

It is designed to run as a system daemon and is particularly useful for self-hosted services, homelabs and local development environments where multiple services share the same host.

## Features

- Native Avahi integration through D-Bus.
- Automatic canonical hostname discovery.
- Multiple CNAME records within a single entry group.
- Simple, plain-text configuration.
- No hardcoded IP addresses.
- No additional DNS server required.
- Lightweight, standalone Go binary.

## Requirements

- Linux
- Avahi daemon
- System D-Bus
- mDNS support on client devices
- systemd (optional, for managed service deployment)

## Building

Building from source requires Go 1.26 or later and Make.

```sh
make build
```

The resulting binary is available at `bin/avahi-aliases`.

## Configuration

Create an `aliases.conf` file:

```ini
# Define one alias per line, without the hostname or domain suffix.

web
mail
storage
```

Blank lines, comments and duplicate entries are ignored.

On a host named `foobar.local`, this configuration produces the following records:

| Alias                  | Type  | Target         |
| ---------------------- | ----- | -------------- |
| `web.foobar.local`     | CNAME | `foobar.local` |
| `mail.foobar.local`    | CNAME | `foobar.local` |
| `storage.foobar.local` | CNAME | `foobar.local` |

The canonical hostname is retrieved directly from Avahi.

## Usage

By default, the application loads `aliases.conf` from the working directory:

```sh
./bin/avahi-aliases
```

To specify a different configuration file, use `--config` or `-c`:

```sh
./bin/avahi-aliases --config /path/to/aliases.conf
```

Both absolute and relative paths are supported.

To display the available command-line options:

```sh
./bin/avahi-aliases --help
```

For manual execution, place `aliases.conf` in the working directory and run:

```sh
./bin/avahi-aliases
```

Example output:

```text
2026/12/04 16:46:55 Avahi hostname: foobar.local
2026/12/04 16:46:55 Registering web.foobar.local
2026/12/04 16:46:55 Registering mail.foobar.local
2026/12/04 16:46:55 Registering storage.foobar.local
```

The process must remain running to keep the aliases registered.

To resolve the published aliases from other devices on the local network, refer to the [client setup guide](docs/CLIENT.md).

For deployment as a managed system service, refer to the [systemd integration guide](docs/SYSTEMD.md).

To resolve the published aliases from other devices on the local network, refer to the [client setup guide](docs/CLIENT.md).

## How it works

The application connects to Avahi through the system D-Bus and retrieves the canonical hostname. It then encodes the hostname into DNS wire format, registers the configured CNAME records and commits them as a single entry group.

Unlike publishing multiple address records, CNAME aliases do not require additional reverse DNS records or knowledge of the host's current IP address.

Avahi handles multicast DNS communication and record publication.

## Limitations

- Aliases are intended for local multicast-enabled networks.
- Client resolvers must support multi-label mDNS names and CNAME resolution.
- mDNS records are not authenticated.

If you encounter issues with alias registration or resolution, refer to the [troubleshooting guide](docs/TROUBLESHOOTING.md).

For development workflows, testing and debugging, refer to the [development guide](docs/DEVELOPMENT.md).

## Roadmap

- [x] Avahi D-Bus integration.
- [x] Automatic canonical hostname discovery.
- [x] DNS wire-format encoding.
- [x] CNAME record publication.
- [x] Configuration file support.
- [x] Configuration and DNS label validation.
- [x] Unit tests for DNS and configuration.
- [ ] Full DNS name validation.
- [x] Configurable configuration file path.
- [x] Graceful shutdown.
- [ ] Event-driven registration monitoring.
- [ ] Avahi restart recovery.
- [ ] Systemd service and installation instructions.

## License

This project is licensed under the [MIT License](LICENSE).
