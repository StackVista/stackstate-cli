package context

import (
	"encoding/json"
	"os"
	"runtime"
	"testing"

	"github.com/stackvista/stackstate-cli/internal/config"
	"github.com/stackvista/stackstate-cli/internal/di"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func jsonOutput(t *testing.T, cli *di.MockDeps) string {
	require.Len(t, *cli.MockPrinter.PrintJsonCalls, 1)
	out, err := json.Marshal((*cli.MockPrinter.PrintJsonCalls)[0])
	require.NoError(t, err)
	return string(out)
}

func TestContextShowJsonRawIncludesToken(t *testing.T) {
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)

	_, err := di.ExecuteCommandWithContext(&cli.Deps, ShowCommand(&cli.Deps), "-o", "json", "--raw")

	require.NoError(t, err)
	assert.Contains(t, jsonOutput(t, &cli), `"api-token":"apiToken"`)
}

func TestContextListJsonRawIncludesTokens(t *testing.T) {
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)

	_, err := di.ExecuteCommandWithContext(&cli.Deps, ListCommand(&cli.Deps), "-o", "json", "--raw")

	require.NoError(t, err)
	out := jsonOutput(t, &cli)
	assert.Contains(t, out, `"api-token":"apiToken"`)
	assert.Contains(t, out, `"service-token":"svctok-xxxx"`)
}

func TestContextSaveJsonDoesNotPrintToken(t *testing.T) {
	cli, cmd := setupSaveCmd(t)
	setupConfig(t, cli)

	_, err := di.ExecuteCommandWithContext(&cli.Deps, cmd, "--name", "baz", "--url", "http://baz.com", "--api-token", "my-secret", "-o", "json")

	require.NoError(t, err)
	out := jsonOutput(t, cli)
	assert.NotContains(t, out, "my-secret")
	assert.Contains(t, out, `"api-token":"REDACTED"`)

	cfg, cliErr := config.ReadConfig(cli.ConfigPath)
	require.Nil(t, cliErr)
	saved, cliErr := cfg.GetContext("baz")
	require.Nil(t, cliErr)
	assert.Equal(t, "my-secret", saved.Context.APIToken, "the config file must keep the real token")
}

func TestContextSaveJsonRawIncludesToken(t *testing.T) {
	cli, cmd := setupSaveCmd(t)
	setupConfig(t, cli)

	_, err := di.ExecuteCommandWithContext(&cli.Deps, cmd, "--name", "baz", "--url", "http://baz.com", "--api-token", "my-secret", "-o", "json", "--raw")

	require.NoError(t, err)
	assert.Contains(t, jsonOutput(t, cli), `"api-token":"my-secret"`)
}

func TestContextPermissionWarningDoesNotBreakJsonOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions are not applicable on Windows")
	}
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)
	const legacyFilePermission = 0644 // mode written by CLI versions before the permission fix
	require.NoError(t, os.Chmod(cli.ConfigPath, legacyFilePermission))

	_, err := di.ExecuteCommandWithContext(&cli.Deps, ListCommand(&cli.Deps), "-o", "json")

	require.NoError(t, err)
	require.Len(t, *cli.MockPrinter.PrintWarnStdErrCalls, 1)
	assert.False(t, cli.MockPrinter.HasNonJsonCalls, "the warning must not be written to stdout in JSON mode")
	assert.Len(t, *cli.MockPrinter.PrintJsonCalls, 1)
}

func TestContextPermissionWarningIsShownOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions are not applicable on Windows")
	}
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)
	const legacyFilePermission = 0644
	require.NoError(t, os.Chmod(cli.ConfigPath, legacyFilePermission))

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, ListCommand(&cli.Deps))
	di.ExecuteCommandWithContextUnsafe(&cli.Deps, ListCommand(&cli.Deps))

	assert.Len(t, *cli.MockPrinter.PrintWarnStdErrCalls, 1)
}

func TestContextSaveDoesNotOverwriteUnreadableConfig(t *testing.T) {
	cli, cmd := setupSaveCmd(t)
	setupConfig(t, cli)
	const corrupt = "contexts: [this is: not valid\n"
	require.NoError(t, os.WriteFile(cli.ConfigPath, []byte(corrupt), config.ConfigFilePermission))

	_, err := di.ExecuteCommandWithContext(&cli.Deps, cmd, "--name", "baz", "--url", "http://baz.com", "--api-token", "t")

	require.Error(t, err, "saving must fail instead of replacing the config and dropping all other contexts")
	b, readErr := os.ReadFile(cli.ConfigPath)
	require.NoError(t, readErr)
	assert.Equal(t, corrupt, string(b))
}

func TestContextSaveCreatesConfigWhenMissing(t *testing.T) {
	cli, cmd := setupSaveCmd(t)
	setupConfig(t, cli)
	require.NoError(t, os.Remove(cli.ConfigPath))

	_, err := di.ExecuteCommandWithContext(&cli.Deps, cmd, "--name", "baz", "--url", "http://baz.com", "--api-token", "t")

	require.NoError(t, err)
	cfg, cliErr := config.ReadConfig(cli.ConfigPath)
	require.Nil(t, cliErr)
	assert.Len(t, cfg.Contexts, 1)
}

func TestContextSaveFillsEmptyConfigFile(t *testing.T) {
	cli, cmd := setupSaveCmd(t)
	setupConfig(t, cli)
	require.NoError(t, os.WriteFile(cli.ConfigPath, nil, config.ConfigFilePermission))

	_, err := di.ExecuteCommandWithContext(&cli.Deps, cmd, "--name", "baz", "--url", "http://baz.com", "--api-token", "t")

	require.NoError(t, err)
	cfg, cliErr := config.ReadConfig(cli.ConfigPath)
	require.Nil(t, cliErr)
	assert.Len(t, cfg.Contexts, 1)
}

func TestRawWithoutJsonWarns(t *testing.T) {
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)

	_, err := di.ExecuteCommandWithContext(&cli.Deps, ShowCommand(&cli.Deps), "--raw")

	require.NoError(t, err)
	require.Len(t, *cli.MockPrinter.PrintWarnStdErrCalls, 1)
	assert.Contains(t, (*cli.MockPrinter.PrintWarnStdErrCalls)[0], "only has an effect with -o json")
}
