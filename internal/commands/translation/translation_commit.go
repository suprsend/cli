package translation

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
)

var translationCommitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Publish all draft template translation changes to live",
	Long:  "Promote template translation changes from draft to live mode. Publishes every pending draft translation file in the workspace at once; there is no per-file commit.",
	Annotations: map[string]string{
		"skills:tip.a-prompt": "The confirmation prompt only appears when stdin is a TTY: in non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`. The result is `committed`, or `unchanged` (exit 0) when nothing was pending. `--dry-run` makes no API calls: it reports `would-commit` without checking the workspace or whether anything is pending.",
	},
	Example: `  # Commit all pending translation changes to live
  suprsend translation commit

  # Commit in the production workspace
  suprsend translation commit --workspace production

  # Dry run: echo what the command would do, without calling the API
  suprsend translation commit --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		commitMessage, _ := cmd.Flags().GetString("commit-message")

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		report := utils.NewReport("translation commit", workspace, dryRun)
		if dryRun {
			report.Add("translations", utils.StatusWouldCommit, "")
			return report.Finish(nil)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			msg := fmt.Sprintf("This will promote translations to live in workspace \"%s\". Continue?", workspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		mgmntClient := utils.GetSuprSendMgmntClient()
		spinner := utils.NewSpinner("Committing translation...")
		commitStatus, err := mgmntClient.FinalizeTranslation(workspace, commitMessage)
		spinner.Stop("")
		if err != nil {
			err = clierr.Wrap(err, clierr.CodeAPIInternal, "")
			report.Fail("translations", err)
			return report.Finish(err)
		}
		status, detail := utils.PushStatus(commitStatus)
		report.Add("translations", status, detail)
		return report.Finish(nil)
	},
}

func init() {
	translationCommitCmd.Flags().String("commit-message", "", "Message describing the changes being committed")
	translationCommitCmd.Flags().BoolP("dry-run", "n", false, "Report would-commit without calling the API")
	translationCommitCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt")
	TranslationCmd.AddCommand(translationCommitCmd)
}
