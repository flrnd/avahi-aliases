# Client setup

Clients must support multicast DNS (mDNS) to resolve the published aliases. Depending on the operating system and network configuration, mDNS resolution may need to be enabled explicitly.

> **Note:** This guide assumes your system uses `systemd-resolved` and NetworkManager. For other setups, refer to your distribution's documentation.

## systemd-resolved

On Linux distributions using `systemd-resolved`, such as Fedora and Ubuntu, enable mDNS resolution by creating a configuration drop-in:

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

The `resolve` setting enables mDNS resolution without enabling hostname advertisement.

## NetworkManager

If NetworkManager manages your network interfaces, mDNS resolution must also be enabled for the corresponding connection.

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

Verify that mDNS resolution is enabled globally and on the corresponding network interface:

```sh
resolvectl status
```

Both should report `mDNS=resolve` or `+mDNS`.

## Verifying resolution

Assuming the canonical hostname is `foobar.local` and the configured alias is `web`, verify that both names resolve from another device on the local network:

```sh
resolvectl query foobar.local
resolvectl query web.foobar.local
```

You can also verify resolution through the system's Name Service Switch (NSS):

```sh
getent ahostsv4 web.foobar.local
```

Both hostnames should resolve to the same address.

> **Note:** Some mDNS implementations may restrict resolution of multi-label `.local` names. Client compatibility depends on the resolver and its configuration.

If resolution is unreliable, refer to the [troubleshooting guide](TROUBLESHOOTING.md).
