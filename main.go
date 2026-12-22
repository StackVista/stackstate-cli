package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/stackvista/stackstate-cli/cmd"
	stscobra "github.com/stackvista/stackstate-cli/internal/cobra"
	"github.com/stackvista/stackstate-cli/internal/common"
	"github.com/stackvista/stackstate-cli/internal/di"
	"github.com/stackvista/stackstate-cli/internal/editor"

	"github.com/stackvista/stackstate-cli/internal/printer"
	"github.com/stackvista/stackstate-cli/internal/redact"
	"github.com/stackvista/stackstate-cli/pkg/pflags"
	"github.com/stackvista/stackstate-cli/pkg/term"
	"github.com/stackvista/stackstate-cli/static_info"
)

const MinSTSVersion = "5.0.0"

func main() {
	ctx := log.Logger.WithContext(context.Background())
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cli := &di.Deps{
		Version:   static_info.Version,
		Commit:    static_info.Commit,
		BuildDate: static_info.BuildDate,
		Editor:    editor.NewEditor(),
		Clock:     pflags.NewFixedTimeClock(),
	}

	cmd := cmd.STSCommand(cli)

	os.Exit(execute(ctx, cli, cmd))
}

func execute(ctx context.Context, cli *di.Deps, sts *cobra.Command) common.ExitCode {
	common.AddPersistentFlags(sts)
	stscobra.AddRequiredFlagsToUseString(sts)
	setUsageTemplates(sts)
	setMinSupportedSTSVersion(sts, MinSTSVersion)
	throwErrorOnUnknownSubCommand(sts, cli)
	sts.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return common.NewCLIArgParseError(err)
	})

	if cli.Printer == nil {
		cli.Printer = printer.NewPrinter()
	}

	zerolog.SetGlobalLevel(zerolog.Disabled)
	sts.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		return PreRunCommand(cli, cmd)
	}

	// shush, cobra... we take care of this ourselves
	sts.SilenceErrors = true
	sts.SilenceUsage = true

	if cmd, err := sts.ExecuteContextC(ctx); err != nil {
		var showUsage bool
		var exitCode int
		switch v := err.(type) {
		case common.CLIError:
			exitCode = v.ExitCode()
			showUsage = v.ShowUsage()
		default:
			showUsage = true
		}
		if exitCode == common.OkExitCode {
			exitCode = common.CommandFailedRequirementExitCode
		}

		if cli.IsJson() {
			cli.Printer.PrintErrJson(err)
		} else {
			cli.Printer.PrintErr(err)
			if showUsage {
				cli.Printer.PrintLn(strings.TrimRight(cmd.UsageString(), "\n"))
			}
		}
		return exitCode
	} else {
		return common.OkExitCode
	}
}

func PreRunCommand(cli *di.Deps, cmd *cobra.Command) error {
	if err := stscobra.ValidateMutexFlags(cmd); err != nil {
		return common.NewCLIArgParseError(err)
	}

	configPath, err := cmd.Flags().GetString(common.ConfigFlag)
	if err != nil {
		return err
	}
	cli.ConfigPath = configPath

	noColorFlag, _ := cmd.Flags().GetBool(common.NoColorFlag)
	if noColorFlag || !term.SupportsColor() {
		cli.NoColor = true
	}

	output, err := pflags.GetEnum(cmd.Flags(), common.OutputFlag)
	if err != nil {
		return err
	}

	cli.Output = common.ToOutput(output)
	if cli.Output == common.JSONOutput {
		cli.NoColor = true
	}

	verbosity, _ := cmd.Flags().GetCount(common.VerboseFlag)
	cli.IsVerBose = verbosity > 0
	switch verbosity {
	case 0:
		// Nothing to do
	case 1:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case 2: //nolint:mnd
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	}

	log.Info().
		Strs("args", redactTokenArgs(os.Args)).
		Str("os", runtime.GOOS).
		Str("version", cli.Version).
		Str("commit", cli.Commit).
		Str("date", cli.BuildDate).
		Msg("starting CLI")

	cli.Printer.SetUseColor(!cli.NoColor)

	return nil
}

// secretFlags hold a secret as their whole value: tokens and the license key (`sts license update --key`).
var secretFlags = map[string]struct{}{
	"--" + common.APITokenFlag:     {},
	"--" + common.ServiceTokenFlag: {},
	"--" + common.K8sSATokenFlag:   {},
	"--key":                        {},
}

// parameterFlags hold "name=value" pairs, e.g. `sts stackpack install -p api_key=...`; only sensitive values are masked.
var parameterFlags = map[string]struct{}{"-p": {}, "--parameter": {}}

const parameterShorthand = "p"

// redactTokenArgs masks secrets passed on the command line, so they do not end up in the log.
func redactTokenArgs(args []string) []string {
	redacted := make([]string, len(args))
	for i, arg := range args {
		// Mask credentials in URLs (user:password@), e.g. in --url.
		if name, value, ok := strings.Cut(arg, "="); ok && strings.HasPrefix(name, "-") {
			redacted[i] = name + "=" + redact.URL(value)
		} else {
			redacted[i] = redact.URL(arg)
		}
	}
	for i := 0; i < len(redacted); i++ {
		arg := redacted[i]
		if prefix, value, ok := parameterShorthandValue(arg); ok {
			if value != "" {
				redacted[i] = prefix + redactParameters(value)
			} else if i+1 < len(redacted) {
				redacted[i+1] = redactParameters(redacted[i+1])
				i++
			}
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if _, ok := secretFlags[name]; ok {
			if hasValue {
				redacted[i] = name + "=" + redact.Value
			} else if i+1 < len(redacted) {
				redacted[i+1] = redact.Value
				i++
			}
			continue
		}
		if _, ok := parameterFlags[name]; ok {
			if hasValue {
				redacted[i] = name + "=" + redactParameters(value)
			} else if i+1 < len(redacted) {
				redacted[i+1] = redactParameters(redacted[i+1])
				i++
			}
		}
	}
	return redacted
}

// parameterShorthandValue recognises -p in a shorthand cluster such as "-p", "-vp", "-pname=x", "-vp=name=x".
// Only the verbose count flag (-v) is expected before it in a cluster. It returns the part of the argument before
// the value and the value itself, which is empty when the value is the next argument.
func parameterShorthandValue(arg string) (prefix string, value string, ok bool) {
	if !strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "--") {
		return "", "", false
	}
	cluster := arg[1:]
	rest := strings.TrimLeft(cluster, "v")
	if !strings.HasPrefix(rest, parameterShorthand) {
		return "", "", false
	}
	value = rest[len(parameterShorthand):]
	prefix = arg[:len(arg)-len(value)]
	if strings.HasPrefix(value, "=") {
		prefix += "="
		value = value[1:]
	}
	return prefix, value, true
}

// redactParameters masks the values of sensitive pairs in "a=1,b=2". The value is parsed as CSV, like pflag does
// for string-to-string flags, so quoted values containing commas are masked completely.
func redactParameters(pairs string) string {
	fields, err := csv.NewReader(strings.NewReader(pairs)).Read()
	if err != nil {
		// pflag rejects the value as well; mask it completely, as it cannot be split safely.
		return redact.Value
	}
	for i, pair := range fields {
		name, _, hasValue := strings.Cut(pair, "=")
		if hasValue && redact.IsSensitiveRequestName(name) {
			fields[i] = name + "=" + redact.Value
		}
	}
	return strings.Join(fields, ",")
}

// For commands that have sub-commands we can show a simpler usage template.
func setUsageTemplates(sts *cobra.Command) {
	cobraCommand := cobra.Command{}
	fullTemplate := "{{if .Version}}Minimum supported SUSE Observability version: {{.Version}}\n\n{{end}}" + cobraCommand.UsageTemplate()
	subCommandTemplate := `Usage:{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasAvailableSubCommands}}

Available Commands:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`
	versionTemplate := "minimum supported SUSE Observability version: {{.Version}}"
	sts.SetVersionTemplate(versionTemplate)

	stscobra.ForAllCmd(sts, func(c *cobra.Command) {
		c.SetUsageTemplate(fullTemplate)
	})
	sts.SetUsageTemplate(subCommandTemplate)

	for _, c := range sts.Commands() {
		if c.HasSubCommands() {
			c.SetUsageTemplate(subCommandTemplate)

			// We need to set verb command to the full template,
			// because otherwise they will inherit the simple template from their noun command parent.
			for _, verbCommands := range c.Commands() {
				verbCommands.SetUsageTemplate(fullTemplate)
			}
		}
	}
}

// Sets the minimum supported StackState version (unless specified
func setMinSupportedSTSVersion(sts *cobra.Command, version string) {
	stscobra.ForAllCmd(sts, func(c *cobra.Command) {
		if c.Version == "" {
			c.Version = version
		}
	})
}

// By default Cobra does not provide an error when a wrong sub-command is entered.
// We got some customer feedback that this was missing.
func throwErrorOnUnknownSubCommand(sts *cobra.Command, cli *di.Deps) {
	for _, c := range sts.Commands() {
		if c.HasSubCommands() {
			c.RunE = func(cmd *cobra.Command, args []string) error {
				if len(args) == 0 {
					// this behaves just like the root. Not calling a noun command with a verb sub-command
					// simply prints the full usage string prefixed with the long description
					cli.Printer.PrintLn(cmd.Long + "\n\n" + strings.TrimRight(cmd.UsageString(), "\n"))
					return nil
				}
				for _, sub := range cmd.Commands() {
					if args[0] == sub.Name() {
						return nil
					}
				}
				return common.NewCLIArgParseError(fmt.Errorf("unknown sub-command \"%s\" for \"%s\"", args[0], cmd.Name()))
			}
		}
	}
}
