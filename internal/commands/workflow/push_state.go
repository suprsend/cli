package workflow

import (
	"errors"
	"fmt"
	"sort"

	log "github.com/sirupsen/logrus"
	"github.com/suprsend/cli/internal/clierr"
	"github.com/suprsend/cli/internal/state"
	"github.com/suprsend/cli/internal/utils"
	"github.com/suprsend/cli/mgmnt"
)

// workflowIgnore are the workflow fields the API manages. Fingerprints leave
// them out, so a draft and its live version (and files pulled in either
// mode) compare equal when their definitions do.
var workflowIgnore = []string{
	"$schema", "active_at", "commit_message", "created_at", "hash",
	"last_executed_at", "status", "updated_at", "updated_by", "validation_result",
}

func fingerprint(wf map[string]any) string {
	return state.Fingerprint(sortChannels(wf), workflowIgnore...)
}

// setFields are the node properties whose order has no meaning. Before
// suprsend-api #767 the API stored them as list(set(...)) and re-saved nodes
// on a draft read, so the order differed between two reads; drafts and live
// versions saved back then still differ in it. routing_channels_sequence is
// not one of them: its order is the order channels are tried in, and the API
// keeps it since #767. An older API still shuffles it, so against one a
// workflow with a routing sequence can read as changed when it isn't.
var setFields = []string{"channels", "mandatory_channels", "user_selection"}

// sortChannels returns v with those node properties, and the workflow's
// trigger_events, sorted. v is not modified.
func sortChannels(v any) any {
	out := sortSets(v)
	if wf, ok := out.(map[string]any); ok {
		sortStrings(wf, "trigger_events")
	}
	return out
}

func sortSets(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = sortSets(val)
		}
		if _, isNode := out["node_type"]; isNode {
			if props, ok := out["properties"].(map[string]any); ok {
				for _, f := range setFields {
					sortStrings(props, f)
				}
			}
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = sortSets(val)
		}
		return out
	}
	return v
}

// sortStrings replaces m[key] with a sorted copy when it is a list of strings.
func sortStrings(m map[string]any, key string) {
	list, ok := m[key].([]any)
	if !ok {
		return
	}
	for _, item := range list {
		if _, ok := item.(string); !ok {
			return
		}
	}
	sorted := append([]any(nil), list...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].(string) < sorted[j].(string) })
	m[key] = sorted
}

// localFingerprint fingerprints the local workflow for the comparison with
// the workspace's draft and with the entry recorded at the last pull or
// push.
//
// A file without is_enabled has the draft's value for the comparison with
// the draft (withStoredEnabled). That makes its fingerprint depend on the
// workspace: the recorded one was taken with the value the draft had then,
// or with none when the push created the workflow. So when the fingerprint
// doesn't match the record, the file is also fingerprinted with each value
// is_enabled could have had; a match means the file itself hasn't changed,
// and the recorded fingerprint is returned.
func localFingerprint(wf, draft map[string]any, remote string, base state.Entry, hasBase bool) string {
	local := fingerprint(withStoredEnabled(wf, draft))
	if _, set := wf["is_enabled"]; set || !hasBase || local == base.Local || local == remote {
		return local
	}
	if fingerprint(wf) == base.Local {
		return base.Local
	}
	for _, enabled := range []bool{true, false} {
		if fingerprint(withStoredEnabled(wf, map[string]any{"is_enabled": enabled})) == base.Local {
			return base.Local
		}
	}
	return local
}

// RecordPulled records a workflow just written by pull. draft is the
// workspace's draft of it, which is what push compares with; pass nil when
// wf is the draft, or when the draft couldn't be fetched. A draft that
// differs from the pulled live version is marked pending: it holds changes
// the file doesn't have.
func RecordPulled(st *state.File, workspace string, wf, draft map[string]any) {
	slug, _ := wf["slug"].(string)
	if slug == "" {
		return
	}
	fp := fingerprint(wf)
	entry := state.Entry{Remote: fp, Local: fp}
	if draft != nil {
		entry.Remote = fingerprint(draft)
		entry.Pending = entry.Remote != fp
	}
	st.Set(workspace, slug, entry)
}

// pendingNote says why a workflow whose draft holds unpulled changes was
// left alone.
const pendingNote = "the workspace's draft has changes that aren't in the file (it was pulled from live); pull with --mode draft to see them, or pass --overwrite to replace them"

// draftFingerprint fingerprints the workspace's draft of slug, or returns ""
// when the workspace has no such workflow.
func draftFingerprint(client *mgmnt.SS_MgmntClient, workspace, slug string) (string, error) {
	fp, _, err := draftOf(client, workspace, slug)
	return fp, err
}

// draftOf returns the fingerprint of the workspace's draft of slug and the
// draft itself, or "" and nil when the workspace has no such workflow.
func draftOf(client *mgmnt.SS_MgmntClient, workspace, slug string) (string, map[string]any, error) {
	wf, err := client.GetWorkflowDetailBySlug(workspace, slug, "draft")
	var ce *clierr.CLIError
	if errors.As(err, &ce) && ce.Code == clierr.CodeAPINotFound {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, clierr.Wrap(err, clierr.CodeAPIInternal, "")
	}
	if wf == nil {
		return "", nil, nil
	}
	return fingerprint(*wf), *wf, nil
}

// replacesDraftNote is the dry-run detail for an item that would be sent
// although it equals the live version: only the draft changes.
const replacesDraftNote = "replaces the workspace's draft, which has other changes; the file matches live, so nothing new goes live"

// liveOf returns the live version of slug, or nil when it has none.
func liveOf(client *mgmnt.SS_MgmntClient, workspace, slug string) (map[string]any, error) {
	wf, err := client.GetWorkflowDetailBySlug(workspace, slug, "live")
	if clierr.HasCode(err, clierr.CodeAPINotFound) || (err == nil && wf == nil) {
		return nil, nil
	}
	if err != nil {
		return nil, clierr.Wrap(err, clierr.CodeAPIInternal, "")
	}
	return *wf, nil
}

// draftIsLive reports whether a commit of slug would find nothing to
// publish. The API decides that by comparing the two versions' hashes; when
// a hash is missing the definitions are compared instead.
func draftIsLive(client *mgmnt.SS_MgmntClient, workspace, slug string, draft map[string]any) (bool, error) {
	live, err := liveOf(client, workspace, slug)
	if err != nil || live == nil || draft == nil {
		return false, err
	}
	draftHash, _ := draft["hash"].(string)
	liveHash, _ := live["hash"].(string)
	if draftHash != "" && liveHash != "" {
		return draftHash == liveHash, nil
	}
	return fingerprint(draft) == fingerprint(live), nil
}

// withStoredEnabled returns wf with is_enabled taken from draft when wf has
// no such key: a push without it keeps the workspace's value, so for the
// comparison the local copy has that value. wf is not modified.
func withStoredEnabled(wf, draft map[string]any) map[string]any {
	if _, ok := wf["is_enabled"]; ok || draft == nil {
		return wf
	}
	stored, ok := draft["is_enabled"]
	if !ok {
		return wf
	}
	out := make(map[string]any, len(wf)+1)
	for k, v := range wf {
		out[k] = v
	}
	out["is_enabled"] = stored
	return out
}

// pushOptions control how one workflow is pushed.
type pushOptions struct {
	commit        bool
	commitMessage string
	// overwrite pushes the local copy even over changes made in the
	// workspace since the last pull or push.
	overwrite bool
	// state is the record of earlier pulls and pushes; nil when there is
	// no directory to keep one in (--json).
	state *state.File
	// dryRun makes the same decision from the same reads, and sends and
	// records nothing.
	dryRun bool
}

// pushOne pushes a workflow unless the workspace already has it, or has a
// newer version of it, and returns its report status and detail.
func pushOne(client *mgmnt.SS_MgmntClient, workspace, slug string, wf map[string]any, opts pushOptions) (string, string, error) {
	resource := "workflows/" + slug
	remote, draft, err := draftOf(client, workspace, slug)
	if err != nil {
		return "", "", err
	}
	base, hasBase := opts.state.Get(workspace, slug)
	local := localFingerprint(wf, draft, remote, base, hasBase)

	switch action := state.Decide(local, remote, base, hasBase, opts.overwrite); action {
	case state.Conflict:
		if hasBase && base.Pending && remote == base.Remote {
			return "", "", clierr.New(fmt.Sprintf("%s: changed locally, and the draft in workspace %q has changes that aren't in the file (it was pulled from live)", resource, workspace), clierr.CodeAPIConflict).
				WithResource(resource).
				WithHint("copy your edit, pull with --mode draft to get the draft, and reapply it; or pass --overwrite to replace the draft with your copy")
		}
		return "", "", conflictError(resource, workspace, remote == "")
	case state.Skip:
		if opts.commit {
			return "", "", clierr.New(fmt.Sprintf("%s: not committed: %s", resource, skipReason(workspace, remote == "")), clierr.CodeAPIConflict).
				WithResource(resource).
				WithHint("pull it to see the change before committing, or pass --overwrite to push and commit your copy")
		}
		return utils.StatusSkipped, skipReason(workspace, remote == "") + "; pull to update the file, or pass --overwrite", nil
	case state.Pending:
		// Nothing changed since the pull. The draft is someone's pending
		// work: don't replace it with the live version, and don't commit it.
		if opts.commit {
			return utils.StatusUnchanged, "not committed: " + pendingNote, nil
		}
		return utils.StatusUnchanged, pendingNote, nil
	case state.Unchanged:
		if opts.dryRun {
			same := false
			if opts.commit {
				if same, err = draftIsLive(client, workspace, slug, draft); err != nil {
					return "", "", err
				}
			}
			s, d := utils.DryRunNothingToSend(opts.commit, same)
			return s, d, nil
		}
		opts.state.Set(workspace, slug, state.Entry{Remote: remote, Local: local})
		if !opts.commit {
			return utils.StatusUnchanged, "", nil
		}
		status, err := client.FinalizeWorkflow(workspace, slug, opts.commitMessage)
		if err != nil {
			return "", "", err
		}
		s, d := utils.PushStatus(status)
		return s, d, nil
	default:
		if opts.dryRun {
			status := utils.StatusUpdated
			if action == state.Create {
				status = utils.StatusCreated
			}
			// The file may be the live version while the draft holds
			// other changes: the push then replaces the draft with what is
			// already live, and the commit finds nothing to publish.
			if opts.commit && action != state.Create {
				if live, err := liveOf(client, workspace, slug); err != nil {
					return "", "", err
				} else if live != nil && fingerprint(withStoredEnabled(wf, live)) == fingerprint(live) {
					return utils.StatusWouldUpdate, replacesDraftNote, nil
				}
			}
			s, d := utils.DryRunStatus(status, "", opts.commit)
			return s, d, nil
		}
		commitStatus, err := client.PushWorkflow(workspace, slug, wf, opts.commit, opts.commitMessage)
		if err == nil || mgmnt.DraftSaved(err) {
			recordPushed(client, opts.state, workspace, slug, wf)
		}
		if err != nil {
			return "", "", err
		}
		if opts.commit {
			s, d := utils.PushStatus(commitStatus)
			if action == state.Create {
				d = "created"
			}
			return s, d, nil
		}
		if action == state.Create {
			return utils.StatusCreated, "", nil
		}
		return utils.StatusUpdated, "", nil
	}
}

// recordPushed records what the workspace holds after a push. When it can't
// be read back, the entry is dropped, so the next push compares with the
// workspace alone rather than with a stale record. The local fingerprint is
// taken against the draft as it is after the push, so a file without
// is_enabled is recorded with the value the workflow now has.
func recordPushed(client *mgmnt.SS_MgmntClient, st *state.File, workspace, slug string, wf map[string]any) {
	if st == nil {
		return
	}
	remote, draft, err := draftOf(client, workspace, slug)
	if err != nil || remote == "" {
		st.Delete(workspace, slug, false)
		return
	}
	st.Set(workspace, slug, state.Entry{Remote: remote, Local: fingerprint(withStoredEnabled(wf, draft))})
}

// saveState writes st, warning (not failing the push) when it can't: the
// push itself went through.
func saveState(st *state.File) {
	if err := st.Save(); err != nil {
		log.Warnf("couldn't save %s: %v; the next push can't tell what changed since this one", state.FileName, err)
	}
}

func skipReason(workspace string, deleted bool) string {
	if deleted {
		return fmt.Sprintf("deleted in workspace %q since the last pull or push, and not changed locally", workspace)
	}
	return fmt.Sprintf("changed in workspace %q since the last pull or push, and not changed locally", workspace)
}

func conflictError(resource, workspace string, deleted bool) error {
	what := "changed"
	if deleted {
		what = "deleted"
	}
	return clierr.New(fmt.Sprintf("%s: %s in workspace %q since the last pull or push, and also changed locally", resource, what, workspace), clierr.CodeAPIConflict).
		WithResource(resource).
		WithHint("copy your edit, pull to get the workspace's version, and reapply it; or pass --overwrite to replace the workspace's version with yours")
}

// DryRunSync says what sending wf to workspace would do, for `sync
// --dry-run`: would-create, would-update, or would-commit when the draft
// already matches. sync keeps no state and overwrites, so nothing is skipped.
func DryRunSync(client *mgmnt.SS_MgmntClient, workspace, slug string, wf map[string]any) (string, string, error) {
	return pushOne(client, workspace, slug, wf, pushOptions{commit: true, overwrite: true, dryRun: true})
}
