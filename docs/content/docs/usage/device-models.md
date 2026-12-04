---
title: Device Models
weight: 2
---

Specify the device with `--device [driver://]name`. If the driver is omitted, `tun` is used.

## TUN Device

```sh
--device tun://<tun_name>
```

### Options

- **`guid`** (Windows only): persist the GUID of the network adapter, see [xjasonlyu/tun2socks#300](https://github.com/xjasonlyu/tun2socks/issues/300).

  ```sh
  --device "tun://wintun?guid={7FE5A4A1-1326-40E2-974C-EF617156ACA8}"
  ```

## File Descriptor

Use an already opened TUN file descriptor, e.g. one passed in by a mobile VPN service.

```sh
--device fd://<fd_int>
```
