---
title: TUN Pre- and Post-Up
weight: 3
---

Sometimes you want to run commands before or after the TUN device is set up. The `--tun-pre-up` and `--tun-post-up` options cover these cases:

- **`--tun-pre-up`**: the command runs before the TUN device is created.
- **`--tun-post-up`**: the command runs after the TUN device has been created.

For example, to run a script that configures the addresses and routes of the interface:

```sh
--tun-post-up "./your_script.sh"
```

{{< callout type="info" >}}
The script must have execute permission.
{{< /callout >}}

## Multiple Commands

To run multiple commands, call a shell to do the trick:

```sh
--tun-post-up "sh -c 'echo 1234567890 > a.txt && ./run_some_scripts.sh && rm -rf a.txt'"
```

Or on Windows:

```sh
--tun-post-up "powershell -Command 'command1 ; command2 ; command3'"
```
