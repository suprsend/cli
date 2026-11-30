package profiles

import (
	"fmt"
	"sort"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
)

var listProfilesCmd = &cobra.Command{
	Use:   "list",
	Short: "List all profiles",
	Long:  "List the profiles in the config file: name, whether it is the active one, URLs, default workspace and a masked service token. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account.",
	Annotations: map[string]string{
		"skills:tip:output": "Use `-o json` for machine-readable JSON output, `-o yaml` for YAML. Default `-o pretty` outputs a human-friendly table.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := cmd.Flags().GetString("config")
		if err != nil {
			log.WithError(err).Error("Couldn't find the path")
			return clierr.Wrap(err, clierr.CodeUnknown, "")
		}
		cfg, _, err := EnsureConfig(path, false)
		if err != nil {
			log.WithError(err).Error("Failed to load config")
			return clierr.Wrap(err, clierr.CodeConfigInvalid, "")
		}

		var names []string
		for name := range cfg.Profiles {
			names = append(names, name)
		}
		sort.Strings(names)

		outputType, _ := cmd.Flags().GetString("output")
		if err := utils.ValidateOutputType(outputType, "pretty", "json", "yaml"); err != nil {
			return err
		}
		if len(names) == 0 {
			if outputType == "pretty" {
				fmt.Println("No profiles found. Run `suprsend profile add` to add one.")
			} else {
				utils.OutputData([]ProfileListItem{}, outputType)
			}
			return nil
		}
		hasBaseUrl := false
		hasMgmntUrl := false
		hasServiceToken := false

		for _, name := range names {
			profile := cfg.Profiles[name]
			if profile.BaseUrl.Value != "" {
				hasBaseUrl = true
			}
			if profile.MgmntUrl.Value != "" {
				hasMgmntUrl = true
			}
			if profile.ServiceToken.Value != "" {
				hasServiceToken = true
			}
		}

		for _, name := range names {
			profile := cfg.Profiles[name]
			profile.ServiceToken.Value = MaskServiceToken(profile.ServiceToken.Value)
			cfg.Profiles[name] = profile
		}

		if hasBaseUrl || hasMgmntUrl || hasServiceToken {
			var profileData []ProfileListItem

			for _, name := range names {
				profile := cfg.Profiles[name]
				isActive := "no"
				if name == cfg.ActiveProfile {
					isActive = "yes"
				}

				profileData = append(profileData, ProfileListItem{
					Name:         name,
					Active:       isActive,
					BaseUrl:      profile.BaseUrl.Value,
					MgmntUrl:     profile.MgmntUrl.Value,
					Workspace:    profile.Workspace.Value,
					ServiceToken: profile.ServiceToken.Value,
				})
			}

			utils.OutputData(profileData, outputType)
		} else {
			var profileData []SimpleProfileListItem

			for _, name := range names {
				isActive := "no"
				if name == cfg.ActiveProfile {
					isActive = "yes"
				}

				profileData = append(profileData, SimpleProfileListItem{
					Name:   name,
					Active: isActive,
				})
			}

			utils.OutputData(profileData, outputType)
		}
		return nil
	},
}

func init() {
	listProfilesCmd.Flags().StringP("output", "o", "pretty", "Output format: pretty, json, or yaml")
	ProfileCmd.AddCommand(listProfilesCmd)
}
