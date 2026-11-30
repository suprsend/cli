package workspace

import (
	"github.com/spf13/cobra"
)

var WorkspaceCmd = &cobra.Command{
	Use:   "workspace",
	Short: "List the workspaces a service token can reach",
	Long:  "Workspaces isolate notification resources (workflows, templates, schemas, events, categories, translations); most commands act on one, chosen with `-w`. The only subcommand is `list`: workspaces are created in the dashboard, not by the CLI.",
	Example: `  suprsend workspace list
  suprsend workspace list --limit 5
  suprsend workspace list --output json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	WorkspaceCmd.AddCommand(workspaceListCmd)
}
