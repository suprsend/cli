package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
)

type EnvVar struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Source      string `json:"source"`
	Description string `json:"description"`
}

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Show the environment variables the CLI reads and the settings in use",
	Long: `Print the environment variables suprsend reads and what each one does. For the
service token, URLs, profile, colour and proxy rows, "value" is the setting in
use and "source" says where it came from (env, flag, profile, active_profile, default),
so a value can be shown although the variable itself is not set. The token is
redacted. For the workspace a command will use, run "suprsend whoami".`,
	Example: `  suprsend env`,
	RunE: func(cmd *cobra.Command, args []string) error {
		outputType, _ := cmd.Flags().GetString("output")
		if err := utils.ValidateOutputType(outputType, "pretty", "json", "yaml"); err != nil {
			return err
		}
		utils.OutputData(buildEnvRows(), outputType)
		return nil
	},
}

func buildEnvRows() []EnvVar {
	cfg := config.Cfg
	return []EnvVar{
		{
			Name:        "SUPRSEND_SERVICE_TOKEN",
			Value:       serviceTokenDisplay(cfg.ServiceToken),
			Source:      string(cfg.ServiceToken.Source),
			Description: "Service token for authentication",
		},
		{
			Name:        "SUPRSEND_BASE_URL",
			Value:       cfg.BaseUrl.Value,
			Source:      string(cfg.BaseUrl.Source),
			Description: "Base API URL for BYOC/self-hosted instances",
		},
		{
			Name:        "SUPRSEND_MGMNT_URL",
			Value:       cfg.MgmntUrl.Value,
			Source:      string(cfg.MgmntUrl.Source),
			Description: "Management API URL for BYOC/self-hosted instances",
		},
		{
			Name:        "SUPRSEND_PROFILE",
			Value:       orUnset(cfg.Profile.Value),
			Source:      string(cfg.Profile.Source),
			Description: "Profile to use from the config file (overridden by --profile)",
		},
		{
			Name:        "SUPRSEND_WORKSPACE",
			Value:       orUnset(os.Getenv("SUPRSEND_WORKSPACE")),
			Source:      envSource("SUPRSEND_WORKSPACE"),
			Description: "Workspace for commands run without -w (run `suprsend whoami` for the workspace in use)",
		},
		{
			Name:        "SUPRSEND_REQUIRE_WORKSPACE",
			Value:       fmt.Sprintf("%v", config.RequireWorkspace()),
			Source:      string(config.ConfigSourceEnv),
			Description: "When true, a write with no workspace set fails instead of falling back to staging",
		},
		{
			Name:        "DEBUG",
			Value:       fmt.Sprintf("%v", cfg.Debug.Value),
			Source:      string(config.ConfigSourceEnv),
			Description: "When true, log at debug level, also when stderr is piped",
		},
		{
			Name:        "NO_COLOR",
			Value:       fmt.Sprintf("%v", cfg.NoColorOutput.Value),
			Source:      string(cfg.NoColorOutput.Source),
			Description: "Disable color output when set to any non-empty value",
		},
		{
			Name:        "HTTP_PROXY",
			Value:       proxyDisplay(cfg.ProxyURL),
			Source:      string(cfg.ProxyURL.Source),
			Description: "HTTP proxy URL for outbound requests",
		},
	}
}

func serviceTokenDisplay(tok config.ConfigString) string {
	if tok.Value == "" {
		return "(unset)"
	}
	return fmt.Sprintf("<redacted, %d chars>", len(tok.Value))
}

// envSource is "env" when the variable is set, else empty.
func envSource(name string) string {
	if os.Getenv(name) == "" {
		return ""
	}
	return string(config.ConfigSourceEnv)
}

func orUnset(v string) string {
	if v == "" {
		return "(unset)"
	}
	return v
}

func proxyDisplay(proxy config.ConfigString) string {
	if proxy.Value == "" {
		return "(unset)"
	}
	return proxy.Value
}

func init() {
	rootCmd.AddCommand(envCmd)
	envCmd.Flags().StringP("output", "o", "pretty", "Output format: pretty, json, or yaml")
}
