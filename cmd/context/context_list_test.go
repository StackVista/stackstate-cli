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

func TestContextListJson(t *testing.T) {
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)
	cmd := ListCommand(&cli.Deps)

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "--output", "json")

	assert.Len(t, *cli.MockPrinter.PrintJsonCalls, 1)

	cfg, err := config.ReadConfig(cli.ConfigPath)
	assert.NoError(t, err)

	assert.Equal(t, cfg.RedactedContexts(), (*cli.MockPrinter.PrintJsonCalls)[0]["contexts"])
}

func TestContextListJsonDoesNotPrintTokens(t *testing.T) {
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)
	cmd := ListCommand(&cli.Deps)

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "--output", "json")

	out, err := json.Marshal((*cli.MockPrinter.PrintJsonCalls)[0])
	require.NoError(t, err)
	assert.NotContains(t, string(out), "apiToken")
	assert.NotContains(t, string(out), "svctok-xxxx")
	assert.Contains(t, string(out), `"api-token":"REDACTED"`)
	assert.Contains(t, string(out), `"service-token":"REDACTED"`)
}

func TestContextListRestrictsWorldReadableConfig(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions are not applicable on Windows")
	}
	cli := di.NewMockDeps(t)
	setupConfig(t, &cli)
	const legacyFilePermission = 0644 // mode written by CLI versions before the permission fix
	require.NoError(t, os.Chmod(cli.ConfigPath, legacyFilePermission))
	cmd := ListCommand(&cli.Deps)

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd)

	info, err := os.Stat(cli.ConfigPath)
	require.NoError(t, err)
	assert.Equal(t, config.ConfigFilePermission, info.Mode().Perm())
	require.Len(t, *cli.MockPrinter.PrintWarnStdErrCalls, 1)
	assert.Empty(t, *cli.MockPrinter.PrintWarnCalls, "warning must not go to stdout")
	assert.Contains(t, (*cli.MockPrinter.PrintWarnStdErrCalls)[0], "rotating any tokens")
}
