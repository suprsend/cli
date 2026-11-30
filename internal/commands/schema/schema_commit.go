package schema

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
)

var schemaCommitCmd = &cobra.Command{
	Use:   "commit [<slug>]",
	Short: "Publish a schema's draft to live",
	Long:  `Promote a schema from draft to live mode. Pass the schema slug as a positional argument or via --slug. Once committed, the schema changes become active immediately.`,
	Example: `  # Commit a schema to live (positional slug)
  suprsend schema commit order-placed

  # Commit using the flag form
  suprsend schema commit --slug order-placed

  # Commit in the production workspace
  suprsend schema commit order-placed --workspace production`,
	Annotations: map[string]string{
		"skills:tip.a-irreversible": "Commit is irreversible: it promotes the draft to **live**, and new workflow triggers immediately validate against the new schema.",
		"skills:tip.c-prompt":       "The confirmation prompt only appears when stdin is a TTY: in non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`. The result is `committed`, or `unchanged` (exit 0) when the draft already matched live. `--dry-run` makes no API calls: it reports `would-commit` without checking that the schema or the workspace exists.",
		"skills:tip.b-regen":        "After commit, regenerate types with `suprsend generate-types <language>` so consuming code stays in sync with the live schema.",
	},
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := utils.ResolveSlug(cmd, args)
		if slug == "" {
			return clierr.New("schema slug is required: provide it as a positional argument or via --slug", clierr.CodeInvalidUsage)
		}

		workspace, _ := cmd.Flags().GetString("workspace")
		commitMessage, _ := cmd.Flags().GetString("commit-message")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		report := utils.NewReport("schema commit", workspace, dryRun)
		if dryRun {
			report.Add("schemas/"+slug, utils.StatusWouldCommit, "")
			return report.Finish(nil)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			msg := fmt.Sprintf("This will promote schema '%s' to live in workspace \"%s\". Continue?", slug, workspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		mgmntClient := utils.GetSuprSendMgmntClient()
		spinner := utils.NewSpinner("Committing schema...")
		commitStatus, err := mgmntClient.FinalizeSchema(workspace, slug, commitMessage)
		spinner.Stop("")
		if err != nil {
			err = clierr.Wrap(err, clierr.CodeAPIInternal, "")
			report.Fail("schemas/"+slug, err)
			return report.Finish(err)
		}
		status, detail := utils.PushStatus(commitStatus)
		report.Add("schemas/"+slug, status, detail)
		return report.Finish(nil)
	},
}

func init() {
	schemaCommitCmd.Flags().StringP("slug", "g", "", "Schema slug")
	schemaCommitCmd.Flags().String("commit-message", "", "Message describing the changes being committed")
	schemaCommitCmd.Flags().BoolP("dry-run", "n", false, "Report would-commit without calling the API (the slug and the draft are not checked)")
	schemaCommitCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt")
	SchemaCmd.AddCommand(schemaCommitCmd)
}
