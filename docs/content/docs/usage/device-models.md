---
title: Device Models
weight: 3
---

Specify the device with `--device [driver://]name`. If the driver is omitted, `tun` is used.

## TUN Device

```sh
--device tun://<tun_name>
```

The device name depends on the platform:

| Platform | Name | Notes |
| --- | --- | --- |
| Linux | Up to 15 characters, e.g. `tun0` | Uses an existing device, or creates it if missing. |
| macOS | `utun` followed by a number, e.g. `utun123` | Created by tun2socks. |
| Windows | Any name, e.g. `wintun` | Created by tun2socks through [Wintun](https://www.wintun.net/). |

Set the device MTU with `--mtu`.

### Options

- **`guid`** (Windows only): persist the GUID of the network adapter, so that Windows recognizes it as the same network after a restart. See [xjasonlyu/tun2socks#300](https://github.com/xjasonlyu/tun2socks/issues/300).

  ```sh
  --device "tun://wintun?guid={7FE5A4A1-1326-40E2-974C-EF617156ACA8}"
  ```

## File Descriptor

Use a TUN device that is already open, by its file descriptor. This is useful when another process creates the device, e.g. a VPN app on Android or iOS.

```sh
--device fd://<fd_int>
```
