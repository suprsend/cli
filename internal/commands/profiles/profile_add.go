package profiles

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
)

var (
	addName         string
	addBaseUrl      string
	addMgmntUrl     string
	addServiceToken string
	addWorkspace    string
)

var profilesAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a profile (service token, API URLs, default workspace)",
	Long:  "Add a profile (service token, API URLs and an optional default workspace) to the config file. With --name and --service-token it runs without prompts, and replaces a profile of the same name. Only the first profile added becomes the active one: for a later one run `suprsend profile use <name>` or pass --profile. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account.",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, _ := cmd.Flags().GetString("config")

		cfg, path, err := EnsureConfig(path, addName != "" && addServiceToken != "")
		if err != nil {
			return clierr.Wrap(err, clierr.CodeConfigInvalid, "")
		}
		if addWorkspace, err = normalizeProfileWorkspace(addWorkspace); err != nil {
			return err
		}

		if addName != "" && addServiceToken != "" {
			// Scripted path: no prompts. Validate URLs if provided, fall
			// back to public defaults if not.
			if addBaseUrl != "" {
				normalized, err := validateAndNormalizeUrl(addBaseUrl)
				if err != nil {
					return clierr.Wrap(err, clierr.CodeInvalidUsage, "invalid --base-url")
				}
				addBaseUrl = normalized
			} else {
				addBaseUrl = config.DefaultBaseUrl
			}
			if addMgmntUrl != "" {
				normalized, err := validateAndNormalizeUrl(addMgmntUrl)
				if err != nil {
					return clierr.Wrap(err, clierr.CodeInvalidUsage, "invalid --mgmnt-url")
				}
				addMgmntUrl = normalized
			} else {
				addMgmntUrl = config.DefaultMgmntUrl
			}

			_, replaced := cfg.Profiles[addName]
			cfg.Profiles[addName] = config.Profile{
				BaseUrl:      config.ConfigString{Value: addBaseUrl},
				MgmntUrl:     config.ConfigString{Value: addMgmntUrl},
				ServiceToken: config.ConfigString{Value: addServiceToken},
				Workspace:    config.ConfigString{Value: addWorkspace},
			}
			// The first profile becomes the active one, as in the prompted flow.
			if cfg.ActiveProfile == "" {
				cfg.ActiveProfile = addName
			}

			err := config.SaveProfileConfig(cfg, path)
			if err != nil {
				log.WithError(err).Error("Failed to save config")
				return clierr.Wrap(err, clierr.CodeConfigInvalid, "")
			}

			action := "added"
			if replaced {
				action = "replaced (a profile with this name already existed)"
			}
			if cfg.ActiveProfile == addName {
				say(cmd, "Profile %q %s; it is the active profile.", addName, action)
			} else {
				say(cmd, "Profile %q %s; the active profile is still %q (run `suprsend profile use %s` to switch, or pass --profile %s).", addName, action, cfg.ActiveProfile, addName, addName)
			}
		} else {
			if !utils.IsInputInteractive() {
				return clierr.New("required flags missing (--name, --service-token), cannot prompt in non-interactive mode", clierr.CodeInvalidUsage)
			}
			return runAddInteractive(cmd, cfg, path)
		}
		return nil
	},
}

func init() {
	profilesAddCmd.Flags().StringVar(&addName, "name", "", "Name of the profile (required)")
	profilesAddCmd.Flags().StringVar(&addBaseUrl, "base-url", "", "Base URL (default: "+config.DefaultBaseUrl+")")
	profilesAddCmd.Flags().StringVar(&addMgmntUrl, "mgmnt-url", "", "Management URL (default: "+config.DefaultMgmntUrl+")")
	profilesAddCmd.Flags().StringVar(&addServiceToken, "service-token", "", "Service token (required)")
	profilesAddCmd.Flags().StringVar(&addWorkspace, "workspace", "", "Default workspace for commands run with this profile (used when -w and SUPRSEND_WORKSPACE are not set)")
	ProfileCmd.AddCommand(profilesAddCmd)
}

func runAddInteractive(cmd *cobra.Command, cfg *config.ProfileConfig, path string) error {
	var questions []question

	if addName == "" {
		questions = append(questions, question{
			Text: "Name: ",
			Handler: func(s string) error {
				s = cleanInput(s)
				if s == "" {
					return fmt.Errorf("profile name cannot be empty")
				}
				if _, exists := cfg.Profiles[s]; exists {
					return fmt.Errorf("profile '%s' already exists", s)
				}
				addName = s
				return nil
			},
		})
	}

	if addServiceToken == "" {
		questions = append(questions, question{
			Text: "Service Token: ",
			Handler: func(s string) error {
				s = cleanInput(s)
				if s == "" {
					return fmt.Errorf("service token cannot be empty")
				}
				addServiceToken = s
				return nil
			},
		})
	}

	// URL prompts embed the default in the prompt text, and the handler
	// treats empty input as "accept the default". Typed URL is validated and
	// stored. The same flow covers BYOC, staging / pre-prod / dev — any
	// non-default endpoint works the same way.
	if addBaseUrl == "" {
		questions = append(questions, question{
			Text: fmt.Sprintf("Base URL [%s]: ", config.DefaultBaseUrl),
			Handler: func(s string) error {
				s = cleanInput(s)
				if s == "" {
					addBaseUrl = config.DefaultBaseUrl
					return nil
				}
				normalized, err := validateAndNormalizeUrl(s)
				if err != nil {
					return err
				}
				addBaseUrl = normalized
				return nil
			},
		})
	}
	if addMgmntUrl == "" {
		questions = append(questions, question{
			Text: fmt.Sprintf("Management URL [%s]: ", config.DefaultMgmntUrl),
			Handler: func(s string) error {
				s = cleanInput(s)
				if s == "" {
					addMgmntUrl = config.DefaultMgmntUrl
					return nil
				}
				normalized, err := validateAndNormalizeUrl(s)
				if err != nil {
					return err
				}
				addMgmntUrl = normalized
				return nil
			},
		})
	}

	if addWorkspace == "" {
		questions = append(questions, question{
			Text: fmt.Sprintf("Default workspace [%s]: ", config.DefaultWorkspace),
			Handler: func(s string) error {
				ws, err := normalizeProfileWorkspace(cleanInput(s))
				addWorkspace = ws
				return err
			},
		})
	}

	if err := ask(questions); err != nil {
		return clierr.Wrap(err, clierr.CodeInvalidUsage, "")
	}

	if addName == "" {
		return clierr.New("profile name is required", clierr.CodeInvalidUsage)
	}
	if addServiceToken == "" {
		return clierr.New("service token is required", clierr.CodeInvalidUsage)
	}

	fmt.Println("\n Profile Summary:")
	fmt.Printf("   Name: %s\n", addName)
	fmt.Printf("   Service Token: [HIDDEN]\n")
	fmt.Printf("   Base URL: %s\n", addBaseUrl)
	fmt.Printf("   Management URL: %s\n", addMgmntUrl)
	if addWorkspace != "" {
		fmt.Printf("   Default workspace: %s\n", addWorkspace)
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\n Add this profile? (Y/n): ")
		response, err := reader.ReadString('\n')
		if err != nil {
			return clierr.Wrap(err, clierr.CodeInvalidUsage, "failed to read the answer")
		}

		response = strings.ToLower(strings.TrimSpace(response))
		if response == "y" || response == "yes" {
			break
		}
		if response == "n" || response == "no" || response == "" {
			say(cmd, "Profile creation cancelled; nothing was saved.")
			return nil
		}

		fmt.Println(" Please enter 'y' for yes or 'n' for no")
	}

	if cfg.ActiveProfile == "" {
		cfg.ActiveProfile = addName
	}

	cfg.Profiles[addName] = config.Profile{
		BaseUrl:      config.ConfigString{Value: addBaseUrl},
		MgmntUrl:     config.ConfigString{Value: addMgmntUrl},
		ServiceToken: config.ConfigString{Value: addServiceToken},
		Workspace:    config.ConfigString{Value: addWorkspace},
	}

	err := config.SaveProfileConfig(cfg, path)
	if err != nil {
		return clierr.Wrap(err, clierr.CodeConfigInvalid, "")
	}

	if cfg.ActiveProfile == addName {
		say(cmd, "Profile %q added; it is the active profile.", addName)
	} else {
		say(cmd, "Profile %q added; the active profile is still %q (run `suprsend profile use %s` to switch).", addName, cfg.ActiveProfile, addName)
	}
	return nil
}
