# Configuration

Settings are in `~/.config/clipd/config.json` by default. `clipd install` writes
this file and preserves existing values. Without a config file, the receiver
uses these defaults.

```json
{
  "address": "~/.clipd.sock",
  "drop_dir": "~/Drop",
  "max_payload_bytes": "10 MiB",
  "max_drop_bytes": "256 MiB",
  "max_drop_files": 256,
  "max_concurrent": 8,
  "max_transfer_seconds": 1800
}
```

For example, to allow up to 5 GiB per drop, change `max_drop_bytes` to
`"5 GiB"`, then restart the receiver. The drop size and file-count limits apply
to **all files in one invocation combined**.

| Setting | Meaning | Maximum |
|---|---|---|
| `address` | local UNIX socket path | — |
| `drop_dir` | destination for received files | — |
| `max_payload_bytes` | size of one clipboard copy | 1 GiB |
| `max_drop_bytes` | total file bytes in one drop | 1 TiB |
| `max_drop_files` | files in one drop | 65536 |
| `max_concurrent` | simultaneous copies and drops | 64 |
| `max_transfer_seconds` | time allowed for one transfer | 86400 seconds (24 hours) |

The two byte limits accept integer bytes or quoted whole-number sizes.

- `5368709120` and `"5 GiB"` mean the same size.
- `"5 GB"` means 5,000,000,000 bytes. GiB uses powers of 1024.
- Separate the number and unit with a space. Units are B, KB, MB, GB, TB,
  KiB, MiB, GiB and TiB, in any case.
- Fractions are not accepted. Use `"1536 MiB"` for exactly 1.5 GiB.

Times are integer seconds. Omitted settings use defaults. Numeric `0` also
selects the default. Unknown settings and invalid values are rejected.

`max_payload_bytes` multiplied by `max_concurrent` must not exceed 2 GiB.
This bounds buffered clipboard payloads. Allocation and other process memory
add overhead. Each concurrent drop can use up to `max_drop_bytes` of disk space.
Successfully received files remain until you remove them.

## Config paths and changes

With `XDG_CONFIG_HOME` set, the default file is
`$XDG_CONFIG_HOME/clipd/config.json`. Use `-config <path>` or `CLIPD_CONFIG` to
select another file. Setup and foreground operation do not create a config file.

For service installation, `address` and `drop_dir` must be absolute paths or
begin with `~/`. Relative paths in `clipd serve` resolve from its working directory.

Settings are read at startup. After editing, run `clipd restart` on macOS.
On Linux, stop and restart `clipd serve`.
