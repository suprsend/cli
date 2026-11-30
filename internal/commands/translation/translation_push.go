package translation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/state"
	"github.com/suprsend/cli/internal/utils"
	"github.com/suprsend/cli/mgmnt"
)

var translationPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Upload template translation files to a workspace as drafts (--commit to go live)",
	Long:  "Upload local template translation JSON files to a workspace. Reads all .json files from the input directory (default `./suprsend/translations`) and saves them as drafts; --json is used instead of the directory. --commit then publishes **every** draft translation change in the workspace, not only the files of this push; it is skipped when a file failed to push.",
	Example: `  # Push translations from default directory
  suprsend translation push

  # Push and commit to live immediately
  suprsend translation push --commit

  # Dry run: see which files differ from the workspace's drafts, without changing anything
  suprsend translation push --dry-run`,
	Annotations: map[string]string{
		"skills:tip.a-result": "Push first lists the workspace's draft translation files and sends only the files whose content differs. Each file is reported on stdout as `created`, `updated`, `unchanged` (not sent) or `failed`; with `--commit`, a final `translations` line says `committed` or `unchanged`. With `-o json` the result is one JSON object with `items` and `counts`.",
		"skills:tip.b-commit": "`--commit` publishes all pending draft translation files in the workspace, including ones someone else drafted. If any file of this push failed, nothing is committed and the command exits non-zero. The confirmation prompt only appears when stdin is a TTY: in non-interactive shells (CI, agents) the commit proceeds without asking, even without `-F`.",
		"skills:tip.c-dryrun": "`--dry-run` lists the workspace's draft translation files, compares, and sends nothing: each file is reported `would-create`, `would-update` or `unchanged`, and with `--commit` a final `translations` line says `would-commit`, or `unchanged` when no file would be sent and the drafts are already live. It needs a working token and an existing workspace, since it reads from the API; it writes nothing.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		outputDir, _ := cmd.Flags().GetString("dir")
		commit, _ := cmd.Flags().GetBool("commit")
		commitMessage, _ := cmd.Flags().GetString("commit-message")
		jsonPayload, _ := cmd.Flags().GetString("json")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		force, _ := cmd.Flags().GetBool("force")

		if commit && !dryRun && !force {
			msg := fmt.Sprintf("This will push and promote translations to live in workspace \"%s\". Continue?", workspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		mgmntClient := utils.GetSuprSendMgmntClient()
		report := utils.NewReport("translation push", workspace, dryRun)
		var failures []string
		var failedErrs []error
		fail := func(resource, action string, err error) {
			report.Fail(resource, err)
			failures = append(failures, clierr.ItemFailure(resource, action, err))
			failedErrs = append(failedErrs, err)
		}
		// The workspace's draft files, to send only the files that differ.
		// A dry run reads them too, and stops before sending.
		remote, err := draftFingerprints(mgmntClient, workspace)
		if err != nil {
			return report.Finish(err)
		}
		wouldSend := 0 // files a dry run found to differ
		push := func(fileName string, content map[string]any) {
			resource := "translations/" + fileName
			fp, exists := remote[fileName]
			if exists && fp == state.Fingerprint(content) {
				report.Add(resource, utils.StatusUnchanged, "")
				return
			}
			if dryRun {
				wouldSend++
				status := utils.StatusWouldUpdate
				if !exists {
					status = utils.StatusWouldCreate
				}
				report.Add(resource, status, "")
				return
			}
			spinner := utils.NewSpinner(fmt.Sprintf("Pushing %s...", fileName))
			err := mgmntClient.PushTranslation(workspace, fileName, map[string]any{"content": content})
			spinner.Stop("")
			if err != nil {
				fail(resource, "failed to push", err)
				return
			}
			status := utils.StatusUpdated
			if !exists {
				status = utils.StatusCreated
			}
			report.Add(resource, status, "")
		}

		if jsonPayload != "" {
			// Parse as map of filename -> content
			var translations map[string]map[string]any
			if err := json.Unmarshal([]byte(jsonPayload), &translations); err != nil {
				return clierr.Wrap(err, clierr.CodeFileParseFailed, "")
			}
			for filename, content := range translations {
				push(filename+".json", content)
			}
		} else {
			if outputDir == "" {
				outputDir = filepath.Join(".", "suprsend", "translations")
			}

			files, err := utils.ReadDir(outputDir)
			if err != nil {
				return clierr.Wrap(err, clierr.CodeFileNotFound, "")
			}

			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") {
					continue
				}
				resource := "translations/" + file.Name()
				data, err := os.ReadFile(filepath.Join(outputDir, file.Name()))
				if err != nil {
					fail(resource, "failed to read", clierr.Wrap(err, clierr.CodeFileNotFound, ""))
					continue
				}
				var content map[string]any
				if err := json.Unmarshal(data, &content); err != nil {
					fail(resource, "failed to parse", clierr.Wrap(err, clierr.CodeFileParseFailed, ""))
					continue
				}
				push(file.Name(), content)
			}
		}

		if dryRun {
			// As in a real run, nothing is committed when a file failed.
			if commit && len(failures) == 0 {
				status, detail := utils.StatusWouldCommit, "every draft translation file in the workspace"
				if wouldSend == 0 && draftIsLive(mgmntClient, workspace, remote) {
					status, detail = utils.DryRunNothingToSend(true, true)
				}
				report.Add("translations", status, detail)
			}
			if len(failures) > 0 {
				return report.Finish(clierr.Failures(fmt.Sprintf("%d translation(s) failed local checks", len(failures)), failures, clierr.CodeFileParseFailed))
			}
			return report.Finish(nil)
		}

		// A commit publishes every draft translation file in the workspace,
		// so it is skipped when a file of this push failed: going live with
		// some of the files would be worse than going live with none.
		if commit && len(failures) > 0 {
			log.Warn("translations not committed: some files failed to push; fix them and run the command again")
		}
		if commit && len(failures) == 0 {
			spinner := utils.NewSpinner("Committing translations...")
			commitStatus, err := mgmntClient.FinalizeTranslation(workspace, commitMessage)
			spinner.Stop("")
			if err != nil {
				err = clierr.Wrap(err, clierr.CodeAPIInternal, "")
				report.Fail("translations", err)
				return report.Finish(err)
			}
			status, detail := utils.PushStatus(commitStatus)
			report.Add("translations", status, detail)
		}

		if len(failures) > 0 {
			code := clierr.FailuresCode(failedErrs)
			summary := fmt.Sprintf("%d translation(s) failed to push", len(failures))
			if code == clierr.CodeFileParseFailed {
				summary = fmt.Sprintf("%d translation(s) failed local checks", len(failures))
			}
			return report.Finish(clierr.Failures(summary, failures, code))
		}
		return report.Finish(nil)
	},
}

func init() {
	translationPushCmd.Flags().BoolP("commit", "c", false, "Promote changes from draft to live after pushing")
	translationPushCmd.Flags().String("commit-message", "", "With --commit: message describing the changes being committed")
	translationPushCmd.Flags().StringP("dir", "d", "", "Directory containing translation JSON files (default: ./suprsend/translations)")
	translationPushCmd.Flags().StringP("json", "j", "", `Translations as a JSON object mapping translation file names without the .json extension to their content objects, e.g. '{"candidate.es":{"key":"valor"},"fr":{"key":"valeur"}}' pushes candidate.es.json and fr.json`)
	translationPushCmd.Flags().BoolP("dry-run", "n", false, "Compare with the workspace and report what a real push would do, without changing anything (reads only)")
	translationPushCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt when --commit is set")
	TranslationCmd.AddCommand(translationPushCmd)
}

// draftIsLive reports whether the workspace's draft translation files, whose
// fingerprints are draft, are the same as the live ones: a commit then finds
// nothing to publish. A failed read counts as no.
func draftIsLive(client *mgmnt.SS_MgmntClient, workspace string, draft map[string]string) bool {
	live, err := fingerprints(client, workspace, "live")
	if err != nil || len(live) != len(draft) {
		return false
	}
	for name, fp := range draft {
		if live[name] != fp {
			return false
		}
	}
	return true
}

// draftFingerprints fingerprints the content of each of the workspace's
// draft translation files, by file name.
func draftFingerprints(client *mgmnt.SS_MgmntClient, workspace string) (map[string]string, error) {
	return fingerprints(client, workspace, "draft")
}

func fingerprints(client *mgmnt.SS_MgmntClient, workspace, mode string) (map[string]string, error) {
	resp, err := client.GetTranslations(workspace, mode)
	if err != nil {
		return nil, clierr.Wrap(err, clierr.CodeAPIInternal, "couldn't list the workspace's translations")
	}
	fps := map[string]string{}
	for _, r := range resp.Results {
		obj, ok := r.(map[string]any)
		if !ok {
			continue
		}
		// A file deleted in the draft is still listed, marked "deleted". It
		// must count as missing: an equal local file would otherwise be
		// "unchanged", and a commit would then delete it from live.
		if action, _ := obj["action"].(string); action == "deleted" {
			continue
		}
		if name, _ := obj["filename"].(string); name != "" {
			fps[name] = state.Fingerprint(obj["content"])
		}
	}
	return fps, nil
}

// DryRunSync returns a function that says what sending a translation file
// to workspace would do (would-create, would-update or unchanged), and
// whether the workspace's draft files already equal the live ones, so that
// a commit with nothing sent would publish nothing.
func DryRunSync(client *mgmnt.SS_MgmntClient, workspace string) (func(fileName string, content map[string]any) string, bool, error) {
	remote, err := draftFingerprints(client, workspace)
	if err != nil {
		return nil, false, err
	}
	same := draftIsLive(client, workspace, remote)
	return func(fileName string, content map[string]any) string {
		fp, exists := remote[fileName]
		switch {
		case !exists:
			return utils.StatusWouldCreate
		case fp == state.Fingerprint(content):
			return utils.StatusUnchanged
		}
		return utils.StatusWouldUpdate
	}, same, nil
}
