---
title: DNS Configuration
weight: 2
---

## Set Up DNS

tun2socks is designed to perform a simple task:

```text
TCP/UDP packets  <---(L3)--->  [TUN Device <-> User-space TCP/IP stack]  <---(L4)--->  [Proxy Server]
```

It accepts incoming TCP/UDP packets through a TUN interface, and proxies them through a proxy server.

tun2socks doesn't resolve DNS itself, so you are responsible for setting up your own DNS servers.

To set up DNS on **Linux**, see:

- <https://www.cyberciti.biz/faq/howto-linux-bsd-unix-set-dns-nameserver/>

To set up DNS on **macOS**, see:

- <https://support.apple.com/en-ca/guide/mac-help/mh14127/mac>
- <https://osxdaily.com/2015/06/02/change-dns-command-line-mac-os-x/>

To set up DNS on **Windows**, see:

- <https://tweaks.com/windows/40339/configure-ip-address-and-dns-from-command-line/>

For example, to set the DNS server of a network adapter to `8.8.8.8` on Windows:

```sh
netsh interface ipv4 set dns name="<Network Adapter>" static 8.8.8.8
```

{{< callout type="warning" >}}
DNS queries routed into the TUN device are sent through the proxy like any other traffic. If the proxy doesn't support UDP (see [UDP Support]({{< relref "/docs/usage/proxy-models#udp-support" >}})), queries over UDP fail. In that case, use a DNS server that is reachable without the TUN device, or a resolver that queries over TCP.
{{< /callout >}}

## Hijack DNS

Some applications don't follow the system's DNS settings. For example, they may hardcode a DNS server address and bypass the system resolver. DNS hijacking can solve this kind of problem.

{{< callout type="info" >}}
This only works for plain UDP DNS. TCP-based resolution and DNS over HTTPS (DoH) can't be hijacked this way because of their security protections.
{{< /callout >}}

### Linux

Use `iptables` to redirect all DNS queries to `8.8.8.8`. Replace `eth0` with the interface that the queries leave through:

```sh
iptables -t nat -A PREROUTING -p udp --dport 53 -j DNAT --to 8.8.8.8:53
iptables -t nat -A POSTROUTING -p udp -d 8.8.8.8 --dport 53 -o eth0 -j MASQUERADE
```

Or redirect only Cloudflare DNS queries to `8.8.8.8`:

```sh
iptables -t nat -A PREROUTING -p udp -d 1.1.1.1,1.0.0.1 --dport 53 -j DNAT --to 8.8.8.8:53
iptables -t nat -A POSTROUTING -p udp -d 8.8.8.8 --dport 53 -o eth0 -j MASQUERADE
```

### Windows and macOS

These systems lack `iptables`, so DNS hijacking is more complicated there. On macOS, Packet Filter (pf) may work as an alternative, but it hasn't been tested.

Instead, hijack DNS on the proxy server side, with a MITM-based or customized proxy server. The [V2Ray](https://github.com/v2fly/v2ray-core) project can easily be adopted for this purpose, see [v2fly/v2ray-core#2441](https://github.com/v2fly/v2ray-core/discussions/2441#discussioncomment-5457503).
