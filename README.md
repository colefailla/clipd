# clipd

Copy text and files from an SSH session to your computer.

```sh
pwd | clipd                # copy the remote path to your clipboard
clipd notes.txt            # copy the contents of a file
clipd drop report.pdf src  # save a file and a folder to ~/Drop
```

## Install

On an Apple Silicon Mac, run this from an empty directory.

```sh
curl -fsSL https://github.com/colefailla/clipd/releases/latest/download/clipd_darwin_arm64 -o clipd
sudo install -m 0755 clipd /usr/local/bin/clipd
/usr/local/bin/clipd install
```

[Intel Macs](guides/install.md#macos) · [Linux](guides/install.md#linux-desktop) · [Build from source](guides/install.md#build-from-source)

## Setup

On your computer, replace `box` with your usual SSH destination.

```sh
clipd setup box
ssh box
```

Setup adds a forward to `~/.ssh/config` and a shell function on the remote host.
While connected, programs running as your remote user can write to your
clipboard and send you files. Only set up accounts you trust.

## Docs

[Usage](guides/usage.md) · [Configuration](guides/config.md) · [SSH](guides/ssh.md) · [Troubleshooting](guides/troubleshooting.md)

[Updating](guides/install.md#updating) · [Uninstall](guides/install.md#uninstall) · [How it works](guides/internals.md) · [Security](SECURITY.md)

[MIT](LICENSE) · Inspired by [wincent/clipper](https://github.com/wincent/clipper).
