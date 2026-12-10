# Troubleshooting

## Hosts with multiple network interfaces

On hosts running Kubernetes, containers or virtual machines, Avahi may advertise addresses from virtual network interfaces alongside physical network interfaces.

If mDNS resolution is unreliable, consider restricting Avahi to the intended network interfaces.

In `/etc/avahi/avahi-daemon.conf`, under the `[server]` section:

```ini
allow-interfaces=eth0
```

Replace `eth0` with your LAN interface and restart Avahi:

```sh
sudo systemctl restart avahi-daemon
```

This restricts all Avahi advertisements to the specified interface, not just the aliases published by `avahi-aliases`.
