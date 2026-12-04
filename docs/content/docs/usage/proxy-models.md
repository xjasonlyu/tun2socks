---
title: Proxy Models
weight: 1
---

Specify the proxy with `--proxy [protocol://]host[:port]`. If the protocol is omitted, `socks5` is used.

## HTTP

{{< callout type="info" >}}
The HTTP proxy server must support the **CONNECT** method.
{{< /callout >}}

```sh
--proxy http://server_host:port
```

## SOCKS4

{{< callout type="info" >}}
SOCKS4 only supports **USERID** authentication.
{{< /callout >}}

```sh
--proxy socks4://<userid>@server_host:port
```

## SOCKS5

```sh
--proxy socks5://<username>:<password>@server_host:port
```

Or over a Unix domain socket (UDS):

```sh
--proxy socks5:///path/to/file
```

{{< callout type="warning" >}}
Connecting over UDS is not part of the standard SOCKS5 protocol and requires server-side support.
{{< /callout >}}

## Shadowsocks

```sh
--proxy ss://method:password@server_host:port/<?obfs=http;obfs-host=xxx>
```

Or in the [SIP002](https://shadowsocks.org/doc/sip002.html) URI scheme:

```sh
--proxy ss://base64_encode(method:password)@server_host:port/<?obfs=http;obfs-host=xxx>
```

Leave the method and password empty to use the `none` cipher.

## SSH

```sh
--proxy ssh://user:pass@server_host:port
```

Or with a private key:

```sh
--proxy "ssh://server_host:port?privateKeyFile=/path/to/key&passphrase=<optional>"
```

## Relay

{{< callout type="info" >}}
The latest [GOST](https://github.com/go-gost/gost) version is required for better compatibility.
{{< /callout >}}

```sh
--proxy relay://<username>:<password>@server_host:port?<nodelay=false>
```

## Direct

`direct` connects to destinations directly and is usually used for testing.

```sh
--proxy direct://
```

## Reject

`reject` simply blocks all outgoing connections.

```sh
--proxy reject://
```

## UDP Support

| Proxy | UDP Support | UDP Type |
| --- | :---: | :---: |
| HTTP | ❌ | N/A |
| SOCKS4 | ❌ | N/A |
| SOCKS5 | ✅ | UDP |
| Shadowsocks | ✅ | UDP |
| SSH | ❌ | N/A |
| Relay | ✅ | UDP over TCP |
| Direct | ✅ | UDP |
| Reject | N/A | N/A |
