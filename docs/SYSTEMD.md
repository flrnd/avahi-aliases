# Systemd integration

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
