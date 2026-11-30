package category

import (
	"errors"
	"fmt"
	"path/filepath"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/commands/category/translation"
	"github.com/suprsend/cli/internal/utils"
)

var categoryCommitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Publish the workspace's draft preference categories to live",
	Long:  "Publish the workspace's draft preference categories to live. It does not read `categories.json`: it commits whatever draft is in the workspace, so run `category push` first (or use `category push --commit`). Before committing, it also pushes every non-English translation file from the `translations/` subdirectory of --dir (default `./suprsend/preference_categories/translations`); a translation push error does not stop the commit, but the command then exits non-zero.",
	Example: `  # Commit categories to live
  suprsend category commit

  # Commit in the production workspace
  suprsend category commit --workspace production

  # Commit with a message
  suprsend category commit --commit-message "Update notification preferences"`,
	Annotations: map[string]string{
		"skills:tip.a-irreversible": "Commit is irreversible: it promotes the draft to **live**. End-users immediately see the new preference categories on their notification settings page.",
		"skills:tip.b-translations": "Local translation files in the `translations/` subdirectory are pushed (live) before the commit. If a locale fails to push, the categories are still committed, but the command exits non-zero and names the failure. Run `suprsend category translation push` first to fix translations separately.",
		"skills:tip.c-confirm":      "The confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`. `--dry-run` makes no API calls: it reports only `preference_categories` as `would-commit` and does not list the translation files a real run pushes live first.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		commitMsg, _ := cmd.Flags().GetString("commit-message")
		dir, _ := cmd.Flags().GetString("dir")

		// Determine the category directory
		categoryDir := dir
		if categoryDir == "" {
			categoryDir = filepath.Join(".", defaultCategoryDir)
		}

		translationDir := filepath.Join(categoryDir, "translations")

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		report := utils.NewReport("category commit", workspace, dryRun)
		if dryRun {
			report.Add("preference_categories", utils.StatusWouldCommit, "")
			return report.Finish(nil)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			msg := fmt.Sprintf("This will promote categories to live in workspace \"%s\". Continue?", workspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		// Translations are not part of the commit (they have no draft state),
		// so a failed locale doesn't block it, but it does fail the command.
		_, terr := translation.PushTranslations(report, workspace, "", translationDir, false)
		var ce *clierr.CLIError
		if errors.As(terr, &ce) && (ce.Code == clierr.CodeInvalidUsage || ce.Code == clierr.CodeFileNotFound) {
			log.Debugf("No translations to push: %v", terr)
			terr = nil
		}

		spinner := utils.NewSpinner("Committing categories...")
		commitStatus, err := utils.GetSuprSendMgmntClient().FinalizeCategories(workspace, commitMsg)
		spinner.Stop("")
		if err != nil {
			err = clierr.Wrap(err, clierr.CodeAPIInternal, "")
			report.Fail("preference_categories", err)
			return report.Finish(err)
		}
		status, detail := utils.PushStatus(commitStatus)
		report.Add("preference_categories", status, detail)
		if terr != nil {
			return report.Finish(clierr.New(fmt.Sprintf("categories committed to %s, but translations failed to push: %v", workspace, terr), clierr.CodeAPIInternal))
		}
		return report.Finish(nil)
	},
}

func init() {
	categoryCommitCmd.Flags().StringP("dir", "d", "", "Directory whose translations/ subdirectory is pushed before the commit; categories.json in it is not read (default: ./"+defaultCategoryDir+")")
	categoryCommitCmd.PersistentFlags().String("commit-message", "", "Message describing the changes being committed")
	categoryCommitCmd.Flags().BoolP("dry-run", "n", false, "Report would-commit without calling the API (translation files are not listed)")
	categoryCommitCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt")
	CategoryCmd.AddCommand(categoryCommitCmd)
}
