---
title: Load TUN Module
weight: 3
---

tun2socks needs the TUN device `/dev/net/tun`. Most Linux distributions provide it, but some systems, such as minimal or embedded ones, need it loaded manually.

First, try loading the kernel module:

```sh
modprobe tun
```

If `modprobe` isn't available, or `/dev/net/tun` still doesn't exist, use the following script. Adjust the path to `tun.ko` for your system:

```sh
#!/bin/sh

# Create the necessary file structure for /dev/net/tun
if [ ! -c /dev/net/tun ]; then
  if [ ! -d /dev/net ]; then
    mkdir -m 755 /dev/net
  fi
  mknod /dev/net/tun c 10 200
  chmod 0755 /dev/net/tun
fi

# Load the tun module if not already loaded
if ( ! (lsmod | grep -q "^tun\s")); then
  insmod /lib/modules/tun.ko
fi
```
