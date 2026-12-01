package category

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/commands/category/translation"
	"github.com/suprsend/cli/internal/utils"
	"github.com/suprsend/cli/mgmnt"
)

type jsonCategoryInput struct {
	Categories   *CategoriesOnDisk                             `json:"categories"`
	Translations map[string]mgmnt.PreferenceTranslationContent `json:"translations"`
}

var categoryPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Replace a workspace's draft preference categories with the local file (--commit to go live)",
	Long:  "Upload local preference categories and translations to a workspace. Reads `categories.json` and `translations/<locale>.json` from the input directory (default `./suprsend/preference_categories`). Categories are staged as a draft unless --commit is passed. A push replaces the whole draft tree: a category that is in the workspace but not in `categories.json` is removed (from live too with --commit). Translation files (every locale except `en`) are pushed first and take effect immediately, with or without --commit.",
	Example: `  # Push from local files (default directory)
  suprsend category push

  # Push from a custom directory
  suprsend category push --dir ./my-categories

  # Push and commit to live immediately
  suprsend category push --commit

  # Push categories inline via JSON
  suprsend category push --json '{"categories": {...}}'`,
	Annotations: map[string]string{
		"skills:tip.a-draft":    "Categories are written to the **draft** state. Run `suprsend category commit` to promote draft → live, or pass `--commit` to push + commit in one step.",
		"skills:tip.ab-replace": "A push **replaces the whole draft tree**, it does not merge: any category in the workspace that is missing from `categories.json` is removed from the draft, and with `--commit` from live. Start from a fresh `category pull` and edit that file. The result line names what was removed (`removed from the draft, not in the file: ...`), and `--dry-run` names what would be. `--json` is used instead of the files in `--dir`.",
		"skills:tip.b-live":     "Translations are not drafted: every non-English `translations/<locale>.json` (or `translations` entry in `--json`) is pushed **live immediately**, with or without `--commit`, before the categories are pushed.",
		"skills:tip.c-dryrun":   "`--dry-run` compares with the workspace and sends nothing: `preference_categories` is reported `would-create`, `would-update` or `unchanged` (with `--commit`, `would-commit` when there is nothing to send and the draft differs from live; a file that matches live stays `unchanged`, and a draft with other pending changes is then left alone and not committed), and the detail names the categories a real push would **remove** (`would be removed from the draft, not in the file: ...`). Each translation locale is read, compared and reported `would-create`, `would-update` or `unchanged` too. Run it before every category push. The commit itself is not simulated: a commit the service would refuse (a removed category still used by an active workflow) is only caught by the real run. It needs a working token and an existing workspace, since it reads from the API; it writes nothing.",
		"skills:tip.d-confirm":  "The `--commit` confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) it proceeds without asking, even without `-F`.",
		"skills:tip.e-result":   "The result lists each translation locale and then `preference_categories` as `created` or `updated` (saved as draft), `unchanged`, `committed` or `failed`. `unchanged` means nothing was sent: the draft already matches `categories.json` (with `--commit`, the draft already matched live), or the file matches live while the draft has other pending changes, which are then left alone and **not committed** even with `--commit` (the line says so; exit code 0). With `--commit` the push and the commit are one step on the server: if the commit is refused (a removed category is still used by an active workflow), exit code 1 and the draft is left as it was. If the draft changes in the workspace while the push runs, it fails with `api-conflict` and nothing is saved; run it again. The error code is `api-conflict`, or `api-validation-failed` for a refused commit, unless a locale failed in the same run: then it is `api-internal` and the reasons are in `details.failures`. Locales are `created`, `updated` or `unchanged` the same way, followed by a summary; with `-o json` it is one JSON object with `items` and `counts`.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		path, _ := cmd.Flags().GetString("dir")
		commit, _ := cmd.Flags().GetBool("commit")
		commitMessage, _ := cmd.Flags().GetString("commit-message")
		jsonPayload, _ := cmd.Flags().GetString("json")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		force, _ := cmd.Flags().GetBool("force")

		if commit && !dryRun && !force {
			msg := fmt.Sprintf("This will push and promote categories to live in workspace \"%s\". Continue?", workspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		report := utils.NewReport("category push", workspace, dryRun)
		mgmntClient := utils.GetSuprSendMgmntClient()
		translationStats := &translation.PushTranslationStats{}

		var categories *CategoriesOnDisk
		if jsonPayload != "" {
			var input jsonCategoryInput
			if err := json.Unmarshal([]byte(jsonPayload), &input); err != nil {
				return clierr.Wrap(err, clierr.CodeFileParseFailed, "")
			}
			if input.Categories == nil {
				return clierr.New("--json payload missing required \"categories\" field", clierr.CodeInvalidUsage)
			}
			categories = input.Categories

			// Translations don't have a draft/live distinction — push them
			// regardless of --commit so they always reflect the local state.
			for locale, t := range input.Translations {
				resource := "preference_categories/translations/" + locale + ".json"
				switch {
				case locale == "en":
					translationStats.SkippedEnglish++
					report.Add(resource, utils.StatusSkipped, "English is the source of truth and can't be pushed")
					continue
				}
				translationStats.Total++
				spinner := utils.NewSpinner(fmt.Sprintf("Pushing %s.json...", locale))
				status, detail, err := translation.PushLocale(mgmntClient, workspace, locale, t, dryRun)
				spinner.Stop("")
				if err != nil {
					translationStats.Failed++
					translationStats.Errors = append(translationStats.Errors, fmt.Sprintf("%s: failed to push: %v", resource, err))
					report.Fail(resource, err)
					continue
				}
				translationStats.Success++
				report.Add(resource, status, detail)
			}
		} else {
			translationDir := path
			if translationDir == "" {
				translationDir = filepath.Join(".", defaultCategoryDir)
			}
			translationDir = filepath.Join(translationDir, "translations")

			if path == "" {
				path = filepath.Join(".", defaultCategoryDir, "categories.json")
			} else {
				path = filepath.Join(path, "categories.json")
			}

			if _, err := os.Stat(path); os.IsNotExist(err) {
				return clierr.Wrap(err, clierr.CodeFileNotFound, "")
			}

			var err error
			categories, err = ReadFromFile(path)
			if err != nil {
				return clierr.Wrap(err, clierr.CodeFileParseFailed, "")
			}

			// Push translations first, regardless of --commit. They don't have a
			// draft/live model, so any local change should land immediately.
			// English-only / no-files cases get demoted from error to debug log so
			// they don't fail the broader category push.
			ts, terr := translation.PushTranslations(report, workspace, "", translationDir, dryRun)
			if ts != nil {
				translationStats = ts
			}
			if terr != nil {
				var ce *clierr.CLIError
				if errors.As(terr, &ce) && ce.Code == clierr.CodeInvalidUsage {
					log.Debugf("No translations to push: %v", terr)
				} else if errors.As(terr, &ce) && ce.Code == clierr.CodeFileNotFound {
					log.Debugf("No translation files found: %v", terr)
				}
			}
		}

		sectionCount, categoryCount := countSectionsAndCategories(categories)
		counts := fmt.Sprintf("%d section%s, %d categor%s", sectionCount, pluralS(sectionCount), categoryCount, pluralIes(categoryCount))
		spinner := utils.NewSpinner("Pushing categories...")
		status, detail, err := pushCategories(mgmntClient, workspace, categories, commit, commitMessage, dryRun)
		spinner.Stop("")
		if err != nil {
			report.Fail("preference_categories", err)
		} else {
			if detail != "" {
				counts += "; " + detail
			}
			report.Add("preference_categories", status, counts)
		}

		if err != nil || translationStats.Failed > 0 {
			return report.Finish(categoryPushError(translationStats, err))
		}
		return report.Finish(nil)
	},
}

// categoryPushError lists everything that failed in a category push: the
// categories themselves and each translation locale.
//
// The categories' own error code is kept (api-conflict for a draft that
// changed, api-validation-failed for a refused commit) unless a locale
// failed too.
func categoryPushError(t *translation.PushTranslationStats, categoryErr error) error {
	var failures []string
	code := clierr.CodeAPIInternal
	if categoryErr != nil {
		failures = append(failures, clierr.ItemFailure("preference_categories", "failed to push", categoryErr))
		var ce *clierr.CLIError
		if errors.As(categoryErr, &ce) && len(t.Errors) == 0 {
			code = ce.Code
		}
	}
	failures = append(failures, t.Errors...)
	return clierr.Failures("category push had errors", failures, code)
}

func countSectionsAndCategories(cats *CategoriesOnDisk) (int, int) {
	if cats == nil {
		return 0, 0
	}
	sectionCount, categoryCount := 0, 0
	for _, rc := range cats.RootCategories {
		sectionCount += len(rc.Sections)
		for _, s := range rc.Sections {
			categoryCount += len(s.Categories)
		}
	}
	return sectionCount, categoryCount
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func pluralIes(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

func init() {
	categoryPushCmd.Flags().StringP("dir", "d", "", "Directory containing category files (default: ./"+defaultCategoryDir+")")
	categoryPushCmd.PersistentFlags().BoolP("commit", "c", false, "Promote changes from draft to live after pushing")
	categoryPushCmd.PersistentFlags().String("commit-message", "", "With --commit: message describing the changes being committed")
	categoryPushCmd.Flags().StringP("json", "j", "", `Categories (and optional translations) as a JSON object. Required "categories" key holds the preference category structure. Optional "translations" key maps locale codes to objects with "sections" and "categories" keys, e.g. '{"categories":{"root_categories":[...]},"translations":{"es":{"sections":{"key":{"name":"...","description":"..."}},"categories":{"key":{"name":"...","description":"..."}}}}}'`)
	categoryPushCmd.Flags().BoolP("dry-run", "n", false, "Compare with the workspace and report what a real push would do, including the categories it would remove, without changing anything (reads only)")
	categoryPushCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt when --commit is set")
	CategoryCmd.AddCommand(categoryPushCmd)
}
