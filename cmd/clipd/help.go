package main

var helpTopics = map[string]string{
	"serve": `Usage: clipd serve [options]

Run the receiver in the foreground. Press Ctrl-C to stop.

Options:
  -address <path>   UNIX socket path
  -drop-dir <path>  destination for received files
  -config <path>    config file
  -verbose, -v     enable diagnostic logs

Built-in defaults:
  socket  ~/.clipd.sock
  drops   ~/Drop

Configuration overrides defaults; command options override configuration.
Relative paths resolve from the current working directory.

macOS: use 'clipd install' to run at login.
Linux: run in a graphical session with wl-copy, xclip, or xsel.`,

	"setup": `Usage: clipd setup [options] <host>

Run on the receiving computer to configure an SSH host.
Setup connects to the host, checks for nc or socat, and writes:

  On the host:  a clipd function in ~/.bashrc, ~/.zshrc or ~/.profile,
                plus a private ~/.clipd directory for the socket.
                No binary or service is installed.
  Locally:      a block in ~/.ssh/config that forwards the host's socket
                to the local clipd socket.

Running setup again replaces the marked clipd blocks. The local SSH block
stays in place, preserving the scope of following settings. Existing files
are backed up to .clipd-backup files before the first change.

<host> can be an SSH alias, hostname, IPv4 address or user@host. Use the same
name you use when connecting. If you connect by two names, set up both.
For IPv6, use an SSH alias. Forwards match the connected account as well as
the destination. Put the host's User setting before its clipd block and
rerun setup if an alias changes accounts. If setup reports a conflicting
RemoteForward, check for another target for the same remote socket.

Log out and reconnect afterwards to use the forward. Run setup again
when you need to update the host's clipd function.

Options:
  -print    show the proposed changes without writing them

To remove the setup, delete the marked clipd blocks from your local SSH
config and the host's shell startup file.
See Troubleshooting in the README for connection and leftover-socket problems.`,

	"drop": `clipd drop [--no-progress] <file-or-folder> ...
command | clipd drop --name <filename>

Run on the remote host. Sends files and folders to the receiving computer's
configured drop folder (default: ~/Drop).

  clipd drop report.pdf               send report.pdf
  clipd drop photos                   send the folder and keep its structure
  clipd drop photos/*                 send the items matched by your shell
  journalctl -u nginx | clipd drop --name nginx.log

Send paths with the same top-level name in separate drops. For example,
send a/photos and b/photos separately to receive photos and photos-1.

Existing files are never overwritten. A second report.pdf arrives as
report-1.pdf. clipd reports success after the receiving computer has saved
the drop, so you can use:

  clipd drop report.pdf && rm report.pdf

Symlinks and other special files are skipped, never followed.
The reply tells you how many were skipped.

If clipd fails to read stdin for --name, it reports an error. A partial file
may have arrived. Check the destination before retrying.

Drops show progress in a terminal. Use --no-progress to hide it.

Default limits: 256 MiB and 256 files per drop, 30 minutes per transfer.
Errors identify the limit you hit. Run 'clipd help config' on the receiving
computer for settings and limits.

To run a drop over SSH without opening a shell first:

  ssh host 'bash -ic "clipd drop report.pdf"'

Use zsh -ic on Zsh hosts. ssh -t alone does not load the interactive shell
startup file. See the README for quoting and shell startup details.`,

	"config": `clipd help config

The config file is optional. Without it, clipd uses the defaults below.
'clipd install' writes the file and preserves existing settings.

Default path: ~/.config/clipd/config.json
With XDG_CONFIG_HOME set: $XDG_CONFIG_HOME/clipd/config.json
Use -config <path> or CLIPD_CONFIG to select a different file.

  setting                default        meaning
  address                ~/.clipd.sock  UNIX socket path
  drop_dir               ~/Drop         folder for received files
  max_payload_bytes      "10 MiB"       bytes per clipboard copy (max 1 GiB)
  max_drop_bytes         "256 MiB"      bytes per drop (max 1 TiB)
  max_drop_files         256            files per drop (max 65536)
  max_concurrent         8              copies and drops at once (max 64)
  max_transfer_seconds   1800           seconds per transfer (30 minutes; max 24 hours)

Byte limits accept integer bytes or quoted whole-number sizes: "5 GB" or
"5 GiB". Separate the number and unit with a space. Units are case-insensitive:
B, KB, MB, GB, TB, KiB, MiB, GiB, TiB. GB is 1000000000 bytes;
GiB is 1073741824 bytes. Fractions are not accepted; use "1536 MiB" for 1.5 GiB.
Times remain integer seconds; one hour is 3600.

Install writes exact whole-unit sizes where possible. Existing numeric configs
still work. Before downgrading to an older binary, convert strings to bytes.

Omitted settings use their defaults. For numeric limits, 0 also uses the
default; it does not mean unlimited. Unknown settings are rejected.
max_payload_bytes multiplied by max_concurrent must not exceed 2 GiB.

For 'clipd install', address and drop_dir must be absolute or begin with ~/.
Relative paths in foreground 'clipd serve' use its working directory.

Settings are read when the daemon starts. On macOS, run 'clipd restart'
after editing them. On Linux, stop and restart 'clipd serve'.

'clipd status' shows the resolved config and, for the macOS login service,
warns when the file has been edited since the daemon started.
Obsolete settings from pre-socket releases are rejected.`,

	"security": `clipd help security

SSH encrypts forwarded traffic, verifies the host key and authenticates
your account. clipd uses private UNIX sockets and adds no separate password
or encryption layer.

On the remote host, the socket is inside your private ~/.clipd directory.
Other ordinary accounts cannot use it, but anything running as your user
can write to the receiving computer's clipboard and send it files.
Only forward clipd to accounts whose programs you trust with that access.

Received files stay inside the configured drop folder, never overwrite
existing files, and are not given executable permissions. Symlinks and
other special files are skipped.

Sizes, file counts, connections and transfer time are bounded.
These limits do not cap the total size of files you keep over time.

SECURITY.md in the repository describes the guarantees and known exceptions.`,

	"install": `Usage: clipd install [options]

macOS only. Starts clipd now and at login, and restarts it if it crashes.
Installs ~/Library/LaunchAgents/com.clipd.agent.plist for your user account.
No sudo is needed.

Waits up to 5 seconds for the receiver to respond. If it does not respond,
exits 1 and leaves the service installed; check the reported log path.

It also writes the selected config file with all settings filled in,
preserving existing values. The default is ~/.config/clipd/config.json;
XDG_CONFIG_HOME, -config or CLIPD_CONFIG can select another path.

Options:
  -exec <path>   clipd binary to run (default: this binary)`,

	"restart": `Usage: clipd restart

macOS only. Stops and restarts the installed clipd login service.
Run this after editing the config so the daemon reads the new settings.

Waits up to 5 seconds for the receiver on the installed service's socket.
Uses the service's configuration, regardless of this shell's -config or
CLIPD_CONFIG. Exits 1 if the receiver does not respond; check the log.

'clipd status' warns if the config file has been edited since the service
started.

Requests a restart with:

  launchctl kickstart -k gui/$(id -u)/com.clipd.agent`,

	"uninstall": `Usage: clipd uninstall

macOS only. Stops the daemon and removes its login service. Everything else
clipd created stays where it is:

On this computer:
  ~/.config/clipd/config.json      settings
  ~/Drop/                          files you received
  ~/Library/Logs/clipd/            the daemon's log
  ~/.ssh/config                    one marked clipd block per host
  ~/.ssh/config.clipd-backup       your SSH config from before the first setup

On each host you set up:
  ~/.bashrc, ~/.zshrc or ~/.profile   the clipd function, in a marked block
  ...clipd-backup                     a copy from before the first setup
  ~/.clipd/                           a private folder for the socket

To remove them, delete the marked clipd blocks and these files. The clipd
binary stays wherever you installed it.`,

	"status": `Usage: clipd status

Shows the resolved config and checks whether the daemon answers.
On macOS, it also shows the login service's state and log path.

It talks to the daemon rather than checking only for a socket file,
which can remain after a crash.

The displayed settings come from the config file, not from the running
daemon. For the macOS login service, status warns about edits made since
the daemon started.

Exits 0 when the daemon answers and 1 when it does not.
Config and command errors have separate exit codes.
You can use 'clipd status && ...' in scripts.`,

	"version": `Usage: clipd version

Shows the version, commit and build date, plus the Go version and platform
it was built for.`,

	"help": `Usage: clipd help [topic]

With no topic, shows the overview.
Topics: serve, setup, drop, config, security, install, restart, uninstall,
status, version.`,
}

// Keep both help entry points identical, including global options.
func commandHelp(name, text string) string {
	switch name {
	case "setup", "install", "status", "uninstall":
		return text + "\n\nGlobal options:\n  -config <path>  use a different config file\n  -verbose, -v    enable diagnostic logs"
	default:
		return text
	}
}
