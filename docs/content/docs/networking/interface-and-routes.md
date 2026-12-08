---
title: Interface and Routes
weight: 1
---

Except in the [Docker image]({{< relref "/docs/getting-started/docker" >}}), tun2socks doesn't configure addresses or routes for you. This page summarizes the commands for each platform. For complete setups, see [Examples]({{< relref "/docs/getting-started/examples" >}}).

## Linux

See also:

- <https://www.cyberciti.biz/faq/linux-ip-command-examples-usage-syntax/>
- <https://www.linode.com/docs/guides/how-to-use-the-linux-ip-command/>

The syntax to add an IPv4/IPv6 address is:

```sh
ip addr add {ip_addr/mask} dev {interface}
```

To add a new route, the syntax is:

```sh
ip route add {NETWORK/MASK} via {GATEWAY_IP}
ip route add {NETWORK/MASK} dev {DEVICE}
```

To add a default route:

```sh
ip route add default via {GATEWAY_IP}
ip route add default dev {DEVICE}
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
- **IPv6**: `ifconfig <interface> inet6 <address> prefixlen <prefixlength>`

To add routes on BSD-family systems:

- **IPv4**: `route add -net <network_address/prefixlength> <local_address>`
- **IPv6**: `route add -net -inet6 <network_address/prefixlength> <local_address>`

## Windows

See also:

- <https://techgenix.com/configurestaticipwiththenetshcommand-lineutility/>
- Netsh commands:
  - <https://learn.microsoft.com/en-us/windows-server/networking/technologies/netsh/netsh-contexts>
  - <https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-server-2008-R2-and-2008/cc770948(v=ws.10)>
  - <https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-server-2008-R2-and-2008/cc731521(v=ws.10)>

To add an address on Windows:

- **IPv4**: `netsh interface ipv4 set address <interface> static <address> <netmask>`
- **IPv6**: `netsh interface ipv6 set address <interface> static <address/prefixlength>`

For example, to set a static IPv4 address for `NetLAN1` with both the subnet mask and gateway:

```sh
netsh interface ipv4 set address "NetLAN1" static <ip_address> <subnet_mask> <gateway>
```

To add routes on Windows:

- **IPv4**: `netsh interface ipv4 add route <network_address> <netmask> <interface> <nexthop>`
- **IPv6**: `netsh interface ipv6 add route <network_address/prefixlength> <interface> <nexthop>`
