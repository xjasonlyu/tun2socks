---
title: Interfaces and Routes
weight: 1
---

Except in the [Docker image]({{< relref "/docs/getting-started/docker" >}}), tun2socks doesn't configure addresses or routes for you. This page summarizes the commands for each platform. For complete setups, see [Examples]({{< relref "/docs/getting-started/examples" >}}).

## Linux

See also:

- <https://www.cyberciti.biz/faq/linux-ip-command-examples-usage-syntax/>
- <https://www.linode.com/docs/guides/how-to-use-the-linux-ip-command/>

The syntax to add an IPv4/IPv6 address is:

```sh
ip addr add <address/prefix> dev <interface>
```

To add a new route, the syntax is:

```sh
ip route add <network/prefix> via <gateway>
ip route add <network/prefix> dev <interface>
```

To add a default route:

```sh
ip route add default via <gateway>
ip route add default dev <interface>
```

For example, to add a route to network `192.168.1.0/24` via gateway `192.168.1.254`:

```sh
ip route add 192.168.1.0/24 via 192.168.1.254
```

## macOS and BSD

See also:

- **macOS**:
  - <https://dev.to/dunithd/how-to-set-a-static-ip-address-in-macos-using-command-line-4j1b>
- **BSD**:
  - <https://man.freebsd.org/cgi/man.cgi?route>
  - <https://man.freebsd.org/cgi/man.cgi?ifconfig>
  - <https://www.cyberciti.biz/faq/how-to-configure-static-ip-address-on-freebsd/>

To add an address on BSD-family systems:

- **IPv4**: `ifconfig <interface> <address> netmask <netmask>`
- **IPv6**: `ifconfig <interface> inet6 <address> prefixlen <prefix>`

To add routes on BSD-family systems:

- **IPv4**: `route add -net <network/prefix> <gateway>`
- **IPv6**: `route add -net -inet6 <network/prefix> <gateway>`

## Windows

See also:

- <https://techgenix.com/configurestaticipwiththenetshcommand-lineutility/>
- Netsh commands:
  - <https://learn.microsoft.com/en-us/windows-server/networking/technologies/netsh/netsh-contexts>
  - <https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-server-2008-R2-and-2008/cc770948(v=ws.10)>
  - <https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-server-2008-R2-and-2008/cc731521(v=ws.10)>

To add an address on Windows:

- **IPv4**: `netsh interface ipv4 set address <interface> static <address> <netmask>`
- **IPv6**: `netsh interface ipv6 set address <interface> static <address/prefix>`

For example, to set a static IPv4 address for `NetLAN1` with both the subnet mask and gateway:

```sh
netsh interface ipv4 set address "NetLAN1" static <address> <netmask> <gateway>
```

To add routes on Windows:

- **IPv4**: `netsh interface ipv4 add route <network> <netmask> <interface> <gateway>`
- **IPv6**: `netsh interface ipv6 add route <network/prefix> <interface> <gateway>`
