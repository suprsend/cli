package workflow

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
)

var workflowDisableCmd = &cobra.Command{
	Use:   "disable [<slug>]",
	Short: "Disable a workflow",
	Long:  "Disable a workflow so it stops running when triggered. It takes effect at once, with no draft or commit step. Pass the workflow slug as a positional argument or via --slug.",
	Example: `  # Disable a workflow (prompts for confirmation in an interactive terminal;
  # when stdin is not a TTY, e.g. CI or an agent shell, it disables without asking)
  suprsend workflow disable welcome

  # Disable without confirmation prompt
  suprsend workflow disable welcome --force

  # Dry run: echo what the command would do, without calling the API
  suprsend workflow disable welcome --dry-run`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")

		slug := utils.ResolveSlug(cmd, args)
		if slug == "" {
			return clierr.New("workflow slug is required: provide it as a positional argument or via --slug", clierr.CodeInvalidUsage)
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		report := utils.NewReport("workflow disable", workspace, dryRun)
		if dryRun {
			report.Add("workflows/"+slug, "would-disable", "")
			return report.Finish(nil)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			msg := fmt.Sprintf("This will disable workflow '%s' in workspace \"%s\". Live traffic for this workflow will stop. Continue?", slug, workspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		mgmntClient := utils.GetSuprSendMgmntClient()

		err := mgmntClient.ChangeStatusWorkflow(workspace, slug, false)
		if err != nil {
			err = clierr.Wrap(err, clierr.CodeAPIInternal, "")
			report.Fail("workflows/"+slug, err)
			return report.Finish(err)
		}

		report.Add("workflows/"+slug, utils.StatusDisabled, "")
		return report.Finish(nil)
	},
}

func init() {
	workflowDisableCmd.Flags().StringP("slug", "g", "", "Workflow slug")
	workflowDisableCmd.Flags().BoolP("dry-run", "n", false, "Report would-disable without calling the API (the slug is not checked)")
	workflowDisableCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt")
	WorkflowCmd.AddCommand(workflowDisableCmd)
}
