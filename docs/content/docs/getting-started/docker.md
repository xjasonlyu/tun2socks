---
title: Docker
weight: 3
---

The Docker image creates the TUN device, sets up routing and starts tun2socks for you. Images are published to [Docker Hub](https://hub.docker.com/r/xjasonlyu/tun2socks) and [GitHub Container Registry](https://github.com/xjasonlyu/tun2socks/pkgs/container/tun2socks).

The container needs the `NET_ADMIN` capability and access to `/dev/net/tun`.

## Quick Start

```sh
docker run -d --name tun2socks \
  --cap-add NET_ADMIN \
  --device /dev/net/tun \
  -e PROXY=socks5://host:port \
  ghcr.io/xjasonlyu/tun2socks:latest
```

All traffic leaving the container's network namespace now goes through the proxy. To send another container's traffic through the proxy, share its network namespace with `--network container:tun2socks`:

```sh
docker run --rm --network container:tun2socks curlimages/curl https://example.com
```

## Docker Compose

The same setup with [Docker Compose](https://docs.docker.com/compose/), where `app` stands for any service that should go through the proxy:

```yaml {filename="compose.yaml"}
services:
  tun2socks:
    image: ghcr.io/xjasonlyu/tun2socks:latest
    cap_add:
      - NET_ADMIN
    devices:
      - /dev/net/tun:/dev/net/tun
    environment:
      - PROXY=socks5://host:port
    restart: unless-stopped

  app:
    image: curlimages/curl
    command: ["sleep", "infinity"]
    network_mode: "service:tun2socks"
```

Start it with:

```sh
docker compose up -d
```

## Gateway Mode

tun2socks can also act as the gateway for other devices on your LAN. Give the container its own address on the LAN with a [macvlan](https://docs.docker.com/engine/network/drivers/macvlan/) network, then point other devices' default gateway at that address.

```yaml {filename="compose.yaml"}
services:
  tun2socks:
    image: ghcr.io/xjasonlyu/tun2socks:latest
    cap_add:
      - NET_ADMIN
    devices:
      - /dev/net/tun:/dev/net/tun
    environment:
      - PROXY=socks5://host:port
    sysctls:
      - net.ipv4.ip_forward=1
    networks:
      lan:
        ipv4_address: 192.168.1.2
    restart: unless-stopped

networks:
  lan:
    driver: macvlan
    driver_opts:
      parent: eth0
    ipam:
      config:
        - subnet: 192.168.1.0/24
          gateway: 192.168.1.1
```

Replace the values to match your network:

- `parent`: the host's network interface connected to the LAN.
- `subnet` and `gateway`: your LAN's subnet and router address.
- `ipv4_address`: an unused address on the LAN for the container, outside your router's DHCP range.

Then, on each device that should be proxied, set the default gateway to the container's address (`192.168.1.2` here). Also set a DNS server, see [DNS Configuration]({{< relref "/docs/networking/dns-configuration" >}}).

{{< callout type="info" >}}
By default, the Docker host itself can't reach a container on a macvlan network. Use another device on the LAN to test the gateway.
{{< /callout >}}

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `PROXY` | `direct://` | Proxy to use, see [Proxy Protocols]({{< relref "/docs/usage/proxy-protocols" >}}). |
| `LOGLEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` or `silent`. |
| `TUN` | `tun0` | Name of the TUN device. |
| `ADDR` | `198.18.0.1/15` | Address assigned to the TUN device. |
| `MTU` | `9000` | MTU of the TUN device. |
| `RESTAPI` | | Listen address of the [REST API]({{< relref "/docs/usage/rest-api" >}}), e.g. `:8080`. |
| `UDP_TIMEOUT` | | Timeout for each UDP session, e.g. `60s`. |
| `TCP_SNDBUF` | | TCP send buffer size, see [Memory Optimization]({{< relref "/docs/usage/memory-optimization" >}}). |
| `TCP_RCVBUF` | | TCP receive buffer size. |
| `TCP_AUTO_TUNING` | | Set to `1` to enable TCP receive buffer auto-tuning. |
| `MULTICAST_GROUPS` | | Multicast groups, separated by commas. |
| `TUN_INCLUDED_ROUTES` | | Destinations sent through the TUN device, separated by commas. |
| `TUN_EXCLUDED_ROUTES` | | Destinations that bypass the TUN device, separated by commas. |
| `EXTRA_COMMANDS` | | Shell commands to run before tun2socks starts, e.g. `iptables` rules. |
| `IPTABLES_LEGACY` | | Set to `1` to use the `iptables-legacy` backend in `EXTRA_COMMANDS`. |
| `FWMARK` | `0x22b` | Firewall mark set on tun2socks' own outgoing traffic. |
| `TABLE` | `0x22b` | Routing table used for traffic sent to the TUN device. |
| `CLONE_MAIN` | `1` | Set to `0` to skip copying the main routing table into `TABLE`. |

## How Routing Works

On startup, the container:

1. Creates the TUN device `TUN` with address `ADDR`.
2. Copies the main routing table into table `TABLE`, and replaces its default route with the TUN device.
3. Adds policy rules so that all traffic not marked with `FWMARK` uses table `TABLE`.
4. Starts tun2socks with `--fwmark FWMARK`, so that its connections to the proxy server use the main table and don't loop back into the TUN device.
