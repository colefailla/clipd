# Installing clipd

Install on the computer that will receive the text and files.

## macOS

On an Apple Silicon Mac, run this from an empty directory.

```sh
curl -fsSL https://github.com/colefailla/clipd/releases/latest/download/clipd_darwin_arm64 -o clipd
sudo install -m 0755 clipd /usr/local/bin/clipd
rm clipd
/usr/local/bin/clipd install
```

For an Intel Mac, use `clipd_darwin_amd64` in the download URL instead.
All release binaries are on the [releases page](https://github.com/colefailla/clipd/releases).

`clipd install` starts the receiver now and at login. It also writes the config
file, preserving existing settings. A successful install reports that clipd is
responding.

The examples below assume `/usr/local/bin` is on your `PATH`. Otherwise, use
`/usr/local/bin/clipd` for local commands.

## Build from source

Requires Go 1.24 or later and `make`.

```sh
git clone https://github.com/colefailla/clipd
cd clipd
make install
```

`make install` builds and installs the executable into `/usr/local/bin` by
default. It may ask for sudo access to that directory. On macOS, start the login service next.

```sh
/usr/local/bin/clipd install
```

## Linux desktop

Download `clipd_linux_amd64` or `clipd_linux_arm64` from the [releases page](https://github.com/colefailla/clipd/releases), or
build from source. Install `wl-copy`, `xclip` or `xsel`, then run the receiver
in a graphical session.

```sh
clipd serve
```

Keep it running while using clipd remotely. The login service commands
(`install`, `restart`, `uninstall`) are macOS only.

Next, [set up a remote host](ssh.md).

## Managing clipd

Run these on the receiving computer.

```sh
clipd status
clipd restart          # macOS login service
clipd help
clipd help config
```

`clipd status` checks whether the receiver answers and shows the CLI version,
socket permissions, configured limits, and config and drop paths. On macOS,
it also shows the login service's state, PID, binary, plist and log paths.
Limits come from the selected config file, not from the running daemon.
For the macOS service, status warns when that file has changed since startup.

Install and restart wait up to five seconds for the receiver to answer.
A failed check exits 1 and prints the log path. It leaves the service installed.
The check does not modify the clipboard or send files, and does not verify a
remote SSH forward.

Restart uses the installed service's configuration, regardless of `-config` or
`CLIPD_CONFIG` in your shell.

## Updating

Update the receiving computer first, then refresh each remote function.

### Release download

On macOS, repeat the [installation steps](#macos) with the new release.

### Source checkout

Run these in your existing checkout.

```sh
git pull --ff-only
make install
/usr/local/bin/clipd install
```

On Linux, replace the binary or run `make install`, then stop and restart
`clipd serve` instead of running `clipd install`.

### Remote functions

Refresh each host from the receiving computer.

```sh
clipd setup <host>
```

If you use SSH connection sharing, [close the shared connection](troubleshooting.md#leftover-sockets)
first. Then open a new SSH connection as described in [setup](ssh.md#set-up-a-remote-host).
Installing a local binary does not update functions already installed remotely.
Older functions that cannot send streaming archives will ask you to rerun setup.

Existing numeric size settings still work. Installation writes exact readable
sizes where possible. Before downgrading to a binary older than v1.1.0, convert
size strings back to numeric bytes in the config.

## Uninstall

On macOS, remove the login service.

```sh
clipd uninstall
```

This stops the receiver and removes its login service. On Linux, stop
`clipd serve`. The executable, config, logs, received files and SSH setup remain.

### Files and locations

#### Local files on macOS

| Path | Purpose |
|---|---|
| `/usr/local/bin/clipd` | executable |
| `~/Library/LaunchAgents/com.clipd.agent.plist` | login service, removed by `clipd uninstall` |
| `~/.config/clipd/config.json` | configuration, written by `clipd install` |
| `~/.clipd.sock` | daemon socket, removed on clean shutdown |
| `~/Drop/` | received files |
| `~/Drop/.clipd-stage-*` | temporary staging directories, cleaned on completion or when stale |
| `~/Library/Logs/clipd/` | service logs |
| `~/.ssh/config` | managed forward blocks |
| `~/.ssh/config.clipd-backup` | SSH config from before the first change |

Custom install, config, socket and drop paths may differ. After uninstalling
the service, you can remove the executable, config, logs and socket.

```sh
sudo rm /usr/local/bin/clipd
rm -rf ~/.config/clipd ~/Library/Logs/clipd ~/.clipd.sock
```

Delete the marked clipd blocks from `~/.ssh/config` by hand. Keep or remove
backups as you choose. Review the files in `~/Drop` before deleting them.

#### Remote files

| Path | Purpose |
|---|---|
| `~/.bashrc`, `~/.zshrc` or `~/.profile` | function between `# >>> clipd >>>` and `# <<< clipd <<<` |
| matching `.clipd-backup` | startup file from before the first change |
| `~/.clipd/` | private socket directory |
| `~/.clipd/socket` | sshd socket that may remain after logout |

Delete the marked function block. After closing sessions using its forward,
remove `~/.clipd`. If you added the optional server setting, remove it from the
server configuration and reload sshd to undo that change.
