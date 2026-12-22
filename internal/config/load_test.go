package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// CI jobs and containers often create or mount an empty config file and pass the connection details via the
// environment (or flags); that must keep working.
func TestLoadCurrentContextWithEmptyConfigFileUsesEnvironment(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, nil, ConfigFilePermission))
	t.Setenv("STS_CLI_URL", "https://example.com")
	t.Setenv("STS_CLI_API_TOKEN", "env-token")

	ctx, err := LoadCurrentContext(context.Background(), &cobra.Command{}, viper.New(), file)

	require.Nil(t, err)
	assert.Equal(t, "https://example.com", ctx.URL)
	assert.Equal(t, "env-token", ctx.APIToken)
}

func TestLoadCurrentContextWithEmptyConfigFileAndNoDetailsFailsValidation(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, nil, ConfigFilePermission))
	for _, env := range []string{"STS_CLI_URL", "STS_CLI_API_TOKEN", "STS_CLI_SERVICE_TOKEN", "STS_CLI_K8S_SA_TOKEN", "STS_CLI_CONTEXT"} {
		t.Setenv(env, "")
	}

	_, err := LoadCurrentContext(context.Background(), &cobra.Command{}, viper.New(), file)

	require.NotNil(t, err)
	assert.Contains(t, err.Error(), "holds no configuration")
}
