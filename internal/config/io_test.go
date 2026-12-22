package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// Modes written by CLI versions before the permission fix; used to set up files that must be repaired.
	legacyFilePermission os.FileMode = 0644
	legacyDirPermission  os.FileMode = 0755
	// A typical mode of a directory that the CLI does not own, e.g. one chosen with --config.
	sharedDirPermission os.FileMode = 0755
)

// writeLegacyConfig creates a config file and directory as older CLI versions did.
func writeLegacyConfig(t *testing.T, file string) {
	dir := filepath.Dir(file)
	require.NoError(t, os.MkdirAll(dir, legacyDirPermission))
	legacy := "contexts:\n  - name: default\n    context:\n      url: https://example.com\n      api-token: legacy-token\ncurrent-context: default\n"
	require.NoError(t, os.WriteFile(file, []byte(legacy), legacyFilePermission))
	// Set the modes explicitly, as MkdirAll and WriteFile are subject to the umask.
	require.NoError(t, os.Chmod(dir, legacyDirPermission))
	require.NoError(t, os.Chmod(file, legacyFilePermission))
}

func skipOnWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions are not applicable on Windows")
	}
}

func testConfig() *Config {
	return &Config{
		CurrentContext: "default",
		Contexts: []*NamedContext{
			{Name: "default", Context: &StsContext{URL: "https://example.com", APIToken: "secret-token", APIPath: "/api"}},
		},
	}
}

func assertMode(t *testing.T, path string, expected os.FileMode) {
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, expected, info.Mode().Perm(), path)
}

func TestWriteConfigCreatesOwnerOnlyFileAndDirectory(t *testing.T) {
	skipOnWindows(t)
	xdgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdgHome)

	require.NoError(t, WriteConfig("", testConfig()))

	assertMode(t, filepath.Join(xdgHome, ConfigFileDir), ConfigFilePathPermission)
	assertMode(t, filepath.Join(xdgHome, ConfigFileDir, ConfigFileName), ConfigFilePermission)
}

func TestWriteConfigRestrictsExistingWorldReadableFileAndDirectory(t *testing.T) {
	skipOnWindows(t)
	xdgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdgHome)
	dir := filepath.Join(xdgHome, ConfigFileDir)
	file := filepath.Join(dir, ConfigFileName)
	writeLegacyConfig(t, file)

	require.NoError(t, WriteConfig("", testConfig()))

	assertMode(t, dir, ConfigFilePathPermission)
	assertMode(t, file, ConfigFilePermission)
	cfg, err := ReadConfig("")
	require.Nil(t, err)
	assert.Equal(t, "secret-token", cfg.Contexts[0].Context.APIToken)
}

func TestWriteConfigWithExplicitPathDoesNotChangeDirectory(t *testing.T) {
	skipOnWindows(t)
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, sharedDirPermission))
	file := filepath.Join(dir, "custom.yaml")

	require.NoError(t, WriteConfig(file, testConfig()))

	assertMode(t, dir, sharedDirPermission)
	assertMode(t, file, ConfigFilePermission)
}

func TestWriteConfigKeepsSymlink(t *testing.T) {
	skipOnWindows(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "real.yaml")
	link := filepath.Join(dir, "config.yaml")
	writeLegacyConfig(t, target)
	require.NoError(t, os.Symlink(target, link))

	require.NoError(t, WriteConfig(link, testConfig()))

	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.Equal(t, os.ModeSymlink, info.Mode()&os.ModeSymlink)
	assertMode(t, target, ConfigFilePermission)
	cfg, cliErr := ReadConfig(link)
	require.Nil(t, cliErr)
	assert.Equal(t, "secret-token", cfg.Contexts[0].Context.APIToken)
}

func TestWriteConfigLeavesNoTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")

	require.NoError(t, WriteConfig(file, testConfig()))
	require.NoError(t, WriteConfig(file, testConfig()))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "config.yaml", entries[0].Name())
}

func TestRestrictConfigPermissionsRepairsWorldReadableDefaultConfig(t *testing.T) {
	skipOnWindows(t)
	xdgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdgHome)
	dir := filepath.Join(xdgHome, ConfigFileDir)
	file := filepath.Join(dir, ConfigFileName)
	writeLegacyConfig(t, file)

	repaired, err := RestrictConfigPermissions("")

	require.NoError(t, err)
	assert.True(t, repaired.FileWasExposed)
	assert.ElementsMatch(t, []string{file, dir}, repaired.Repaired)
	assert.Empty(t, repaired.Unfixable)
	assertMode(t, dir, ConfigFilePathPermission)
	assertMode(t, file, ConfigFilePermission)
}

func TestRestrictConfigPermissionsLeavesRestrictedConfigAlone(t *testing.T) {
	skipOnWindows(t)
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, WriteConfig(file, testConfig()))

	repaired, err := RestrictConfigPermissions(file)

	require.NoError(t, err)
	assert.Equal(t, PermissionRepair{}, repaired)
}

func TestRestrictConfigPermissionsIgnoresMissingConfig(t *testing.T) {
	repaired, err := RestrictConfigPermissions(filepath.Join(t.TempDir(), "missing.yaml"))

	require.NoError(t, err)
	assert.Equal(t, PermissionRepair{}, repaired)
}

func TestSymlinkedDefaultConfigDoesNotChangeTargetDirectory(t *testing.T) {
	skipOnWindows(t)
	xdgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdgHome)
	dotfiles := filepath.Join(t.TempDir(), "dotfiles")
	target := filepath.Join(dotfiles, "sts.yaml")
	writeLegacyConfig(t, target)
	ownedDir := filepath.Join(xdgHome, ConfigFileDir)
	require.NoError(t, os.MkdirAll(ownedDir, legacyDirPermission))
	require.NoError(t, os.Chmod(ownedDir, legacyDirPermission))
	require.NoError(t, os.Symlink(target, filepath.Join(ownedDir, ConfigFileName)))

	_, err := RestrictConfigPermissions("")
	require.NoError(t, err)
	require.NoError(t, WriteConfig("", testConfig()))

	assertMode(t, dotfiles, legacyDirPermission)
	assertMode(t, target, ConfigFilePermission)
	assertMode(t, ownedDir, ConfigFilePathPermission)
	repaired, err := RestrictConfigPermissions("")
	require.NoError(t, err)
	assert.Equal(t, PermissionRepair{}, repaired, "a second run must not report anything")
}

func TestWriteConfigFallsBackToInPlaceWriteWhenDirectoryIsNotWritable(t *testing.T) {
	skipOnWindows(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")
	writeLegacyConfig(t, file)
	const readOnlyDirPermission os.FileMode = 0555
	require.NoError(t, os.Chmod(dir, readOnlyDirPermission))
	t.Cleanup(func() { os.Chmod(dir, legacyDirPermission) }) //nolint:errcheck

	require.NoError(t, WriteConfig(file, testConfig()))

	assertMode(t, file, ConfigFilePermission)
	cfg, err := ReadConfig(file)
	require.Nil(t, err)
	assert.Equal(t, "secret-token", cfg.Contexts[0].Context.APIToken)
}

func TestWriteFileInPlaceRestrictsModeAndReplacesContent(t *testing.T) {
	skipOnWindows(t)
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("a much longer previous content that must be truncated\n"), legacyFilePermission))
	require.NoError(t, os.Chmod(file, legacyFilePermission))

	require.NoError(t, writeFileInPlace(file, []byte("new\n")))

	assertMode(t, file, ConfigFilePermission)
	b, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "new\n", string(b))
}

func TestRestrictConfigPermissionsIgnoresOwnerOnlyBits(t *testing.T) {
	skipOnWindows(t)
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, WriteConfig(file, testConfig()))
	const ownerOnlyExecutable os.FileMode = 0700
	require.NoError(t, os.Chmod(file, ownerOnlyExecutable))

	repaired, err := RestrictConfigPermissions(file)

	require.NoError(t, err)
	assert.Equal(t, PermissionRepair{}, repaired, "a file only the owner can access was not exposed")
}

func TestWriteConfigDoesNotTouchExistingConfigWhenWriteFails(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, WriteConfig(file, testConfig()))
	before, err := os.ReadFile(file)
	require.NoError(t, err)
	diskFull := errors.New("no space left on device")
	original := writeTempFile
	writeTempFile = func(*os.File, []byte) error { return diskFull }
	t.Cleanup(func() { writeTempFile = original })

	err = WriteConfig(file, &Config{CurrentContext: "other"})

	assert.ErrorIs(t, err, diskFull)
	after, readErr := os.ReadFile(file)
	require.NoError(t, readErr)
	assert.Equal(t, string(before), string(after), "the existing config must not be truncated")
	entries, readErr := os.ReadDir(filepath.Dir(file))
	require.NoError(t, readErr)
	assert.Len(t, entries, 1, "the temporary file must be removed")
}

func TestRestrictConfigPermissionsDirectoryOnlyIsNotReportedAsFileExposure(t *testing.T) {
	skipOnWindows(t)
	xdgHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdgHome)
	require.NoError(t, WriteConfig("", testConfig()))
	dir := filepath.Join(xdgHome, ConfigFileDir)
	require.NoError(t, os.Chmod(dir, legacyDirPermission))

	result, err := RestrictConfigPermissions("")

	require.NoError(t, err)
	assert.False(t, result.FileWasExposed, "the tokens were never readable, so no rotation advice is needed")
	assert.Equal(t, []string{dir}, result.Repaired)
}

func TestWriteConfigRefusesSymlinkInDirectoryWritableByOthers(t *testing.T) {
	skipOnWindows(t)
	shared := t.TempDir()
	const worldWritable os.FileMode = 0777
	require.NoError(t, os.Chmod(shared, worldWritable))
	victimFile := filepath.Join(t.TempDir(), "victim.txt")
	require.NoError(t, os.WriteFile(victimFile, []byte("keep me\n"), ConfigFilePermission))
	link := filepath.Join(shared, "sts.yaml")
	require.NoError(t, os.Symlink(victimFile, link))

	err := WriteConfig(link, testConfig())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "refusing to follow symlink")
	b, readErr := os.ReadFile(victimFile)
	require.NoError(t, readErr)
	assert.Equal(t, "keep me\n", string(b))
}

func TestAtomicWriteUnavailableErrorUnwraps(t *testing.T) {
	cause := errors.New("device or resource busy")
	var target errAtomicWriteUnavailable

	assert.ErrorIs(t, errAtomicWriteUnavailable{cause}, cause)
	assert.True(t, errors.As(error(errAtomicWriteUnavailable{cause}), &target))
}

func TestReadConfigTreatsEmptyFileAsMissingConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("  \n"), ConfigFilePermission))

	cfg, err := ReadConfig(file)

	assert.Nil(t, cfg)
	var readErr ReadConfError
	require.ErrorAs(t, err, &readErr)
	assert.True(t, readErr.IsMissingConfigFile)
}

func TestRestrictConfigPermissionsEmptyFileIsNotReportedAsTokenExposure(t *testing.T) {
	skipOnWindows(t)
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, nil, legacyFilePermission))
	require.NoError(t, os.Chmod(file, legacyFilePermission))

	result, err := RestrictConfigPermissions(file)

	require.NoError(t, err)
	assert.False(t, result.FileWasExposed)
	assert.Equal(t, []string{file}, result.Repaired)
}

func TestReadConfigParseErrorNamesFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("contexts: [not valid\n"), ConfigFilePermission))

	_, err := ReadConfig(file)

	require.NotNil(t, err)
	assert.Contains(t, err.Error(), "Fix or remove the config file "+file)
}

func TestWriteConfigThroughDanglingSymlinkCreatesTarget(t *testing.T) {
	skipOnWindows(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "sts.yaml")
	link := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.Symlink(filepath.Join("dotfiles", "sts.yaml"), link)) // relative and dangling

	require.NoError(t, WriteConfig(link, testConfig()))

	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.Equal(t, os.ModeSymlink, info.Mode()&os.ModeSymlink, "the symlink must be kept")
	assertMode(t, target, ConfigFilePermission)
}

func TestCreatesConfigAsRootForOtherUserIsFalseForNormalUser(t *testing.T) {
	if isRoot() {
		t.Skip("only meaningful when not running as root")
	}
	assert.False(t, CreatesConfigAsRootForOtherUser(filepath.Join(t.TempDir(), "config.yaml")))
}

func TestReadConfigTreatsDocumentWithoutConfigurationAsMissing(t *testing.T) {
	for name, content := range map[string]string{
		"document marker": "---\n",
		"null":            "null\n",
		"tilde":           "~\n",
		"only comments":   "# nothing here\n",
	} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "config.yaml")
			require.NoError(t, os.WriteFile(file, []byte(content), ConfigFilePermission))

			cfg, err := ReadConfig(file)

			assert.Nil(t, cfg)
			var readErr ReadConfError
			require.ErrorAs(t, err, &readErr)
			assert.True(t, readErr.IsMissingConfigFile)
			assert.Contains(t, err.Error(), "holds no configuration")
		})
	}
}
