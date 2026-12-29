---
title: Command-Line Options
weight: 1
---

```sh
tun2socks --device <device> --proxy <proxy> [options]
```

`--device` and `--proxy` are required, either on the command line or in a [configuration file](#configuration-file).

## Options

| Option | Description |
| --- | --- |
| `-d`, `--device` | Device to use, as `[driver://]name`. See [Device Drivers]({{< relref "device-drivers" >}}). |
| `-p`, `--proxy` | Proxy to use, as `[protocol://]host[:port]`. See [Proxy Protocols]({{< relref "proxy-protocols" >}}). |
| `-c`, `--config` | Path to a YAML configuration file. |
| `--interface` | Network interface that tun2socks sends its own traffic through (Linux, macOS, Windows). Use it to avoid routing loops. |
| `--fwmark` | Firewall mark set on tun2socks' own traffic (Linux, BSD), for policy routing. |
| `--mtu` | MTU of the device. |
| `--udp-timeout` | Timeout for each UDP session, e.g. `60s`. Must be at least `1s`. |
| `--tcp-sndbuf` | TCP send buffer size, e.g. `1m`. See [Memory Optimization]({{< relref "memory-optimization" >}}). |
| `--tcp-rcvbuf` | TCP receive buffer size, e.g. `1m`. |
| `--tcp-auto-tuning` | Enable TCP receive buffer auto-tuning. |
| `--multicast-groups` | Multicast groups to join, separated by commas. |
| `--tun-pre-up` | Command to run before the device is set up. See [TUN Pre- and Post-Up]({{< relref "tun-pre-and-post-up" >}}). |
| `--tun-post-up` | Command to run after the device is set up. |
| `--tun-post-down` | Command to run after the device is torn down. |
| `--restapi` | Listen address of the [REST API]({{< relref "rest-api" >}}), e.g. `:8080`. |
| `--loglevel` | Log level: `debug`, `info` (default), `warn`, `error` or `silent`. |
| `-v`, `--version` | Print the version and exit. |

## Configuration File

All options except `--config` and `--version` can also be set in a YAML file passed with `--config`:

```sh
tun2socks --config config.yaml
```

```yaml {filename="config.yaml"}
device: tun://tun0
proxy: socks5://host:port
interface: eth0
loglevel: info
```

Most keys have the same name as the option. These differ:

| Option | Key |
| --- | --- |
| `--tcp-sndbuf` | `tcp-send-buffer-size` |
| `--tcp-rcvbuf` | `tcp-receive-buffer-size` |
| `--tcp-auto-tuning` | `tcp-moderate-receive-buffer` |

`multicast-groups` is a list, and `udp-timeout` is a duration such as `60s`.

{{< callout type="info" >}}
Values in the configuration file take precedence over the same options on the command line.
{{< /callout >}}
