---
title: REST API
weight: 6
---

tun2socks can serve an HTTP API with traffic statistics and active connections. Enable it with `--restapi`:

```sh
tun2socks --device tun0 --proxy socks5://host:port --restapi :8080
```

If no host is given, the API listens on all interfaces.

## Authentication

To require a token, add it before the address, followed by `@`:

```sh
--restapi "http://<token>@0.0.0.0:8080"
```

Then send the token in the `Authorization` header:

```sh
curl -H "Authorization: Bearer <token>" http://localhost:8080/version
```

WebSocket clients can pass it as a query parameter instead, e.g. `?token=<token>`.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Health check. |
| `GET` | `/version` | Version information. |
| `GET` | `/traffic` | Upload and download speed in bytes per second, reported every second. |
| `GET` | `/connections` | Active connections and total traffic. |
| `DELETE` | `/connections` | Close all connections. |
| `DELETE` | `/connections/{id}` | Close the connection with the given ID. |
| `GET` | `/netstats` | Statistics of the user-space network stack. |

`/traffic` keeps the response open and writes a JSON object every second:

```json
{"up":1024,"down":20480}
```

`/connections` and `/netstats` return a single JSON snapshot. Open them as a WebSocket to receive a snapshot every second instead. For `/connections`, set the interval in milliseconds with `?interval=<ms>`.

{{< callout type="info" >}}
Binaries built with the `debug` build tag, e.g. with `make debug`, also serve Go's [pprof](https://pkg.go.dev/net/http/pprof) profiles at `/debug/pprof/`.
{{< /callout >}}
