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
- Go 1.24 or later to build from source
- mDNS support on client devices
- systemd for managed service deployment

## Client setup

Clients must support multicast DNS (mDNS) to resolve the published
aliases. Depending on the operating system and network configuration,
mDNS resolution may need to be enabled explicitly.

> **Note:** This guide assumes your system uses `systemd-resolved` and
> NetworkManager. For other setups, refer to your distribution's
> documentation.

### systemd-resolved

On Linux distributions using `systemd-resolved`, such as Fedora and
Ubuntu, enable mDNS resolution by creating a configuration drop-in:

```sh
sudo mkdir -p /etc/systemd/resolved.conf.d
```

Create `/etc/systemd/resolved.conf.d/mdns.conf` with the following content:

```ini
[Resolve]
MulticastDNS=resolve
```

Restart `systemd-resolved`:

```sh
sudo systemctl restart systemd-resolved
```

The `resolve` setting enables mDNS resolution without enabling hostname
advertisement.

### NetworkManager

If NetworkManager manages your network interfaces, mDNS resolution
must also be enabled for the corresponding connection.

List active connections:

```sh
nmcli connection show --active
```

Enable mDNS resolution for the desired connection:

```sh
sudo nmcli connection modify "<connection-name>" connection.mdns 1
```

Apply the updated configuration:

```sh
sudo nmcli device reapply "<interface-name>"
```

Verify that mDNS resolution is enabled globally and on the corresponding
network interface:

```sh
resolvectl status
```

Both should report `mDNS=resolve` or `+mDNS`.

### Verifying resolution

Assuming the canonical hostname is `server.local` and the configured
alias is `web`, verify that both names resolve:

```sh
resolvectl query server.local
resolvectl query web.server.local
```

You can also verify resolution through the system's name service
switch (NSS):

```sh
getent ahostsv4 web.server.local
```

Both hostnames should resolve to the same address.

> **Note:** Some mDNS implementations may restrict resolution of
> multi-label `.local` names. Client compatibility depends on the
> resolver and its configuration.

## Building

```sh
go build -o avahi-aliases .
```

To build without CGO:

```sh
CGO_ENABLED=0 go build -o avahi-aliases .
```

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

For manual execution, place `aliases.conf` in the working directory and run:

```sh
./avahi-aliases
```

Example output:

```text
2026/12/04 16:46:55 Avahi hostname: foobar.local
2026/12/04 16:46:55 Registering web.foobar.local
2026/12/04 16:46:55 Registering mail.foobar.local
2026/12/04 16:46:55 Registering storage.foobar.local
2026/12/04 16:46:58 Entry group state: 2
```

Entry group state `2` indicates that the records have been successfully established.

The process must remain running to keep the aliases registered.

## Systemd integration

The intended deployment method is a systemd-managed service, providing automatic startup, process supervision and integration with the Avahi daemon lifecycle.

The planned installation layout is:

| File          | Installation path                           |
| ------------- | ------------------------------------------- |
| Binary        | `/usr/local/bin/avahi-aliases`              |
| Configuration | `/etc/avahi-aliases/aliases.conf`           |
| Systemd unit  | `/etc/systemd/system/avahi-aliases.service` |

The service will provide:

- Automatic startup alongside Avahi.
- Automatic restart on failure.
- Graceful shutdown and resource cleanup.
- Recovery following Avahi restarts.
- Systemd security hardening.

Systemd integration is currently under development and will be included in the initial release.

## Verifying resolution

From another device on the local network with mDNS resolution enabled:

```sh
resolvectl query web.foobar.local
```

Alternatively, on Linux:

```sh
getent ahostsv4 web.foobar.local
```

## How it works

The application connects to Avahi through the system D-Bus and retrieves the canonical hostname. It then encodes the hostname into DNS wire format, registers the configured CNAME records and commits them as a single entry group.

Unlike publishing multiple address records, CNAME aliases do not require additional reverse DNS records or knowledge of the host's current IP address.

Avahi handles multicast DNS communication and record publication.

## Limitations

- Aliases are intended for local multicast-enabled networks.
- Client resolvers must support multi-label mDNS names and CNAME resolution.
- mDNS records are not authenticated.

### Hosts with multiple network interfaces

On hosts running Kubernetes, containers or virtual machines, Avahi
may advertise addresses from virtual network interfaces alongside
physical network interfaces.

If mDNS resolution is unreliable, consider restricting Avahi to
the intended network interfaces.

In `/etc/avahi/avahi-daemon.conf`, under the `[server]` section:

```ini
allow-interfaces=eth0
```

Replace `eth0` with your LAN interface and restart Avahi:

```sh
sudo systemctl restart avahi-daemon
```

This restricts all Avahi advertisements to the specified interface,
not just the aliases published by `avahi-aliases`.

## Development

### Requirements

- Go 1.26 or later
- Make
- Podman (for integration tests)

### Development commands

| Command                  | Description                                       |
| ------------------------ | ------------------------------------------------- |
| `make build`             | Build the application.                            |
| `make test`              | Run unit tests with the race detector.            |
| `make coverage`          | Generate and display test coverage.               |
| `make clean`             | Remove generated build artifacts.                 |
| `make integration-build` | Build the application and integration test image. |
| `make integration-test`  | Run the integration tests.                        |

Generated build artifacts are stored in the `bin/` directory.

### Integration tests

The integration tests run in an isolated Debian container with D-Bus
and Avahi. They verify alias registration, mDNS resolution and graceful
shutdown using an unprivileged application process.

To run the integration tests:

​`sh
make integration-test
​`

The test environment is created and removed automatically. No host
Avahi configuration or privileged container is required.

Integration test scripts and configuration fixtures are located in
`tests/integration/`.

Podman is currently the supported container engine.

## Roadmap

- [x] Avahi D-Bus integration.
- [x] Automatic canonical hostname discovery.
- [x] DNS wire-format encoding.
- [x] CNAME record publication.
- [x] Configuration file support.
- [x] Configuration and DNS label validation.
- [x] Unit tests for DNS and configuration.
- [ ] Full DNS name validation.
- [ ] Configurable configuration file path.
- [x] Graceful shutdown.
- [ ] Event-driven registration monitoring.
- [ ] Avahi restart recovery.
- [ ] Systemd service and installation instructions.
