---
title: TUN Pre- and Post-Up and Post-Down
weight: 4
---

Use `--tun-pre-up`, `--tun-post-up` and `--tun-post-down` to run a command around the TUN device setup:

- **`--tun-pre-up`**: runs before the TUN device is created.
- **`--tun-post-up`**: runs after the TUN device has been created, e.g. to assign addresses and add routes. It only runs if tun2socks started successfully.
- **`--tun-post-down`**: runs after the device is torn down, e.g. to remove the routes added by `--tun-post-up`. A failure is logged and does not fail the shutdown.

```sh
tun2socks --device tun0 --proxy socks5://host:port --tun-post-up "./setup-routes.sh"
```

The script must have execute permission. If a command fails, tun2socks logs the error and keeps running.

## Multiple Commands

The command is split into arguments as a shell would split it, but it is not run by a shell. Pipes, redirects, `&&` and `;` don't work directly. To use them, call a shell explicitly:

```sh
--tun-post-up "sh -c 'ip addr add 198.18.0.1/15 dev tun0 && ip link set dev tun0 up'"
```

On Windows:

```sh
--tun-post-up "powershell -Command 'command1; command2; command3'"
```
