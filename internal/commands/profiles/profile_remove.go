package profiles

import (
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/config"
)

var removeName string

var profileRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a profile",
	Long:  "Remove a profile from the config file. Removing the active profile leaves no active profile, unless one is named `default` (which then becomes active): run `suprsend profile use <name>` afterwards. A name that does not exist is not an error. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if removeName == "" {
			removeName = promptForProfileName()
			if removeName == "" {
				return clierr.New("required flag missing (--name), cannot prompt in non-interactive mode", clierr.CodeInvalidUsage)
			}
		}

		path, err := cmd.Flags().GetString("config")
		if err != nil {
			log.WithError(err).Error("Couldn't find the path")
			return clierr.Wrap(err, clierr.CodeUnknown, "")
		}

		cfg, path, err := EnsureConfig(path, false)
		if err != nil {
			log.WithError(err).Error("Failed to load config")
			return clierr.Wrap(err, clierr.CodeConfigInvalid, "")
		}

		if _, exists := cfg.Profiles[removeName]; !exists {
			say(cmd, "Profile %q does not exist; nothing removed. Run `suprsend profile list` to see the profiles.", removeName)
			return nil
		}

		delete(cfg.Profiles, removeName)
		note := ""
		if cfg.ActiveProfile == removeName {
			if _, hasDefault := cfg.Profiles["default"]; hasDefault {
				cfg.ActiveProfile = "default"
				note = " It was the active profile; \"default\" is active now."
			} else {
				cfg.ActiveProfile = ""
				note = " It was the active profile, so no profile is active now: run `suprsend profile use <name>`."
			}
		}

		if err := config.SaveProfileConfig(cfg, path); err != nil {
			log.WithError(err).Error("Failed to save")
			return clierr.Wrap(err, clierr.CodeConfigInvalid, "")
		}
		say(cmd, "Profile %q removed.%s", removeName, note)
		return nil
	},
}

func init() {
	profileRemoveCmd.Flags().StringVar(&removeName, "name", "", "Name of the profile to remove")
	ProfileCmd.AddCommand(profileRemoveCmd)
}
