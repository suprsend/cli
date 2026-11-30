package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/commands/category"
	cattranslation "github.com/suprsend/cli/internal/commands/category/translation"
	"github.com/suprsend/cli/internal/commands/event"
	"github.com/suprsend/cli/internal/commands/schema"
	"github.com/suprsend/cli/internal/commands/template"
	"github.com/suprsend/cli/internal/commands/translation"
	"github.com/suprsend/cli/internal/commands/workflow"
	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/internal/utils"
	"github.com/suprsend/cli/mgmnt"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Copy assets from one workspace to another and make them live there",
	Long: "Sync notification assets from one workspace to another. For each asset type, sync pulls the source workspace (`--from`, default `staging`, in `--mode`, default `live`) into a local directory (`./suprsend/<type-dir>/`, or `<dir>/<type-dir>/` with `--dir`, where `<type-dir>` is `workflows`, `schemas`, `events`, `templates`, `translations` or `preference_categories`), then pushes every asset found in that directory to the destination workspace (`--to`, default `production`) and commits it, so synced assets go live in the destination immediately. `--mode` applies to workflows, schemas, categories, templates and translations; events and category translations have a single version. With categories, sync also copies the category translations (every locale except `en`) through `<dir>/preference_categories/translations/` and pushes them live. " +
		"Supports syncing all asset types or a specific type (workflow, schema, event, category, translation, template). Source and destination workspaces must be different.",
	Example: `  # Sync all assets from staging to production (pushes and commits to live)
  suprsend sync --from staging --to production

  # Sync only workflows
  suprsend sync --from staging --to production --assets workflow

  # Dry run: see what a sync would create, update or remove in production, without changing anything
  suprsend sync --from staging --to production --dry-run

  # Sync through a fresh directory so only assets that exist in staging are pushed
  suprsend sync --from staging --to production --dir ./sync-tmp`,
	Annotations: map[string]string{
		"skills:tip.a-direction":   "`--from` is the source (default `staging`), `--to` is the destination (default `production`); they must be different workspaces. Sync pushes **and commits** every asset type, so changes go **live** in the destination immediately. There is no draft-only sync.",
		"skills:tip.ab-categories": "Categories are replaced as a whole tree: a category that exists only in `--to` is **deleted** there, and that goes live. The `preference_categories` result line names them (`removes categories that are only in <to>: ...`), in a dry run too, so run `--dry-run` first. No other asset type is ever deleted in the destination.",
		"skills:tip.ac-statuses":   "Result statuses: `committed` (live), `unchanged` (the destination already matched), `pushed` for events, translation files and category translations (events and category translations have no draft, so they are live at once; translation files go live with the `translations` line that follows), `failed`; in a dry run `would-create` / `would-update` / `would-commit` / `unchanged`.",
		"skills:tip.b-commit":      "Committing is per asset: a workflow or schema that is saved as a draft but not committed (for example a workflow that fails validation) counts as a failure, and sync exits non-zero after trying the rest. Template variants that fail pre-commit validation are skipped while the valid ones are committed; the skipped variants are named in that template's result line, and a template with no valid changed variant counts as a failure. Events the destination rejects (typically a `payload_schema` pinned to a schema `version_no` that does not exist there, since each workspace numbers schema versions separately) are listed and count as a failure; the other events are still saved. Assets with nothing to commit (the destination already matches) count as success, so re-running sync is safe.",
		"skills:tip.c-local":       "Sync pushes **every** asset in the local sync directory, not just what it pulled: local-only workflows, schemas, events, templates or translation files under `./suprsend/{workflows,schemas,events,templates,translations}/` are pushed and committed too. Categories are the exception: `categories.json` is overwritten from the source. Pulled assets overwrite local files with the same slug. Use a fresh `--dir` to sync exactly what exists in the source.",
		"skills:tip.d-dryrun":      "`--dry-run` is a preview: it changes nothing in the destination and **nothing in your local files**. It pulls the source into a temporary copy of the sync directory, compares every asset in it with the destination, and reports `would-create`, `would-update` (templates name the parts that differ), `would-commit` (nothing to send, but the destination's draft differs from live, so the commit publishes it) or `unchanged` (the destination already has it and nothing would go live; for a category tree that matches what is live there, a pending draft is left as it is). A `would-update` that says `nothing new goes live` replaces a pending draft with what is already live. For categories it names the ones a real run would remove, and for a template it names draft variants in the destination that a commit would publish along with yours. It needs both workspaces to exist. Nothing is validated server-side: a workflow or variant the destination would reject is only caught by the real run. Add `--assets <type>` to scope to one resource type (workflow / schema / event / category / translation / template).",
		"skills:tip.e-confirm":     "The confirmation prompt only appears when stdin is a TTY. In non-interactive shells (CI, agents) sync starts immediately, even without `--force`.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		mode, _ := cmd.Flags().GetString("mode")
		fromWorkspace, _ := cmd.Flags().GetString("from")
		toWorkspace, _ := cmd.Flags().GetString("to")
		assets, _ := cmd.Flags().GetString("assets")
		dirPath, _ := cmd.Flags().GetString("dir")
		commit := true
		commitMessage, _ := cmd.Flags().GetString("commit-message")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		force, _ := cmd.Flags().GetBool("force")

		if config.RequireWorkspace() && (!cmd.Flags().Changed("from") || !cmd.Flags().Changed("to")) {
			return clierr.New("sync needs both --from and --to when SUPRSEND_REQUIRE_WORKSPACE is set", clierr.CodeInvalidUsage)
		}
		var err error
		if fromWorkspace, err = config.NormalizeWorkspace(fromWorkspace, "--from"); err != nil {
			return err
		}
		if toWorkspace, err = config.NormalizeWorkspace(toWorkspace, "--to"); err != nil {
			return err
		}
		if fromWorkspace == toWorkspace {
			return clierr.New("cannot sync within the same workspace; source and destination workspaces must be different", clierr.CodeInvalidUsage)
		}
		if mode != "live" && mode != "draft" {
			return clierr.New(fmt.Sprintf("invalid mode '%s'; valid options are: draft, live", mode), clierr.CodeInvalidUsage)
		}

		var assetsToSync []string
		switch assets {
		case "all":
			assetsToSync = []string{"category", "schema", "event", "template", "workflow", "translation"}
		case "workflow":
			assetsToSync = []string{"workflow"}
		case "schema":
			assetsToSync = []string{"schema"}
		case "event":
			assetsToSync = []string{"event"}
		case "category":
			assetsToSync = []string{"category"}
		case "translation":
			assetsToSync = []string{"translation"}
		case "template":
			assetsToSync = []string{"template"}
		default:
			return clierr.New(
				fmt.Sprintf("invalid asset type: '%s'; valid options are: all, workflow, schema, event, category, translation, template", assets),
				clierr.CodeInvalidUsage,
			)
		}

		if !dryRun && !force {
			msg := fmt.Sprintf("This will sync %s from \"%s\" to \"%s\" and commit each. Continue?", assets, fromWorkspace, toWorkspace)
			confirmed, err := utils.ConfirmDestructiveAction(msg)
			if err != nil || !confirmed {
				log.Info("Aborted.")
				return nil
			}
		}

		// A dry run reads both workspaces, so it checks them too.
		for _, ws := range []string{fromWorkspace, toWorkspace} {
			if err := utils.CheckWorkspace(ws); err != nil {
				return err
			}
		}

		// A dry run must not touch the local files. It works on a copy of
		// the sync directory instead: a real run pushes everything in that
		// directory, so the copy keeps the preview faithful.
		if dryRun {
			scratch, err := dryRunDir(dirPath, assetsToSync)
			if err != nil {
				return err
			}
			defer os.RemoveAll(scratch)
			dirPath = scratch
		}

		log.Debugf("Assets to sync: %v", assetsToSync)
		report := utils.NewSyncReport("sync", fromWorkspace, toWorkspace, dryRun)
		mgmntClient := utils.GetSuprSendMgmntClient()
		var failures []string

		for _, assetType := range assetsToSync {
			switch assetType {
			case "workflow":
				err := syncWorkflows(report, mgmntClient, fromWorkspace, toWorkspace, mode, dirPath, commit, commitMessage, dryRun)
				if err != nil {
					failures = append(failures, fmt.Sprintf("Failed to sync workflows: %v", err))
				}
			case "schema":
				err := syncSchemas(report, mgmntClient, fromWorkspace, toWorkspace, mode, dirPath, commit, commitMessage, dryRun)
				if err != nil {
					failures = append(failures, fmt.Sprintf("Failed to sync schemas: %v", err))
				}
			case "event":
				err := syncEvents(report, mgmntClient, fromWorkspace, toWorkspace, dirPath, dryRun)
				if err != nil {
					failures = append(failures, fmt.Sprintf("Failed to sync events: %v", err))
				}
			case "category":
				err := syncCategories(report, mgmntClient, fromWorkspace, toWorkspace, mode, dirPath, commit, commitMessage, dryRun)
				if err != nil {
					failures = append(failures, fmt.Sprintf("Failed to sync categories: %v", err))
				}
			case "translation":
				err := syncTranslation(report, mgmntClient, fromWorkspace, toWorkspace, mode, dirPath, commit, commitMessage, dryRun)
				if err != nil {
					failures = append(failures, fmt.Sprintf("Failed to sync translations: %v", err))
				}
			case "template":
				err := syncTemplates(report, mgmntClient, fromWorkspace, toWorkspace, mode, dirPath, commit, commitMessage, dryRun)
				if err != nil {
					failures = append(failures, fmt.Sprintf("Failed to sync templates: %v", err))
				}
			}
		}
		if len(failures) > 0 {
			return report.Finish(clierr.Failures("sync complete with errors", failures, clierr.CodeAPIInternal))
		}
		return report.Finish(nil)
	},
}

// syncDirs maps each asset type to its subdirectory of the sync directory.
var syncDirs = map[string]string{
	"workflow": "workflows", "schema": "schemas", "event": "events",
	"template": "templates", "translation": "translations", "category": "preference_categories",
}

// dryRunDir copies the asset directories of the sync directory (dirPath, or
// ./suprsend) into a temporary directory and returns it.
func dryRunDir(dirPath string, assets []string) (string, error) {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend")
	}
	scratch, err := os.MkdirTemp("", "suprsend-sync-dry-run-")
	if err != nil {
		return "", clierr.Wrap(err, clierr.CodeFileNotFound, "couldn't create a temporary directory for the dry run")
	}
	for _, asset := range assets {
		src := filepath.Join(dirPath, syncDirs[asset])
		if info, err := os.Stat(src); err != nil || !info.IsDir() {
			continue
		}
		if err := copyTree(filepath.Join(scratch, syncDirs[asset]), src); err != nil {
			os.RemoveAll(scratch)
			return "", clierr.Wrap(err, clierr.CodeFileNotFound, fmt.Sprintf("couldn't copy %s for the dry run", src))
		}
	}
	return scratch, nil
}

// copyTree copies the directory src to dst as plain files and directories,
// keeping only what a real sync reads:
//   - names starting with a dot are left out, as every reader skips them
//     (an editor's lock file is often a dangling link);
//   - a symbolic link to a file is copied as the file it points at, since
//     the readers open it. A link kept as a link would lead back to the
//     original, and the dry run's pull would write through it;
//   - a symbolic link to a directory is left out: the readers don't treat
//     it as a directory, so a real sync never pushes what is behind it.
func copyTree(dst, src string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		if utils.IsHidden(entry.Name()) {
			continue
		}
		from, to := filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())
		if entry.IsDir() { // false for a link to a directory
			if err := copyTree(to, from); err != nil {
				return err
			}
			continue
		}
		info, err := os.Stat(from) // follows a link to a file
		if err != nil || !info.Mode().IsRegular() {
			continue // a dangling link, a link to a directory, a socket...
		}
		data, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		if err := os.WriteFile(to, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// categoryDryRun says what a sync of the category tree source would do in
// workspace to, given the destination's draft and live trees (nil when
// there is none) and the note naming the categories it would remove.
//
// The service commits in the same transaction as the push, and answers "no
// changes to publish" when the pushed tree equals the live one: the whole
// push is then rolled back, so nothing is removed and a pending draft stays.
func categoryDryRun(source, draft, live any, to, removedDetail string) (string, string) {
	if live != nil && category.SameTree(live, source) {
		if draft != nil && !category.SameTree(draft, source) {
			return utils.StatusUnchanged, fmt.Sprintf("matches what is live in %s; the pending draft there is left as it is", to)
		}
		return utils.StatusUnchanged, fmt.Sprintf("matches what is live in %s", to)
	}
	if draft == nil {
		return utils.DryRunStatus(utils.StatusCreated, "", true)
	}
	if category.SameTree(draft, source) {
		return utils.DryRunNothingToSend(true, false)
	}
	return utils.DryRunStatus(utils.StatusUpdated, removedDetail, true)
}

func init() {
	rootCmd.AddCommand(syncCmd)

	// Flags consumed in Run
	syncCmd.Flags().StringP("from", "S", "staging", "Source workspace to pull assets from")
	syncCmd.Flags().StringP("to", "t", "production", "Destination workspace to push assets to")
	syncCmd.Flags().StringP("dir", "d", "", "Local directory for intermediate file storage; each asset type uses a subdirectory (default: ./suprsend)")
	syncCmd.Flags().StringP("mode", "m", "live", "Version of the source assets to pull: draft or live")
	syncCmd.Flags().StringP("assets", "a", "all", "Asset types to sync: all, workflow, schema, event, category, translation, or template")
	syncCmd.Flags().String("commit-message", "", "Commit message applied to every committed resource in this sync run")
	syncCmd.Flags().BoolP("dry-run", "n", false, "Compare the source with the destination and report what a real sync would do, without changing the destination or the local files (reads only)")
	syncCmd.Flags().BoolP("force", "F", false, "Skip confirmation prompt")
}

func syncWorkflows(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, mode, dirPath string, commit bool, commitMessage string, dryRun bool) error {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend", "workflows")
	} else {
		dirPath = filepath.Join(dirPath, "workflows")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling workflows from %s ...", fromWorkspace))

	workflows_resp, err := mgmntClient.GetWorkflows(fromWorkspace, mode)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting workflows")
	}

	writeStats, err := workflow.WriteWorkflowsToFiles(*workflows_resp, dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error writing workflows to files")
	}

	entries, err := utils.ReadDir(dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileNotFound, "error reading local workflows directory")
	}

	// Each item prints its own result line from here on; the spinner has to
	// be gone before the first one.
	spinner.Stop("")

	var errors []string
	// Items that couldn't be written locally are never pushed; report them too.
	for _, e := range writeStats.Errors {
		errors = append(errors, "pull: "+e)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		slug := entry.Name()
		path := filepath.Join(dirPath, slug, "workflow.json")
		data, err := os.ReadFile(path)
		if err != nil {
			errors = append(errors, fmt.Sprintf("error reading file %s: %v", path, err))
			report.Fail("workflows/"+slug, err)
			continue
		}

		var wf map[string]any
		if err := json.Unmarshal(data, &wf); err != nil {
			errors = append(errors, fmt.Sprintf("error unmarshalling JSON for %s: %v", path, err))
			report.Fail("workflows/"+slug, err)
			continue
		}

		wf["slug"] = slug

		if dryRun {
			status, detail, err := workflow.DryRunSync(mgmntClient, toWorkspace, slug, wf)
			if err != nil {
				errors = append(errors, clierr.ItemFailure("workflows/"+slug, "failed to compare", err))
				report.Fail("workflows/"+slug, err)
				continue
			}
			report.Add("workflows/"+slug, status, detail)
			continue
		}

		commitStatus, err := mgmntClient.PushWorkflow(toWorkspace, slug, wf, commit, commitMessage)
		if err != nil {
			errors = append(errors, clierr.ItemFailure("workflows/"+slug, "failed to push", err))
			report.Fail("workflows/"+slug, err)
			continue
		}
		status, detail := utils.PushStatus(commitStatus)
		report.Add("workflows/"+slug, status, detail)
	}
	spinner.Stop("")
	if len(errors) > 0 {
		return clierr.New(fmt.Sprintf("one or more workflows failed to sync:\n%s", strings.Join(errors, "\n")), clierr.CodeAPIInternal)
	}
	return nil
}

func syncSchemas(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, mode, dirPath string, commit bool, commitMessage string, dryRun bool) error {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend", "schemas")
	} else {
		dirPath = filepath.Join(dirPath, "schemas")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling schemas from %s ...", fromWorkspace))

	schemas_resp, err := mgmntClient.GetSchemas(fromWorkspace, mode)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting schemas")
	}

	writeStats, err := schema.WriteSchemasToFiles(schemas_resp, dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error writing schemas to files")
	}

	entries, err := utils.ReadDir(dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileNotFound, "error reading local schemas directory")
	}

	// Each item prints its own result line from here on; the spinner has to
	// be gone before the first one.
	spinner.Stop("")

	var errors []string
	// Items that couldn't be written locally are never pushed; report them too.
	for _, e := range writeStats.Errors {
		errors = append(errors, "pull: "+e)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		slug := entry.Name()
		sch, err := schema.ReadAndMergeSchemaFiles(filepath.Join(dirPath, slug), slug)
		if err != nil {
			errors = append(errors, err.Error())
			report.Fail("schemas/"+slug, err)
			continue
		}

		if dryRun {
			status, detail, err := schema.DryRunSync(mgmntClient, toWorkspace, slug, sch)
			if err != nil {
				errors = append(errors, clierr.ItemFailure("schemas/"+slug, "failed to compare", err))
				report.Fail("schemas/"+slug, err)
				continue
			}
			report.Add("schemas/"+slug, status, detail)
			continue
		}

		commitStatus, err := mgmntClient.PushSchema(toWorkspace, slug, sch, commit, commitMessage)
		if err != nil {
			errors = append(errors, clierr.ItemFailure("schemas/"+slug, "failed to push", err))
			report.Fail("schemas/"+slug, err)
			continue
		}
		status, detail := utils.PushStatus(commitStatus)
		report.Add("schemas/"+slug, status, detail)
	}
	spinner.Stop("")
	if len(errors) > 0 {
		return clierr.New(fmt.Sprintf("one or more schemas failed to sync:\n%s", strings.Join(errors, "\n")), clierr.CodeAPIInternal)
	}
	return nil
}

func syncEvents(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, dirPath string, dryRun bool) error {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend", "events")
	} else {
		dirPath = filepath.Join(dirPath, "events")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling events from %s ...", fromWorkspace))

	events_resp, err := mgmntClient.GetEvents(fromWorkspace)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting events")
	}
	writeStats, err := event.WriteEventsToFiles(events_resp, dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error writing events to files")
	}
	// Events that couldn't be written locally are never pushed; report them too.
	var failures []string
	for _, e := range writeStats.Errors {
		failures = append(failures, "pull: "+e)
	}
	failed := func() error {
		if len(failures) == 0 {
			return nil
		}
		return clierr.Failures("one or more events failed to sync", failures, clierr.CodeAPIInternal)
	}

	events, err := event.ReadEventsFromDir(dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error reading events from files")
	}
	if len(events) == 0 {
		spinner.Stop("")
		return failed()
	}
	if dryRun {
		statuses, err := event.DryRunSync(mgmntClient, toWorkspace, events)
		spinner.Stop("")
		if err != nil {
			return err
		}
		for i := range events {
			report.Add("events/"+event.EventName(events, i), statuses[i], "")
		}
		return failed()
	}
	spinner.UpdateMessage(fmt.Sprintf("Pushing events to %s ...", toWorkspace))
	records, err := mgmntClient.PushEventsFromPayload(toWorkspace, map[string]any{"events": events})
	spinner.Stop("")
	if err != nil {
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error pushing events")
	}
	for i := range events {
		name := "events/" + event.EventName(events, i)
		if i < len(records) && records[i].Failed() {
			report.Fail(name, fmt.Errorf("%s", event.RecordMessage(records[i])))
		} else {
			report.Add(name, utils.StatusPushed, "")
		}
	}
	if err := event.PushFailures(events, records); err != nil {
		failures = append(failures, err.Error())
	}
	return failed()
}

func syncCategories(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, mode, dirPath string, commit bool, commitMessage string, dryRun bool) error {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend", "preference_categories")
	} else {
		dirPath = filepath.Join(dirPath, "preference_categories")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling categories from %s ...", fromWorkspace))

	categoriesResp, err := mgmntClient.ListCategories(fromWorkspace, mode)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting categories")
	}
	filePath := filepath.Join(dirPath, "categories.json")
	err = category.WriteToFile(categoriesResp, filePath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error writing categories to files")
	}
	categories, err := category.ReadFromFile(filePath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error reading categories from file")
	}
	// The push replaces the destination's whole tree, so categories that
	// exist only there are deleted. Name them.
	removedDetail := ""
	// The destination draft's hash goes with the push, so the API refuses it
	// if the draft changes in between.
	expectedHash := ""
	var destDraft any // the destination's draft tree, for a dry run
	if dest, err := mgmntClient.ListCategories(toWorkspace, "draft"); err == nil && dest != nil {
		expectedHash = dest.Hash
		destDraft = dest.RootCategories
		if removed := category.RemovedCategories(dest.RootCategories, categories.RootCategories); len(removed) > 0 {
			removedDetail = fmt.Sprintf("removes categories that are only in %s: %s", toWorkspace, strings.Join(removed, ", "))
		}
	}
	if dryRun {
		spinner.Stop("")
		var destLive any
		if live, err := mgmntClient.ListCategories(toWorkspace, "live"); err == nil && live != nil {
			destLive = live.RootCategories
		}
		status, detail := categoryDryRun(categories.RootCategories, destDraft, destLive, toWorkspace, removedDetail)
		report.Add("preference_categories", status, detail)
		if err := syncCategoryTranslations(report, mgmntClient, fromWorkspace, toWorkspace, dirPath, true); err != nil {
			return clierr.Wrap(err, clierr.CodeAPIInternal, "error comparing category translations")
		}
		return nil
	}

	spinner.UpdateMessage(fmt.Sprintf("Pushing categories to %s ...", toWorkspace))
	commitStatus, err := mgmntClient.PushCategories(toWorkspace, categories, commit, commitMessage, expectedHash)
	spinner.Stop("")
	if err != nil {
		report.Fail("preference_categories", err)
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error pushing categories")
	}
	status, detail := utils.PushStatus(commitStatus)
	// "No changes" means the tree already matched live: the service rolls
	// the whole push back, so nothing was removed.
	if removedDetail != "" && commitStatus != mgmnt.NoChanges {
		detail = strings.TrimPrefix(detail+"; "+removedDetail, "; ")
	}
	report.Add("preference_categories", status, detail)

	// Sync category translations
	if err := syncCategoryTranslations(report, mgmntClient, fromWorkspace, toWorkspace, dirPath, false); err != nil {
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error syncing category translations")
	}

	return nil
}

func syncCategoryTranslations(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, dirPath string, dryRun bool) error {
	dirPath = filepath.Join(dirPath, "translations")
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return clierr.Wrap(err, clierr.CodeFileNotFound, "failed to create translations directory")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling category translations from %s ...", fromWorkspace))

	locales, err := mgmntClient.ListPreferenceTranslations(fromWorkspace)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting preference translation locales")
	}

	var errors []string
	fail := func(locale, msg string, err error) {
		errors = append(errors, msg)
		spinner.Stop("")
		report.Fail("preference_categories/translations/"+locale+".json", err)
	}

	for _, localeResult := range locales.Results {
		locale := localeResult.Locale

		// Skip English translations
		if locale == "en" {
			continue
		}

		translations, err := mgmntClient.GetPreferenceTranslationsForLocale(fromWorkspace, locale)
		if err != nil {
			fail(locale, fmt.Sprintf("failed to fetch translations for locale %s: %v", locale, err), err)
			continue
		}

		// The locale comes from the API; only accept a plain name so the file
		// can't land outside dirPath.
		if locale == "" || locale != filepath.Base(locale) {
			fail(locale, fmt.Sprintf("invalid locale %q", locale), fmt.Errorf("invalid locale %q", locale))
			continue
		}

		// Write translation file locally
		filename := filepath.Join(dirPath, fmt.Sprintf("%s.json", locale))
		fileData, err := json.MarshalIndent(translations, "", "  ")
		if err != nil {
			fail(locale, fmt.Sprintf("failed to serialize translations for locale %s: %v", locale, err), err)
			continue
		}

		if err := os.WriteFile(filename, fileData, 0644); err != nil {
			fail(locale, fmt.Sprintf("failed to write translation file for locale %s: %v", locale, err), err)
			continue
		}

		if dryRun {
			status, detail, err := cattranslation.PushLocale(mgmntClient, toWorkspace, locale, *translations, true)
			if err != nil {
				fail(locale, clierr.ItemFailure("preference_categories/translations/"+locale+".json", "failed to compare", err), err)
				continue
			}
			spinner.Stop("")
			report.Add("preference_categories/translations/"+locale+".json", status, detail)
			continue
		}

		// Push translation to destination workspace
		skipped, err := mgmntClient.PushPreferenceTranslation(toWorkspace, locale, *translations)
		if err != nil {
			fail(locale, clierr.ItemFailure("preference_categories/translations/"+locale+".json", "failed to push", err), err)
			continue
		}
		detail := "live"
		if note := skipped.Note(); note != "" {
			detail += "; " + note
		}
		spinner.Stop("")
		report.Add("preference_categories/translations/"+locale+".json", utils.StatusPushed, detail)
	}
	spinner.Stop("")

	if len(errors) > 0 {
		return clierr.New(fmt.Sprintf("one or more category translations failed to sync:\n%s", strings.Join(errors, "\n")), clierr.CodeAPIInternal)
	}
	return nil
}

func syncTranslation(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, mode, dirPath string, commit bool, commitMessage string, dryRun bool) error {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend", "translations")
	} else {
		dirPath = filepath.Join(dirPath, "translations")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling translations from %s ...", fromWorkspace))

	translations_resp, err := mgmntClient.GetTranslations(fromWorkspace, mode)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting translations")
	}
	writeStats, err := translation.WriteTranslationToFiles(*translations_resp, dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error writing translations to files")
	}
	files, err := utils.ReadDir(dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileNotFound, "error reading local translations directory")
	}

	// Each item prints its own result line from here on; the spinner has to
	// be gone before the first one.
	spinner.Stop("")

	var errors []string
	// Translations that couldn't be written locally are never pushed; report them too.
	for _, e := range writeStats.Errors {
		errors = append(errors, "pull: "+e)
	}
	var wouldDo func(fileName string, content map[string]any) string
	destDraftIsLive, wouldSend := false, 0 // for a dry run
	if dryRun {
		if wouldDo, destDraftIsLive, err = translation.DryRunSync(mgmntClient, toWorkspace); err != nil {
			return err
		}
	}
	successCount := 0
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		path := filepath.Join(dirPath, file.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			errors = append(errors, fmt.Sprintf("error reading file %s: %v", file.Name(), err))
			report.Fail("translations/"+file.Name(), err)
			continue
		}

		var translation map[string]any
		if err := json.Unmarshal(data, &translation); err != nil {
			errors = append(errors, fmt.Sprintf("error unmarshalling JSON for %s: %v", file.Name(), err))
			report.Fail("translations/"+file.Name(), err)
			continue
		}

		if dryRun {
			status := wouldDo(file.Name(), translation)
			if status != utils.StatusUnchanged {
				wouldSend++
			}
			report.Add("translations/"+file.Name(), status, "")
			successCount++
			continue
		}

		err = mgmntClient.PushTranslation(toWorkspace, file.Name(), map[string]any{"content": translation})
		if err != nil {
			errors = append(errors, clierr.ItemFailure("translations/"+file.Name(), "failed to push", err))
			report.Fail("translations/"+file.Name(), err)
			continue
		}

		successCount++
		report.Add("translations/"+file.Name(), utils.StatusPushed, "")
	}
	spinner.Stop("")
	if len(errors) > 0 {
		return clierr.New(fmt.Sprintf("one or more translations failed to sync:\n%s", strings.Join(errors, "\n")), clierr.CodeAPIInternal)
	}

	// Nothing pushed means nothing to commit (and a destination with no
	// translations yet has no draft to commit).
	if successCount == 0 || !commit {
		return nil
	}
	if dryRun {
		status, detail := utils.StatusWouldCommit, "every draft translation file in "+toWorkspace
		if wouldSend == 0 && destDraftIsLive {
			status, detail = utils.DryRunNothingToSend(true, true)
		}
		report.Add("translations", status, detail)
		return nil
	}

	spinner = utils.NewSpinner(fmt.Sprintf("Committing translations on %s ...", toWorkspace))
	commitStatus, err := mgmntClient.FinalizeTranslation(toWorkspace, commitMessage)
	spinner.Stop("")
	if err != nil {
		report.Fail("translations", err)
		return clierr.Wrap(err, clierr.CodeAPIInternal, fmt.Sprintf("failed to commit translations on %s", toWorkspace))
	}
	status, detail := utils.PushStatus(commitStatus)
	report.Add("translations", status, detail)
	return nil
}

func syncTemplates(report *utils.Report, mgmntClient *mgmnt.SS_MgmntClient, fromWorkspace, toWorkspace, mode, dirPath string, commit bool, commitMessage string, dryRun bool) error {
	if dirPath == "" {
		dirPath = filepath.Join(".", "suprsend", "templates")
	} else {
		dirPath = filepath.Join(dirPath, "templates")
	}

	spinner := utils.NewSpinner(fmt.Sprintf("Pulling templates from %s ...", fromWorkspace))

	var fetchMu sync.Mutex
	var fetchErrors []string
	results, err := template.FetchTemplates(mgmntClient, fromWorkspace, mode, "", template.FetchOptions{
		OnFetchError: func(slug string, err error) {
			fetchMu.Lock()
			fetchErrors = append(fetchErrors, clierr.ItemFailure("templates/"+slug, "couldn't fetch variants", err))
			fetchMu.Unlock()
		},
	})
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeAPIInternal, "error getting templates")
	}

	writeStats, err := template.WriteTemplatesToFiles(results, dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileParseFailed, "error writing templates to files")
	}
	log.Debugf("Wrote %d templates locally (%d failed)", writeStats.Success, writeStats.Failed)

	entries, err := utils.ReadDir(dirPath)
	if err != nil {
		spinner.Stop("")
		return clierr.Wrap(err, clierr.CodeFileNotFound, "error reading local templates directory")
	}

	// Each item prints its own result line from here on; the spinner has to
	// be gone before the first one.
	spinner.Stop("")

	var pushErrors []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		templateDir := filepath.Join(dirPath, slug)
		// Sync commits only the variants that pass pre-commit validation.
		status, detail, err := template.PushTemplate(mgmntClient, toWorkspace, slug, templateDir, template.PushOptions{
			CommitMessage: commitMessage, Commit: commit, SkipInvalid: true, DryRun: dryRun, PushAll: !dryRun, Overwrite: dryRun,
		})
		if err != nil {
			pushErrors = append(pushErrors, clierr.ItemFailure("templates/"+slug, "failed to push", err))
			report.Fail("templates/"+slug, err)
			continue
		}
		report.Add("templates/"+slug, status, detail)
	}
	spinner.Stop("")

	var errors []string
	for _, e := range fetchErrors {
		errors = append(errors, "pull: "+e)
	}
	for _, e := range writeStats.Errors {
		errors = append(errors, fmt.Sprintf("local write: %s", e))
	}
	for _, e := range pushErrors {
		errors = append(errors, fmt.Sprintf("push: %s", e))
	}
	if len(errors) > 0 {
		return clierr.New(
			fmt.Sprintf("one or more templates failed to sync (%d fetch failures, %d local-write failures, %d push failures):\n%s",
				len(fetchErrors), writeStats.Failed, len(pushErrors), strings.Join(errors, "\n")),
			clierr.CodeAPIInternal,
		)
	}
	return nil
}
