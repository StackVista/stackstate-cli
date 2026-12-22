package context

import (
	"encoding/base64"
	"errors"
	"os"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	stscobra "github.com/stackvista/stackstate-cli/internal/cobra"
	"github.com/stackvista/stackstate-cli/internal/common"
	"github.com/stackvista/stackstate-cli/internal/config"
	"github.com/stackvista/stackstate-cli/internal/di"
)

const (
	currentContextKey = "current-context"
	APIPathFlag       = "api-path"
)

type SaveArgs struct {
	Name             string
	URL              string
	APIToken         string
	ServiceToken     string
	APIPath          string
	CaCertPath       string
	CaCertBase64Data string
	SkipValidate     bool
	SkipSSLFlag      bool
}

func SaveCommand(cli *di.Deps) *cobra.Command {
	args := &SaveArgs{}
	cmd := &cobra.Command{
		Use:   "save",
		Short: "Save a connection context to the CLI configuration",
		Long:  `Save a connection context to the CLI configuration file. The context stores the server URL and authentication credentials. After saving, this context becomes the current active context. JSON output redacts tokens unless --raw is set.`,
		Example: `# save a context with an API token
sts context save --name production --url https://stackstate.example.com --api-token xxxx-xxxx

# save a context with a service token for CI/CD pipelines
sts context save --name ci --url https://stackstate.example.com --service-token xxxx-xxxx

# save a context with a custom CA certificate
sts context save --name production --url https://stackstate.example.com --api-token xxxx-xxxx --ca-cert /path/to/ca.crt`,
		RunE: cli.CmdRunE(RunContextSaveCommand(args)),
	}

	common.AddNameFlagVarVal(cmd, &args.Name, "default", "Name of the context")
	cmd.Flags().StringVar(&args.URL, common.URLFlag, "", common.URLFlagUse)
	cmd.Flags().StringVar(&args.APIToken, common.APITokenFlag, "", common.APITokenFlagUse)
	cmd.Flags().StringVar(&args.ServiceToken, common.ServiceTokenFlag, "", common.ServiceTokenFlagUse)
	cmd.Flags().StringVar(&args.APIPath, APIPathFlag, "/api", "Specify the path of the API end-point, e.g. the part that comes after the URL")
	cmd.Flags().BoolVar(&args.SkipValidate, "skip-validate", false, "Skip validation of the context")
	cmd.Flags().StringVar(&args.CaCertPath, common.CaCertPathFlag, "", common.CaCertPathFlagUse)
	cmd.Flags().StringVar(&args.CaCertBase64Data, common.CaCertBase64DataFlag, "", common.CaCertBase64DataFlagUse)
	cmd.Flags().BoolVar(&args.SkipSSLFlag, common.SkipSSLFlag, false, common.SkipSSLFlagUse)
	cmd.MarkFlagRequired(common.URLFlag) //nolint:errcheck
	stscobra.MarkMutexFlags(cmd, []string{common.APITokenFlag, common.ServiceTokenFlag, common.K8sSATokenFlag}, "tokens", true)
	addRawFlag(cmd)

	return cmd
}

func RunContextSaveCommand(args *SaveArgs) func(cli *di.Deps, cmd *cobra.Command) common.CLIError {
	return func(cli *di.Deps, cmd *cobra.Command) common.CLIError {
		warnRawWithoutJson(cli, cmd)

		cfg, err := config.ReadConfig(cli.ConfigPath)
		if err != nil {
			// Only start from scratch when there is no config yet; overwriting an unreadable config would drop all
			// other contexts.
			var readErr config.ReadConfError
			if !errors.As(err, &readErr) || !readErr.IsMissingConfigFile {
				return err
			}
			cfg = config.EmptyConfig()
		}

		namedCtx := &config.NamedContext{
			Name: args.Name,
			Context: &config.StsContext{
				URL:          args.URL,
				APIToken:     args.APIToken,
				ServiceToken: args.ServiceToken,
				APIPath:      args.APIPath,
				SkipSSL:      args.SkipSSLFlag,
			},
		}
		// Use private CA only if SkipSSL is not enabled
		if !args.SkipSSLFlag {
			// Providing CA certificate from file takes precedence over providing from the command line argument.
			if args.CaCertPath != "" {
				data, serr := os.ReadFile(args.CaCertPath)
				if serr != nil {
					return common.NewReadFileError(serr, args.CaCertPath)
				}
				namedCtx.Context.CaCertBase64Data = base64.StdEncoding.EncodeToString(data)
				namedCtx.Context.CaCertPath = ""
			} else if args.CaCertBase64Data != "" {
				namedCtx.Context.CaCertBase64Data = args.CaCertBase64Data
			}
		}

		if !args.SkipValidate {
			if _, err := ValidateContext(cli, cmd, namedCtx.Context); err != nil {
				return err
			}
		}

		existingCtx, err := cfg.GetContext(args.Name)
		if err != nil {
			cfg.Contexts = append(cfg.Contexts, namedCtx)
		} else {
			existingCtx.Context = namedCtx.Context
		}

		cfg.CurrentContext = args.Name

		if config.CreatesConfigAsRootForOtherUser(cli.ConfigPath) {
			log.Ctx(cmd.Context()).Info().Msg("Running as root: the new CLI configuration will be owned by root")
		}
		if err := config.WriteConfig(cli.ConfigPath, cfg); err != nil {
			return common.NewWriteFileError(err, cli.ConfigPath)
		}

		if cli.IsJson() {
			out := namedCtx.Context.Redacted()
			if isRaw(cmd) {
				out = namedCtx.Context
			}
			cli.Printer.PrintJson(map[string]interface{}{
				currentContextKey: cfg.CurrentContext,
				"context":         out,
			})
		} else {
			cli.Printer.Successf("Saved context: '%s'", args.Name)
		}

		return nil
	}
}
