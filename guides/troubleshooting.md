# Troubleshooting

Check the receiver first.

```sh
clipd status
```

For the macOS login service, check `~/Library/Logs/clipd/clipd.log`.
Foreground `clipd serve` writes logs to its terminal.

| Symptom | What to check |
|---|---|
| `clipd: command not found` remotely | Run setup and open a new shell. For direct SSH commands, see [Commands over SSH](ssh.md#commands-over-ssh). |
| `clipd: no SSH forward at ...` | Connect using the destination passed to setup. Check for `ClearAllForwardings=yes` or an old shared connection. |
| Connection refused or `remote port forwarding failed` | See [Leftover sockets](#leftover-sockets). |
| `clipd: removed the unused socket at ...` | Log out and reconnect so SSH can create the forward. |
| Drop exceeds a size or file-count limit | Change the setting named in the error on the receiving computer, then restart it. |
| `clipd: could not confirm the copy.` or `clipd: could not confirm the drop.` | Check receiver status and logs. For drops, check the destination before retrying. Files may have arrived. |

If output is too large for the clipboard limit, save it as a file with
`command | clipd drop --name output.txt`.

## Leftover sockets

sshd normally leaves `~/.clipd/socket` behind when a session ends and refuses
to replace it on the next login. A live session may also already hold that path.

When clipd detects a stale socket, it removes it and asks you to reconnect.
Re-running setup applies the same check. A listener that accepts connections
is preserved even if the receiving daemon is unavailable. On macOS remotes,
`nc`'s silent failure is a heuristic for refusal. See [SECURITY.md](../SECURITY.md).

If you use SSH connection sharing, run `ssh -O exit <host>` on the receiving
computer before reconnecting. This closes the shared connection and all its
sessions.

## Optional server setting

On servers you administer, setting `StreamLocalBindUnlink yes` in the SSH
**server's** configuration lets sshd replace existing sockets when creating
forwards. This is server-wide and is not required for clipd. A new forward can
take over the socket path from an existing session.

Add this to the server's `/etc/ssh/sshd_config` or a configuration file it includes.

```text
StreamLocalBindUnlink yes
```

Validate the configuration on the server with `sudo sshd -t`, then reload the
SSH service using your operating system's service manager. Check the effective
setting with `sudo sshd -T | grep -i streamlocalbindunlink`.

On shared or work servers, ask the administrator. Setting this in your local
`~/.ssh/config` does not affect remote socket binding. The server must allow
UNIX socket forwarding for clipd to work.

## Missing tools

Setup needs a UNIX-socket-capable `nc` or `socat`. On Linux, `netcat-openbsd`
supports `-U` and `-N`. `netcat-traditional` does not support `-U`. macOS `nc`
uses different flags, which setup handles. Setup reports missing tools but does
not install packages. Without `tar`, clipboard copies and named stdin drops
still work.

Fish, csh and tcsh cannot load the function. Follow setup's instructions to
open `sh` and source the installed function.
