package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/stackvista/stackstate-cli/internal/common"
	"github.com/stackvista/stackstate-cli/pkg/xdg"
	"go.yaml.in/yaml/v3"
)

const (
	ConfigFileDir  = "stackstate-cli"
	ConfigFileName = "config.yaml"
	// The config file holds API and service tokens, so it must only be accessible by its owner.
	ConfigFilePathPermission os.FileMode = 0700 // rwx------
	ConfigFilePermission     os.FileMode = 0600 // rw-------
)

func DefaultConfigPath() (string, error) {
	path, err := xdg.GetXDGConfigHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(path, ConfigFileDir, ConfigFileName), nil
}

func ReadConfig(file string) (*Config, common.CLIError) {
	if file == "" {
		path, err := DefaultConfigPath()
		if err != nil {
			return nil, ReadConfError{RootCause: err, IsMissingConfigFile: true}
		}

		file = path
	}

	b, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ReadConfError{RootCause: err, IsMissingConfigFile: true}
		}
		return nil, ReadConfError{RootCause: err, Path: file}
	}

	// An empty file (e.g. created with touch or an empty mount) is treated like a missing one: commands then use the
	// connection details from flags or environment variables, and `sts context save` creates the first context.
	if len(bytes.TrimSpace(b)) == 0 {
		return nil, ReadConfError{RootCause: errEmptyConfigFile, IsMissingConfigFile: true, Path: file}
	}

	cfg, err := unmarshalYAMLConfig(b)
	// A document with only comments (EOF) or only "---", "null" or "~" (nil) holds no configuration either.
	if errors.Is(err, io.EOF) || (err == nil && cfg == nil) {
		return nil, ReadConfError{RootCause: errEmptyConfigFile, IsMissingConfigFile: true, Path: file}
	}
	if err != nil {
		return nil, ReadConfError{RootCause: err, Path: file}
	}
	return cfg, nil
}

var errEmptyConfigFile = errors.New("the config file is empty")

func unmarshalYAMLConfig(b []byte) (*Config, error) {
	dec := yaml.NewDecoder(bytes.NewBuffer(b))
	cfg := &Config{}
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// CreatesConfigAsRootForOtherUser reports whether writing the config would create a new file owned by root in a
// location owned by another user, e.g. `sudo sts context save` with the user's home directory. The user could then
// not read the configuration.
func CreatesConfigAsRootForOtherUser(file string) bool {
	if !isRoot() {
		return false
	}
	target, _, err := resolveConfigPath(file)
	if err != nil {
		return false
	}
	if _, err := os.Stat(target); err == nil {
		return false // an existing file is written in place and keeps its owner
	}
	for dir := filepath.Dir(target); ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil {
			uid, ok := fileOwner(info)
			return ok && uid != 0
		}
		if parent := filepath.Dir(dir); parent == dir {
			return false
		}
	}
}

func WriteConfig(file string, cfg *Config) error {
	target, ownedDir, err := resolveConfigPath(file)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(target), ConfigFilePathPermission); err != nil {
		return err
	}
	if ownedDir != "" {
		if err := os.MkdirAll(ownedDir, ConfigFilePathPermission); err != nil {
			return err
		}
		if err := restrictMode(ownedDir, ConfigFilePathPermission); err != nil {
			return err
		}
	}

	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return writeConfigFile(target, b)
}

// resolveConfigPath returns the file to write to and, for the default location, the directory that the CLI owns.
// A symlinked config file (e.g. from a dotfiles repository) is resolved so the symlink is kept, but only the CLI's
// own directory is ever tightened: the symlink target's directory, or a directory chosen with --config, may be shared.
func resolveConfigPath(file string) (target string, ownedDir string, err error) {
	if file == "" {
		file, err = DefaultConfigPath()
		if err != nil {
			return "", "", err
		}
		ownedDir = filepath.Dir(file)
	}

	target = file
	linkInfo, err := os.Lstat(file)
	if err != nil || linkInfo.Mode()&os.ModeSymlink == 0 {
		return target, ownedDir, nil
	}

	// Another user could plant a symlink, e.g. in /tmp, to redirect the write to a file of ours.
	if dirInfo, err := os.Stat(filepath.Dir(file)); err == nil && untrustedSymlink(linkInfo, dirInfo) {
		return "", "", fmt.Errorf("refusing to follow symlink %s: it may have been created by another user", file)
	}

	if resolved, err := filepath.EvalSymlinks(file); err == nil {
		return resolved, ownedDir, nil
	}
	// A dangling symlink (e.g. into a dotfiles repository) is kept: the file is created at its target.
	dest, err := os.Readlink(file)
	if err != nil {
		return "", "", err
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(filepath.Dir(file), dest)
	}
	return dest, ownedDir, nil
}

// errAtomicWriteUnavailable marks failures where the file can still be written in place, e.g. a config file that is
// bind-mounted into a container (rename fails), a directory that is not writable, or a file locked on Windows.
type errAtomicWriteUnavailable struct{ err error }

func (e errAtomicWriteUnavailable) Error() string { return e.err.Error() }
func (e errAtomicWriteUnavailable) Unwrap() error { return e.err }

// writeConfigFile writes the config atomically where possible. An existing file owned by another user is written in
// place, so it keeps its owner (e.g. after `sudo sts context save` with the user's home directory).
func writeConfigFile(file string, data []byte) error {
	if info, err := os.Stat(file); err == nil && !ownedByCurrentUser(info) {
		return writeFileInPlace(file, data)
	}

	err := writeFileAtomic(file, data)
	var unavailable errAtomicWriteUnavailable
	if !errors.As(err, &unavailable) {
		// Other errors, such as a full disk, are returned as-is: writing in place could then destroy the existing file.
		return err
	}
	if inPlaceErr := writeFileInPlace(file, data); inPlaceErr != nil {
		return fmt.Errorf("%w (atomic write also failed: %v)", inPlaceErr, err)
	}
	return nil
}

// writeTempFile writes the data to the temporary file; tests replace it to simulate write errors such as a full disk.
var writeTempFile = func(f *os.File, data []byte) error {
	_, err := f.Write(data)
	return err
}

// writeFileAtomic writes to a temporary file that is created with owner-only permissions and then renames it over
// the target. The file is therefore never readable by others, and an existing file with a wider mode is replaced.
func writeFileAtomic(file string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(file), "."+filepath.Base(file)+".tmp-*")
	if err != nil {
		return atomicWriteError(err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			os.Remove(tmpName) //nolint:errcheck
		}
	}()

	if err = writeTempFile(tmp, data); err != nil {
		tmp.Close() //nolint:errcheck
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close() //nolint:errcheck
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}

	if err = os.Rename(tmpName, file); err != nil {
		return atomicWriteError(err)
	}
	return nil
}

func atomicWriteError(err error) error {
	if canWriteInPlaceAfter(err) {
		return errAtomicWriteUnavailable{err}
	}
	return err
}

// writeFileInPlace restricts the mode before truncating and writing, so the tokens are never written to a file that
// others can read. If the mode cannot be restricted (e.g. the file is owned by another user), nothing is written.
func writeFileInPlace(file string, data []byte) error {
	// O_NOFOLLOW: the path was checked (and symlinks resolved) before, so a symlink here means the file was swapped.
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|openNoFollow, ConfigFilePermission)
	if err != nil {
		return err
	}
	if err := f.Chmod(ConfigFilePermission); err != nil {
		f.Close() //nolint:errcheck
		return fmt.Errorf("could not restrict permissions of %s: %w", file, err)
	}
	if err := f.Truncate(0); err != nil {
		f.Close() //nolint:errcheck
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close() //nolint:errcheck
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close() //nolint:errcheck
		return err
	}
	return f.Close()
}

// PermissionRepair is the result of RestrictConfigPermissions.
type PermissionRepair struct {
	// FileWasExposed is true when the config file itself, which holds the tokens, was accessible by others.
	FileWasExposed bool
	// Repaired lists the paths whose group and other access was removed.
	Repaired []string
	// Unfixable lists exposed paths that cannot be restricted, e.g. files owned by another user, read-only mounts
	// such as Kubernetes Secrets, or file systems that ignore permission changes.
	Unfixable []string
}

// RestrictConfigPermissions removes group and other access from an existing config file, and from the CLI's own
// config directory when the default location is used. A missing file is not an error.
func RestrictConfigPermissions(file string) (PermissionRepair, error) {
	result := PermissionRepair{}
	// POSIX permission bits are not meaningful on Windows.
	if runtime.GOOS == "windows" {
		return result, nil
	}

	target, ownedDir, err := resolveConfigPath(file)
	if err != nil {
		return result, err
	}
	if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
		return result, nil
	}

	targets := []permTarget{{target, ConfigFilePermission}}
	if ownedDir != "" {
		targets = append(targets, permTarget{ownedDir, ConfigFilePathPermission})
	}

	for _, t := range targets {
		info, err := os.Stat(t.path)
		if err != nil {
			return result, err
		}
		if !accessibleByOthers(info) {
			continue
		}
		// Only a file that holds tokens needs them rotated; e.g. an empty file does not.
		if t.path == target && holdsTokens(t.path) {
			result.FileWasExposed = true
		}
		if !ownedByCurrentUser(info) || os.Chmod(t.path, t.mode) != nil {
			result.Unfixable = append(result.Unfixable, t.path)
			continue
		}
		// Some file systems (e.g. WSL drvfs, SMB/NFS mounts) accept chmod without applying it.
		if info, err := os.Stat(t.path); err != nil || accessibleByOthers(info) {
			result.Unfixable = append(result.Unfixable, t.path)
			continue
		}
		result.Repaired = append(result.Repaired, t.path)
	}

	return result, nil
}

// holdsTokens reports whether the config file contains a token key ("api-token" or "service-token").
func holdsTokens(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return true // assume the worst
	}
	return bytes.Contains(b, []byte("api-token:")) || bytes.Contains(b, []byte("service-token:"))
}

type permTarget struct {
	path string
	mode os.FileMode
}

// accessibleByOthers reports whether group or other users have any permission on the path.
func accessibleByOthers(info os.FileInfo) bool {
	return info.Mode().Perm()&0o077 != 0
}

func restrictMode(path string, mode os.FileMode) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil || !accessibleByOthers(info) {
		return err
	}
	return os.Chmod(path, mode)
}
