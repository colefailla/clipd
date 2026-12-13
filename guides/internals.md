# How it works

The receiving computer runs the daemon. A generated shell function on the
remote host sends data through an SSH-forwarded UNIX socket.

```text
Remote host                         Receiving computer

clipd function ──▶ ~/.clipd/socket ══ SSH ══▶ clipd daemon
                                                ├──▶ clipboard
                                                └──▶ ~/Drop
```

Text is passed to the local clipboard tool. File and folder drops stream a tar
archive. Named stdin drops send one file's bytes. Files are staged privately
inside the drop directory and published after the request validates.
Publication of multiple names is not crash-atomic.

The Go module has no third-party dependencies. Remote hosts need Linux, macOS
or a BSD, a POSIX shell, compatible `nc` or `socat`, and OpenSSH 6.7 or newer.
File and folder drops also need `tar`. Windows, Dropbear and older OpenSSH
versions are not supported.

## SSH forwarding

`clipd setup` adds a `RemoteForward` to the local SSH config. When you log in,
sshd creates `~/.clipd/socket` on the remote host. The shell function connects
to it with `nc` or `socat`. SSH forwards the connection to `~/.clipd.sock` on
your computer by default. The receiver sends its reply back over that connection.

See [SSH setup](ssh.md) for the files clipd edits and how it matches hosts and accounts.

## Security

SSH encrypts forwarded traffic, verifies the host key and authenticates your
account. Programs running as your user on a forwarded host can use that forward
to write to your clipboard or send files to your computer. Only forward clipd
to accounts whose programs you trust with that access.

The daemon listens on a UNIX socket with mode `0600`. The remote socket is in
a `0700` directory. Its permissions are controlled by sshd, whose default bind
mask is `0177` (socket mode `0600`). Client-side bind-mask settings do not control
a remote forward.

Received files have mode `0600`, directories `0700`. Files are not made
executable, and macOS quarantine is applied where possible. Drop paths are
validated and existing files are not overwritten. Connections, concurrent work,
payloads and transfer time are bounded.

See [SECURITY.md](../SECURITY.md) for the security boundary and known limitations.

## Development

Run `make check` for formatting, vet and race tests. CI requires sh, dash,
Bash, Zsh, OpenBSD nc (macOS nc on Macs), and socat, installing missing test
tools so both supported transports are exercised.

For local macOS development, `make reinstall` builds and installs the executable,
requests a service restart, and prints version and status information.

`CLIPD_TEST_SSHD=1 go test ./cmd/clipd -run TestSSHForwardLifecycle -v`
starts a temporary loopback-only sshd with temporary keys and configuration.
It tests transfer, stale-socket recovery, reconnect, and a live forward with
the receiver down. It opens no remote shell and does not install a service or
edit SSH configuration. Run it on a disposable runner with sshd available.

`go test ./internal/drop -run '^$' -bench BenchmarkExtract -benchtime=3x`
compares an 8 MiB file with 256 files totaling 8 MiB, including file sync and
macOS quarantine. `-bench BenchmarkQuarantine` measures the native quarantine
helper separately on macOS. All output files are temporary.
