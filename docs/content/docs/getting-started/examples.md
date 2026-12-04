---
title: Examples
weight: 2
---

{{< callout type="warning" >}}
Make sure that your proxy server is not running locally, e.g. `127.0.0.1:1080`, as this can cause an infinite routing loop. Some interface binding techniques can solve this kind of problem, but they require enough networking knowledge to set up yourself.
{{< /callout >}}

## Linux

{{% steps %}}

### Create the TUN interface

Create TUN interface `tun0` and assign an IP address to it.

```sh
ip tuntap add mode tun dev tun0
ip addr add 198.18.0.1/15 dev tun0
ip link set dev tun0 up
```

### Configure routes

Configure the default route table with different metrics. Let's say the primary interface is `eth0` and the gateway is `172.17.0.1`.

```sh
ip route del default
ip route add default via 198.18.0.1 dev tun0 metric 1
ip route add default via 172.17.0.1 dev eth0 metric 10
```

### Start tun2socks

Start tun2socks and bind it to the primary interface.

```sh
tun2socks --device tun0 --proxy socks5://host:port --interface eth0
```

{{% /steps %}}

{{< callout type="info" >}}
Sometimes you need to disable `rp_filter` for the corresponding interface so that it can receive packets from other interfaces.

```sh
sysctl net.ipv4.conf.all.rp_filter=0
sysctl net.ipv4.conf.eth0.rp_filter=0
```
{{< /callout >}}

## macOS

{{% steps %}}

### Start tun2socks

On macOS, start tun2socks first so that it creates the TUN interface for you.

```sh
tun2socks --device utun123 --proxy socks5://host:port --interface en0
```

### Bring up the TUN interface

Use `ifconfig` to bring the TUN interface up and assign addresses to it.

```sh
sudo ifconfig utun123 198.18.0.1 198.18.0.1 up
```

### Configure routes

Add these specific routes so that tun2socks handles the primary connections.

```sh
sudo route add -net 1.0.0.0/8 198.18.0.1
sudo route add -net 2.0.0.0/7 198.18.0.1
sudo route add -net 4.0.0.0/6 198.18.0.1
sudo route add -net 8.0.0.0/5 198.18.0.1
sudo route add -net 16.0.0.0/4 198.18.0.1
sudo route add -net 32.0.0.0/3 198.18.0.1
sudo route add -net 64.0.0.0/2 198.18.0.1
sudo route add -net 128.0.0.0/1 198.18.0.1
sudo route add -net 198.18.0.0/15 198.18.0.1
```

{{% /steps %}}

## Windows

To use tun2socks on Windows, download [Wintun](https://www.wintun.net/) to the tun2socks folder or the system `PATH`.

{{% steps %}}

### Start tun2socks

In this example, `WIFI` is the default primary network interface.

```sh
tun2socks --device wintun --proxy socks5://host:port --interface "WIFI"
```

### Assign an address

Unlike macOS, you don't need to bring up the interface by hand. You only need to assign an IP address to it.

```sh
netsh interface ipv4 set address name="wintun" source=static addr=192.168.123.1 mask=255.255.255.0
```

### Set up DNS

On Windows, you usually need to set up the DNS address for the interface manually.

```sh
netsh interface ipv4 set dnsservers name="wintun" static address=8.8.8.8 register=none validate=no
```

### Configure routes

Route default traffic to the TUN interface.

```sh
netsh interface ipv4 add route 0.0.0.0/0 "wintun" 192.168.123.1 metric=1
```

{{% /steps %}}

## Android

See this issue: [xjasonlyu/tun2socks#123](https://github.com/xjasonlyu/tun2socks/issues/123).
