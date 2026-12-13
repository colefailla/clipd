# SSH

## Set up a remote host

Replace `<host>` with your usual SSH alias, hostname or `user@hostname`.
Use the same destination for setup and subsequent connections.

Run setup on your Mac or Linux desktop.

```sh
clipd setup <host>
```

Setup adds a shell function to the remote startup file and a socket forward to
your local `~/.ssh/config`. It creates a private `~/.clipd` directory on the
remote host. It backs up existing files before their first change and preserves
content outside its marked blocks.

Exit any old remote shell and open a new connection.

```sh
ssh <host>
```

If you use SSH connection sharing, [close the shared connection](troubleshooting.md#leftover-sockets)
before reconnecting.

Try a copy in the new remote shell.

```sh
printf 'hello from remote\n' | clipd
```

Paste on your receiving computer. You should see `hello from remote`.

Repeat setup for each host you use. See [SSH setup details](#ssh-setup-details)
for startup files, aliases, account matching, and a preview option.

## SSH setup details

Setup writes a marked function block into `~/.bashrc`, `~/.zshrc` or `~/.profile`
on the remote host and a marked forward block into your local `~/.ssh/config`.
Running setup again replaces the marked blocks. The local forward block stays
in place, preserving the scope of any following SSH settings.
If local clipd markers overlap or are unmatched, setup leaves the SSH config
untouched and asks you to repair them.
The first backup of each existing file is kept with a `.clipd-backup` suffix.
It is a recovery copy from before the first change, not a current snapshot.

To preview the changes, use `-print`.

```sh
clipd setup -print <host>
```

This connects to inspect the host but does not write the proposed changes.

Aliases, hostnames, IPv4 addresses and `user@hostname` are accepted. For IPv6,
use an SSH alias with the address as its `HostName`. Set up each destination
spelling you use. An alias and its full hostname need separate blocks.

Setup scopes each forward to the account it connected to. Different accounts
on the same server are configured separately. If an alias changes accounts,
rerun setup. Put the host's `User` setting before its clipd block. Setup uses
`ssh -G` when available to check that the expected forward applies, even when
the block is unchanged. If another forward points the same remote socket at
a different target, setup leaves the local SSH config untouched. Remove or
update the conflicting forward and rerun setup. This check cannot verify
that sshd will create the socket.

## Commands over SSH

A command sent directly through SSH may not load the startup file containing
clipd. For Bash or Zsh, request an interactive shell explicitly.

```sh
ssh <host> 'bash -ic "clipd drop report.pdf"'
ssh <host> 'zsh -ic "clipd drop report.pdf"'
```

Use the command for the remote shell you configured. Quote filenames that contain spaces.

```sh
ssh <host> "bash -ic 'clipd drop \"report final.pdf\"'"
```

This loads the entire interactive startup file, including any output or tmux
startup commands, and may write shell history. Without a terminal, Bash may
print a job-control warning. `ssh -t` supplies a terminal but does not make
the shell interactive by itself. Avoid it for piped binary input.

On Debian, Bash's usual `.bashrc` guard skips the function in non-interactive
shells. Moving the clipd block above that return is another option. Zsh loads
`.zshrc` for interactive shells. A custom `ZDOTDIR` may point somewhere other
than the `~/.zshrc` file setup writes.
