package workflow

import (
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
)

var worklowEnableCmd = &cobra.Command{
	Use:   "enable [<slug>]",
	Short: "Enable a workflow",
	Long:  "Enable a workflow so it runs when triggered. It takes effect at once, with no draft or commit step. Pass the workflow slug as a positional argument or via --slug.",
	Example: `  # Enable a workflow by slug (positional)
  suprsend workflow enable welcome

  # Enable using the flag form
  suprsend workflow enable --slug welcome

  # Dry run: echo what the command would do, without calling the API
  suprsend workflow enable welcome --dry-run`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		slug := utils.ResolveSlug(cmd, args)
		if slug == "" {
			return clierr.New("workflow slug is required: provide it as a positional argument or via --slug", clierr.CodeInvalidUsage)
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		report := utils.NewReport("workflow enable", workspace, dryRun)
		if dryRun {
			report.Add("workflows/"+slug, "would-enable", "")
			return report.Finish(nil)
		}

		mgmntClient := utils.GetSuprSendMgmntClient()
		err := mgmntClient.ChangeStatusWorkflow(workspace, slug, true)
		if err != nil {
			err = clierr.Wrap(err, clierr.CodeAPIInternal, "")
			report.Fail("workflows/"+slug, err)
			return report.Finish(err)
		}

		report.Add("workflows/"+slug, utils.StatusEnabled, "")
		return report.Finish(nil)
	},
}

func init() {
	worklowEnableCmd.Flags().StringP("slug", "g", "", "Workflow slug")
	worklowEnableCmd.Flags().BoolP("dry-run", "n", false, "Report would-enable without calling the API (the slug is not checked)")
	WorkflowCmd.AddCommand(worklowEnableCmd)
}
