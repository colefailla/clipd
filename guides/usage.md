# Using clipd

Run these commands on a [configured remote host](ssh.md).

## Copy text

```sh
command | clipd
clipd notes.txt
clipd notes.txt other.txt
```

File arguments copy their contents to the receiving computer's clipboard.
Multiple files are concatenated. A successful copy reports the byte count.

```text
clipd: ok: copied 47 bytes
```

## Send files and folders

```sh
clipd drop report.pdf
clipd drop file1.txt file2.txt
clipd drop photos
clipd drop *.pdf
command | clipd drop --name output.txt
```

Drops go to `~/Drop` on the receiving computer by default.

- Files keep their names. If `report.pdf` exists, the new file becomes `report-1.pdf`.
- Folders keep their structure. A second `photos` becomes `photos-1`. Existing
  folders are never merged.
- Each path in one drop must have a distinct top-level name. For example,
  `clipd drop a/photos b/photos` fails before sending anything. Run
  `clipd drop a/photos` and `clipd drop b/photos` separately instead.
- Wildcards are expanded by your shell. `clipd drop photos/*` usually excludes
  hidden files. `clipd drop photos` sends the folder itself, including hidden files.
- Symlinks, hard links, devices and other special files are skipped. The reply
  reports how many were skipped.

Drops show progress in a terminal. Use `clipd drop --no-progress <file>` to hide
it. Piped input has no known size, so its progress has no percentage or ETA.

A successful drop exits 0 after the files have been saved. To delete the
original only after a successful transfer, chain the commands with `&&`.

```sh
clipd drop report.pdf && rm report.pdf
```

If a transfer is interrupted or its result cannot be confirmed, check the
destination before retrying. Files may have arrived, and a crash during
publication can leave only some of the files in place.

`--name` saves stdin as one file. If clipd itself fails to read stdin, it exits
with an error and a partial file may have arrived. In a pipeline, clipd cannot
detect failure in the preceding command. In Bash or Zsh, use `set -o pipefail`
to include that failure in the pipeline exit status. Slow or silent producers
are allowed within the [transfer time limit](config.md).

## Exit codes

```text
0   success
1   the receiver did not answer, or an operation failed
4   configuration error
64  usage error
```
