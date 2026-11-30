package event

import (
	"encoding/json"
	"errors"
	"fmt"
	log "github.com/sirupsen/logrus"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/utils"
	"github.com/suprsend/cli/mgmnt"
)

var eventPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Create or update events in a workspace from local files (takes effect at once)",
	Long:  "Push event definitions from local per-event directories to a workspace in a single bulk request. Reads `event.json` from every subdirectory of the input directory (default `./suprsend/events`); the event name comes from the `name` field inside each file, not from the directory name. Events have no draft: a push takes effect in the workspace at once, and there is no `event commit`.",
	Example: `  # Push all events from default directory
  suprsend event push

  # Push from a custom directory
  suprsend event push --dir ./my-events

  # Push an event inline via JSON, linked to the "user-signup" schema
  suprsend event push --json '{"events":[{"name":"user_signed_up","payload_schema":{"schema":"user-signup"}}]}'

  # Dry run: see which events differ from the workspace, without changing anything
  suprsend event push --dry-run`,
	Annotations: map[string]string{
		"skills:tip.a-results": "Push first lists the workspace's events and sends only the ones that are new or differ (by name, description and payload_schema). The API saves the valid events and reports each event separately. Each event is reported on stdout as `created`, `updated`, `unchanged` (not sent) or `failed`; rejected events (for example a `payload_schema` that names a schema or `version_no` that does not exist or is not live in the workspace) are listed by name and the command exits 1; the other events are still saved. With `-o json` the result is one JSON object with `items` and `counts`.",
		"skills:tip.ab-whole":  "An event is sent as given, not merged with what the workspace has: an event whose `payload_schema` is left out (in `event.json` or `--json`) has its existing schema link **removed**. Include every field you want to keep; `event pull` or `event get` shows the current ones. This differs from `schema push`, where a key left out keeps its value.",
		"skills:tip.ac-dryrun": "`--dry-run` lists the workspace's events, compares, and sends nothing: each event is reported `would-create`, `would-update` or `unchanged`, and the detail says when a real push would remove the event's schema link. It needs a working token and an existing workspace, since it reads from the API; it writes nothing.",
		"skills:tip.b-names":   "The API stores event names in upper case: `Order_Placed` is saved, triggered and pulled as `ORDER_PLACED`.",
		"skills:tip.c-rename":  "There is no rename: changing `name` in a pulled `event.json` and pushing creates a **new** event next to the old one, and workflows triggered by the old name keep using it. Push warns when a file's `name` no longer matches its directory.",
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := cmd.Flags().GetString("workspace")
		dir, _ := cmd.Flags().GetString("dir")
		jsonPayload, _ := cmd.Flags().GetString("json")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		// Resolve and validate the events payload BEFORE calling the API,
		// so dry-run still surfaces parse / file-not-found errors.
		var payload map[string]any
		if jsonPayload != "" {
			if err := json.Unmarshal([]byte(jsonPayload), &payload); err != nil {
				return clierr.Wrap(err, clierr.CodeFileParseFailed, "")
			}
			// Unlike an empty events directory, an empty or missing "events"
			// array here is a mistake in the payload, so don't treat it as
			// "nothing to push".
			if evs, ok := payload["events"].([]any); !ok || len(evs) == 0 {
				return clierr.New(`--json must be an object with a non-empty "events" array`, clierr.CodeInvalidUsage)
			}
		} else {
			if dir == "" {
				dir = filepath.Join(".", "suprsend", "events")
			}
			if _, statErr := os.Stat(dir); os.IsNotExist(statErr) {
				return clierr.New(fmt.Sprintf("events directory not found: %s", dir), clierr.CodeFileNotFound)
			}
			events, readErr := ReadEventsFromDir(dir)
			if readErr != nil {
				return clierr.Wrap(readErr, clierr.CodeFileParseFailed, "")
			}
			payload = map[string]any{"events": events}
		}

		eventsArr, _ := payload["events"].([]any)
		report := utils.NewReport("event push", workspace, dryRun)
		if len(eventsArr) == 0 {
			return report.Finish(nil)
		}

		spinner := utils.NewSpinner("Pushing events...")
		mgmntClient := utils.GetSuprSendMgmntClient()
		statuses, toSend, unlink, err := planEvents(mgmntClient, workspace, eventsArr)
		if err != nil {
			spinner.Stop("")
			return report.Finish(err)
		}
		// A dry run stops after the comparison, which only reads.
		if dryRun {
			spinner.Stop("")
			unlinked := map[string]bool{}
			for _, name := range unlink {
				unlinked[name] = true
			}
			for i := range eventsArr {
				detail := ""
				if obj, _ := eventsArr[i].(map[string]any); unlinked[eventKey(obj)] {
					detail = "removes its schema link: the event has no payload_schema here"
				}
				status, detail := utils.DryRunStatus(statuses[i], detail, false)
				report.Add("events/"+EventName(eventsArr, i), status, detail)
			}
			return report.Finish(nil)
		}
		for _, name := range unlink {
			if err := mgmntClient.DelinkEventSchema(workspace, name); err != nil {
				log.Warnf("events/%s: couldn't remove its schema link: %v; the event may still be validated against the old schema", name, err)
			}
		}
		var records []mgmnt.EventPushRecord
		if len(toSend) > 0 {
			payload["events"] = toSend
			records, err = mgmntClient.PushEventsFromPayload(workspace, payload)
		}
		spinner.Stop("")
		if err != nil {
			return report.Finish(clierr.Wrap(err, clierr.CodeAPIInternal, ""))
		}
		sent := 0 // index into toSend and records
		for i := range eventsArr {
			name := "events/" + EventName(eventsArr, i)
			if statuses[i] == utils.StatusUnchanged {
				report.Add(name, utils.StatusUnchanged, "")
				continue
			}
			if sent < len(records) && records[sent].Failed() {
				report.Fail(name, errors.New(RecordMessage(records[sent])))
			} else {
				report.Add(name, statuses[i], "")
			}
			sent++
		}
		return report.Finish(PushFailures(toSend, records))
	},
}

func init() {
	eventPushCmd.Flags().StringP("dir", "d", "", "Directory containing per-event subdirectories (default: ./suprsend/events)")
	eventPushCmd.Flags().StringP("json", "j", "", `Events payload as a JSON object with an "events" array, e.g. '{"events":[{"name":"user_signed_up","description":"Signup completed","payload_schema":{"schema":"user-signup","version_no":1}}]}'. payload_schema links the event to an existing schema by slug (version_no is optional); it is not an inline JSON Schema`)
	eventPushCmd.Flags().BoolP("dry-run", "n", false, "Compare with the workspace and report what a real push would do, without changing anything (reads only)")
	EventCmd.AddCommand(eventPushCmd)
}
