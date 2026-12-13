package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// sshQuote quotes a path and escapes SSH percent expansion.
func sshQuote(v string) string {
	return `"` + strings.ReplaceAll(v, "%", "%%") + `"`
}

// validSSHValue rejects values that cannot be encoded by sshQuote.
func validSSHValue(what, v string) error {
	if v == "" {
		return fmt.Errorf("%s is empty", what)
	}
	if i := strings.IndexAny(v, "\"\\\n\r"); i >= 0 {
		return fmt.Errorf("%s %q contains %q, which an ssh config cannot carry", what, v, string(v[i]))
	}
	return nil
}

// validHostPattern requires a literal destination rather than an SSH pattern.
func validHostPattern(host string) error {
	if host == "" {
		return errors.New("the ssh destination has no host")
	}
	if strings.HasPrefix(host, "-") {
		return errors.New("the ssh host cannot start with a dash")
	}
	if i := strings.IndexAny(host, "*?!,/: \t"); i >= 0 {
		return fmt.Errorf("ssh destination %q contains %q; setup writes a block for one named host, so give it one",
			host, string(host[i]))
	}
	return validSSHValue("ssh destination", host)
}

// validateDestination checks a destination before passing it to ssh.
func validateDestination(destination string) error {
	if strings.HasPrefix(destination, "-") {
		return errors.New("the ssh destination cannot start with a dash")
	}
	user, host := splitDestination(destination)
	if err := validHostPattern(host); err != nil {
		return err
	}
	if strings.Contains(destination, "@") {
		return validSSHUser(user)
	}
	return nil
}

// Match user accepts patterns, so account names must be literal.
func validSSHUser(user string) error {
	if err := validSSHValue("ssh user", user); err != nil {
		return err
	}
	if strings.ContainsAny(user, "*?!, %@\t") {
		return fmt.Errorf("ssh user %q cannot be represented as a literal account match", user)
	}
	return nil
}

// sshBlockFor matches the destination spelling and the account found by setup.
// Markers retain the original spelling so rerunning setup replaces older blocks.
func sshBlockFor(destination, account, remoteSocket, localSocket string) (string, error) {
	if err := validateDestination(destination); err != nil {
		return "", err
	}
	user, host := splitDestination(destination)
	if user != "" {
		account = user
	}
	if err := validSSHUser(account); err != nil {
		return "", err
	}
	if err := validSSHValue("remote socket path", remoteSocket); err != nil {
		return "", err
	}
	if err := validSSHValue("local socket path", localSocket); err != nil {
		return "", err
	}
	start, end := sshMarkers(destination)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", start)
	// originalhost matches the alias before HostName substitution.
	fmt.Fprintf(&b, "Match originalhost %s user %s\n", sshQuote(host), sshQuote(account))
	fmt.Fprintf(&b, "  RemoteForward %s %s\n", sshQuote(remoteSocket), sshQuote(localSocket))
	// sshd controls the remote socket's bind mask and unlink policy.
	// Reset scope: the marker alone does not end an SSH configuration section.
	fmt.Fprintf(&b, "Host *\n%s\n", end)
	return b.String(), nil
}

// installSSHConfig replaces one destination's managed block and preserves the
// first backup. Existing config symlinks are retained by updating their targets.
func installSSHConfig(ctx context.Context, destination, block, remoteSocket, localSocket string) (path string, changed bool, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, fmt.Errorf("locate home directory: %w", err)
	}
	dir := filepath.Join(home, ".ssh")
	path = filepath.Join(dir, "config")

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return path, false, fmt.Errorf("create %s: %w", dir, err)
	}
	writePath, err := resolvedWritePath(path)
	if err != nil {
		return path, false, err
	}

	existing, err := os.ReadFile(writePath)
	if err != nil && !os.IsNotExist(err) {
		return path, false, fmt.Errorf("read %s: %w", path, err)
	}

	content := string(existing)
	blocks, err := managedBlocks(content)
	if err != nil {
		return path, false, fmt.Errorf("%s: %w", path, err)
	}
	start, _ := sshMarkers(destination)
	current, found := blocks[start]
	// Remove the pre-destination block to avoid forwarding the same socket twice.
	if legacy, ok := blocks[blockStart]; ok {
		content = content[:legacy.from] + content[legacy.to:]
		if current.from >= legacy.to {
			current.from -= legacy.to - legacy.from
			current.to -= legacy.to - legacy.from
		}
	}

	var updated string
	if found {
		// Keep the Host * reset ahead of any directives that follow the block.
		updated = content[:current.from] + block + content[current.to:]
	} else {
		updated = strings.TrimRight(content, "\n")
		if updated != "" {
			updated += "\n\n"
		}
		updated += block
	}

	// Settings outside an unchanged block can prevent its Match from applying.
	if err := verifySSHConfig(ctx, updated, destination, remoteSocket, localSocket); err != nil {
		return path, false, err
	}
	if string(existing) == updated {
		return path, false, nil
	}
	// Retain the first pre-clipd backup across repeated setup runs.
	backup := path + ".clipd-backup"
	if len(existing) > 0 {
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(backup, existing, 0o600); err != nil {
				return path, false, fmt.Errorf("back up %s: %w", path, err)
			}
		}
	}
	if err := writeFileAtomic(writePath, []byte(updated), 0o600); err != nil {
		return path, false, err
	}
	return path, true, nil
}

// resolvedWritePath preserves a config symlink while retaining atomic writes.
//
// Replacing ~/.ssh/config itself would replace the symlink, which is a common
// way to manage dotfiles. Resolve an existing link once and atomically replace
// its regular-file target instead. A dangling link is refused: guessing where
// to create its target could write outside the user's intended location.
func resolvedWritePath(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", fmt.Errorf("inspect %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("refusing to replace %s: it is not a regular file", path)
		}
		return path, nil
	}

	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", path, err)
	}
	targetInfo, err := os.Stat(target)
	if err != nil {
		return "", fmt.Errorf("inspect target of %s: %w", path, err)
	}
	if !targetInfo.Mode().IsRegular() {
		return "", fmt.Errorf("refusing to replace %s: its target %s is not a regular file", path, target)
	}
	return target, nil
}

// ssh -G checks the effective client settings, not sshd policy or socket creation.
// If validation cannot be started, setup proceeds.
func verifySSHConfig(ctx context.Context, content, destination, remoteSocket, localSocket string) error {
	f, err := os.CreateTemp("", "clipd-sshcheck-*")
	if err != nil {
		return nil
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return nil
	}
	if err := f.Close(); err != nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ssh", "-G", "-F", f.Name(), destination)
	stderr := &capWriter{max: maxProbeOutput}
	cmd.Stderr = stderr
	stdout := &capWriter{max: maxProbeOutput + 1}
	cmd.Stdout = stdout
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("the generated SSH configuration would not parse: %s", msg)
	}
	if stdout.b.Len() > maxProbeOutput {
		return fmt.Errorf("ssh -G output for %s was too large to verify the clipd forward", destination)
	}
	// ssh -G prints unquoted paths with spaces. Match the known socket prefix
	// and check every target, even after finding the expected forward.
	prefix := "remoteforward " + remoteSocket + " "
	found := false
	for line := range strings.SplitSeq(stdout.String(), "\n") {
		target, ok := strings.CutPrefix(line, prefix)
		if !ok {
			continue
		}
		if target != localSocket {
			return fmt.Errorf("conflicting RemoteForward for %s on %s. Remove or update the other forward for this socket", remoteSocket, destination)
		}
		found = true
	}
	if found {
		return nil
	}
	return fmt.Errorf("ssh -G for %s did not include the expected clipd RemoteForward. Place the host's User setting before the clipd block and check ClearAllForwardings", destination)
}

// writeFileAtomic replaces a file using a temporary in the same directory.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, filepath.Base(path)+".clipd-*")
	if err != nil {
		return fmt.Errorf("create a temporary file in %s: %w", dir, err)
	}
	tmp := f.Name()
	// A no-op once the rename below has succeeded.
	defer os.Remove(tmp)

	if err := f.Chmod(perm); err != nil {
		f.Close()
		return fmt.Errorf("restrict %s: %w", tmp, err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}

type blockRange struct{ from, to int }

// Validate every destination together so replacing one block cannot swallow
// another host's settings. Ranges include both marker lines.
func managedBlocks(s string) (map[string]blockRange, error) {
	blocks := make(map[string]blockRange)
	var start, end string
	var from, offset int
	for raw := range strings.SplitAfterSeq(s, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == blockStart || strings.HasPrefix(line, sshStartPrefix) && strings.HasSuffix(line, sshStartSuffix):
			if _, seen := blocks[line]; seen || start != "" {
				return nil, fmt.Errorf("duplicate or nested %q; fix the clipd markers by hand", line)
			}
			start, from = line, offset
			end = blockEnd
			if line != blockStart {
				_, end = sshMarkers(strings.TrimSuffix(strings.TrimPrefix(line, sshStartPrefix), sshStartSuffix))
			}
		case line == blockEnd || strings.HasPrefix(line, sshEndPrefix) && strings.HasSuffix(line, sshEndSuffix):
			if line != end {
				return nil, fmt.Errorf("unexpected %q; fix the clipd markers by hand", line)
			}
			blocks[start] = blockRange{from, offset + len(raw)}
			start, end = "", ""
		}
		offset += len(raw)
	}
	if start != "" {
		return nil, fmt.Errorf("found %q with no matching %q; fix the clipd markers by hand", start, end)
	}
	return blocks, nil
}
