package profiles

import (
	"github.com/spf13/cobra"
)

var ProfileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Manage saved profiles (service token, API URLs, default workspace)",
	Long:  "Manage the profiles stored in the config file (`$HOME/.suprsend.yaml`, or --config): each holds a service token, the API URLs and an optional default workspace. Optional: `SUPRSEND_SERVICE_TOKEN` alone is enough for one account, and when set it (and `SUPRSEND_BASE_URL` / `SUPRSEND_MGMNT_URL`) overrides the profile's values. Only useful if you have a BYOC/self-hosted SuprSend instance or if you want to manage multiple accounts. Not required for moving assets between workspaces in the same account. Not required for SaaS users.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}
