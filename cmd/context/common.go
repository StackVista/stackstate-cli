package context

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackvista/stackstate-cli/generated/stackstate_api"
	"github.com/stackvista/stackstate-cli/internal/client"
	"github.com/stackvista/stackstate-cli/internal/common"
	"github.com/stackvista/stackstate-cli/internal/config"
	"github.com/stackvista/stackstate-cli/internal/di"
	"github.com/stackvista/stackstate-cli/internal/printer"
	"github.com/stackvista/stackstate-cli/internal/redact"
)

const (
	RawFlag    = "raw"
	RawFlagUse = "Include tokens in the JSON output instead of redacting them, so the output contains secrets (only with -o json)"
)

func addRawFlag(cmd *cobra.Command) {
	cmd.Flags().Bool(RawFlag, false, RawFlagUse)
}

func isRaw(cmd *cobra.Command) bool {
	raw, _ := cmd.Flags().GetBool(RawFlag)
	return raw
}

// warnRawWithoutJson tells the user that --raw has no effect, as text output never includes tokens.
func warnRawWithoutJson(cli *di.Deps, cmd *cobra.Command) {
	if isRaw(cmd) && !cli.IsJson() {
		cli.Printer.PrintWarnStdErr("--raw only has an effect with -o json")
	}
}

func PrintConnectionSuccess(pr printer.Printer, apiUrl string, serverInfo *stackstate_api.ServerInfo) {
	if serverInfo.PlatformVersion != nil {
		pr.Success(
			fmt.Sprintf("Connection verified to %s (Platform version: %s)",
				apiUrl,
				*serverInfo.PlatformVersion,
			),
		)
	} else {
		// Fallback to serverInfo.Version if platformVersion is not present (an updated client could interact with a server not supporting PlatformVersion yet).
		pr.Success(
			fmt.Sprintf("Connection verified to %s (SUSE Observability version: %s)",
				apiUrl,
				client.VersionToString(serverInfo.Version),
			),
		)
	}
}

func ValidateContext(cli *di.Deps, cmd *cobra.Command, cfg *config.StsContext) (*stackstate_api.ServerInfo, common.CLIError) {
	if cli.Client == nil {
		err := cli.LoadClient(cmd, cfg)
		if err != nil {
			return nil, err
		}
	}

	_, serverInfo, err := cli.Client.Connect()
	if err != nil {
		return nil, err
	}

	if !cli.IsJson() {
		PrintConnectionSuccess(cli.Printer, redact.URL(cfg.URL), serverInfo)
	}

	return serverInfo, nil
}
