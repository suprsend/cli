/*
Copyright © 2025 SuprSend
*/
package commands

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/fatih/color"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/commands/category"
	"github.com/suprsend/cli/internal/commands/event"
	"github.com/suprsend/cli/internal/commands/profiles"
	"github.com/suprsend/cli/internal/commands/schema"
	"github.com/suprsend/cli/internal/commands/template"
	"github.com/suprsend/cli/internal/commands/translation"
	workflow "github.com/suprsend/cli/internal/commands/workflow"
	"github.com/suprsend/cli/internal/commands/workspace"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
	"go.szostok.io/version"
	"go.szostok.io/version/extension"
)

// rootCmd represents the base command when called without any subcommands.
//
// SilenceUsage suppresses cobra's "Usage: ..." dump when a subcommand's RunE
// returns an error. That dump is useful for argument-shape errors but pure
// noise on API / file / validation failures, which is what most of our
// errors are. cobra inherits this to every subcommand (see command.go:
// `if !cmd.SilenceUsage && !c.SilenceUsage` — root suppression wins).
var rootCmd = &cobra.Command{
	Use:          "suprsend",
	Short:        "CLI to interact with SuprSend, a Notification Infrastructure",
	SilenceUsage: true,
	Long: heredoc.Doc(`SuprSend is a robust notification infrastructure that helps you deploy multi-channel product notifications effortlessly and take care of user experience.

	This CLI lets you interact with your SuprSend workspace and do actions like fetching/modifying template, workflows etc.`),
}

// earlyConfig captures state detected before cobra has parsed flags. Threaded
// from Execute to WriteError so early errors render in the right format.
type earlyConfig struct {
	OutputType string
}

// Execute runs the root command and handles structured error output.
func Execute() error {
	// Run early setup so flag-parse errors (unknown flags) also get proper
	// silencing and log formatting — PersistentPreRunE won't fire in that case.
	early := earlySetup()
	warnSingleDashLongFlags(os.Args[1:])
	err := rootCmd.Execute()
	if err != nil {
		if isCobraUsageError(err) {
			err = clierr.Wrap(err, clierr.CodeInvalidUsage, "")
		}
		err = explainNotFound(err)
		err = explainAuth(err)
		utils.WriteError(err, early.OutputType)
	}
	return err
}

// explainNotFound turns a bare "not found" from the API into "unknown
// workspace" when the workspace itself is what doesn't exist, which the API
// reports the same way as a missing template or workflow.
func explainNotFound(err error) error {
	var ce *clierr.CLIError
	if !errors.As(err, &ce) || ce.Code != clierr.CodeAPINotFound || config.Cfg.Workspace.Value == "" {
		return err
	}
	if wsErr := utils.CheckWorkspace(config.Cfg.Workspace.Value); wsErr != nil {
		return wsErr
	}
	return err
}

// explainAuth adds the host and where it and the token came from to an
// invalid-token error: a token only works on the host it was issued for, so
// a valid token sent to the wrong host reads as "invalid service token".
func explainAuth(err error) error {
	var ce *clierr.CLIError
	if !errors.As(err, &ce) || ce.Code != clierr.CodeAuthInvalidToken || config.Cfg.MgmntUrl.Value == "" {
		return err
	}
	cfg := config.Cfg
	ce.Message = strings.TrimRight(ce.Message, ".") + fmt.Sprintf(" (host %s from %s, token from %s", hostname(cfg.MgmntUrl.Value), cfg.MgmntUrl.Source, cfg.ServiceToken.Source)
	if cfg.Profile.Value != "" {
		ce.Message += fmt.Sprintf(", profile %q", cfg.Profile.Value)
	}
	ce.Message += ")"
	ce.Hint = "a token works only on the host it was issued for: check the host (the profile's mgmnt_url, or SUPRSEND_MGMNT_URL) as well as the token; `suprsend whoami` shows both"
	return err
}

// writeVerbs are the subcommand names that change a workspace. Before they
// run, the workspace is checked to exist, and a warning is logged when it
// came from the built-in default rather than -w, SUPRSEND_WORKSPACE or the
// profile.
var writeVerbs = map[string]bool{"push": true, "commit": true, "enable": true, "disable": true, "trigger": true}

// resolveWorkspace applies ResolveWorkspace to commands with a --workspace
// flag and writes the result back to the flag, so every command reads the
// resolved value with cmd.Flags().GetString("workspace").
func resolveWorkspace(cmd *cobra.Command) error {
	f := cmd.Flags().Lookup("workspace")
	if f == nil {
		return nil
	}
	ws, err := config.Cfg.ResolveWorkspace(f.Value.String(), f.Changed)
	if err != nil {
		return err
	}
	if err := f.Value.Set(ws.Value); err != nil {
		return clierr.Wrap(err, clierr.CodeInvalidUsage, "")
	}
	if !writeVerbs[cmd.Name()] {
		return nil
	}
	if ws.Source == config.ConfigSourceDefault {
		if config.RequireWorkspace() {
			return clierr.New("no workspace given, and SUPRSEND_REQUIRE_WORKSPACE is set", clierr.CodeInvalidUsage).
				WithHint("pass -w, set SUPRSEND_WORKSPACE, or set workspace in the profile")
		}
		log.Warnf("no workspace given; using the default workspace %q (pass -w, set SUPRSEND_WORKSPACE, or set workspace in the profile)", ws.Value)
	}
	// A dry run of commit, enable or disable calls nothing. A dry run of
	// push reads the workspace to compare with, so it is checked too.
	if dryRun, _ := cmd.Flags().GetBool("dry-run"); dryRun && cmd.Name() != "push" {
		return nil
	}
	return utils.CheckWorkspace(ws.Value)
}

func isProfileCmd(cmd *cobra.Command) bool {
	return cmd.Name() == "profile" || (cmd.Parent() != nil && cmd.Parent().Name() == "profile")
}

func isCobraUsageError(err error) bool {
	var notExist *pflag.NotExistError
	var valueRequired *pflag.ValueRequiredError
	var invalidValue *pflag.InvalidValueError
	var invalidSyntax *pflag.InvalidSyntaxError
	return errors.As(err, &notExist) ||
		errors.As(err, &valueRequired) ||
		errors.As(err, &invalidValue) ||
		errors.As(err, &invalidSyntax) ||
		strings.Contains(err.Error(), "unknown command")
}

// warnSingleDashLongFlags scans raw args for tokens like `-slug` where the
// suffix matches a registered long-flag name. In pflag, a single dash starts a
// chain of *short* flags, so `-slug` parses as `-s lug` (or four bool shorts),
// silently corrupting whatever `-s` is bound to. The classic case: `-s` is the
// shorthand for `--service-token`, so `-slug foo` quietly overrides the token
// with "lug" and the API returns 401 "invalid service token". We warn before
// cobra parses so the user sees the hint even when parsing itself succeeds.
func warnSingleDashLongFlags(args []string) {
	longFlags := map[string]struct{}{}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		c.LocalFlags().VisitAll(func(f *pflag.Flag) { longFlags[f.Name] = struct{}{} })
		c.PersistentFlags().VisitAll(func(f *pflag.Flag) { longFlags[f.Name] = struct{}{} })
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(rootCmd)

	for _, arg := range args {
		if len(arg) < 3 || !strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "--") {
			continue
		}
		name := strings.TrimPrefix(arg, "-")
		if eq := strings.Index(name, "="); eq != -1 {
			name = name[:eq]
		}
		if _, ok := longFlags[name]; ok {
			fmt.Fprintf(os.Stderr,
				"warning: %q looks like a typo for \"--%s\" — a single dash starts short flags, long flags need two dashes\n",
				arg, name)
		}
	}
}

// earlySetup scans raw os.Args to apply critical initialization before Cobra
// parses flags. This ensures correct behavior even when flag parsing fails.
// Returns the detected state so the caller can thread it into error rendering,
// since Cfg is not populated until Resolve runs.
func earlySetup() earlyConfig {
	var ec earlyConfig
	args := os.Args[1:]
	for i, arg := range args {
		switch {
		case arg == "--output=json" || arg == "-o=json":
			ec.OutputType = "json"
		case (arg == "--output" || arg == "-o") && i+1 < len(args) && args[i+1] == "json":
			ec.OutputType = "json"
		}
	}
	// Execute prints errors itself (with hints, or as JSON), so cobra mustn't.
	rootCmd.SilenceErrors = true
	if config.ShouldJSONErrors(ec.OutputType) {
		rootCmd.SilenceUsage = true
	}
	return ec
}

func init() {
	var flags config.FlagValues

	rootCmd.PersistentFlags().StringVar(&flags.CfgFile, "config", "", "config file (default: $HOME/.suprsend.yaml)")
	rootCmd.PersistentFlags().StringVarP(&flags.OutputType, "output", "o", "pretty", "Output format: pretty, json, or yaml")
	rootCmd.PersistentFlags().StringVarP(&flags.Verbosity, "verbosity", "v", "info", "Log level (debug, info, warn, error, fatal, panic). When stderr is not a terminal or with -o json, log lines are dropped unless this flag is passed")
	rootCmd.PersistentFlags().StringVarP(&flags.ServiceToken, "service-token", "s", "", "Service token (default: $SUPRSEND_SERVICE_TOKEN, else the profile's)")
	rootCmd.PersistentFlags().StringVar(&flags.Profile, "profile", "", config.ProfileFlagHelp)
	rootCmd.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "Disable color output (default: $NO_COLOR)")
	rootCmd.PersistentFlags().BoolVarP(&flags.Quiet, "quiet", "q", false, "Suppress info and warning output (results and errors are still shown)")

	// Register the 'version' command with the upgrade notice enabled.
	versionCmd := extension.NewVersionCobraCmd(
		extension.WithUpgradeNotice("suprsend", "cli"),
	)
	// The library builds the example from os.Args[0], which is a temp build
	// path under `go run` (as used by gendocs/genskills) and an absolute path
	// for installed binaries. Use the command name so help output and the
	// generated docs/skills are stable.
	versionCmd.Example = `  suprsend version
  suprsend version -o json
  suprsend version -o yaml
  suprsend version -o short`
	rootCmd.AddCommand(versionCmd)
	rootCmd.Version = version.Get().Version
	rootCmd.SetVersionTemplate("suprsend version {{.Version}}\n")
	rootCmd.DisableAutoGenTag = true

	rootCmd.AddCommand(profiles.ProfileCmd)
	rootCmd.AddCommand(workflow.WorkflowCmd)
	rootCmd.AddCommand(category.CategoryCmd)
	rootCmd.AddCommand(event.EventCmd)
	rootCmd.AddCommand(translation.TranslationCmd)
	rootCmd.AddCommand(schema.SchemaCmd)
	rootCmd.AddCommand(template.TemplateCmd)
	rootCmd.AddCommand(workspace.WorkspaceCmd)

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		switch flags.OutputType {
		case "pretty", "json", "yaml":
		default:
			return clierr.New(
				fmt.Sprintf("invalid output format %q: must be pretty, json, or yaml", flags.OutputType),
				clierr.CodeInvalidUsage,
			)
		}

		flags.VerbositySet = cmd.Flags().Changed("verbosity")
		resolveErr := config.Cfg.Resolve(flags)

		if err := config.SetUpLogs(); err != nil {
			return err
		}

		if config.Cfg.NoColorOutput.Value {
			color.NoColor = true
		}

		if resolveErr != nil {
			// env runs without a token so users can verify setup, but other Resolve failures leave Cfg half-populated and would render a misleading table.
			var ce *clierr.CLIError
			if (cmd.Name() == "env" || cmd.Name() == "whoami") && errors.As(resolveErr, &ce) && ce.Code == clierr.CodeAuthMissingToken {
				return nil
			}
			if cmd.Name() == "gendocs" || cmd.Name() == "genskills" {
				return nil
			}
			if cmd.Name() == "version" || cmd.Name() == "help" {
				return nil
			}
			if cmd.Name() == "completion" || (cmd.Parent() != nil && cmd.Parent().Name() == "completion") {
				return nil
			}
			if isProfileCmd(cmd) {
				return nil
			}

			return resolveErr
		}

		utils.InitSDKWithUrls(
			config.Cfg.ServiceToken.String(),
			config.Cfg.BaseUrl.String(),
			config.Cfg.MgmntUrl.String(),
			config.Cfg.Debug.Value,
		)

		// profile add/modify's --workspace is the default to store in the
		// profile, not a workspace to act on: resolving it would fill it in
		// from the active profile and reject "" (which removes it).
		if isProfileCmd(cmd) {
			return nil
		}
		return resolveWorkspace(cmd)
	}
}
