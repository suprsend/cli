package utils

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/suprsend/cli/internal/config"
	"github.com/suprsend/cli/mgmnt"
)

// captureStdout runs f and returns what it wrote to stdout.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = orig }()
	f()
	w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}

func withOutputType(t *testing.T, outputType string) {
	t.Helper()
	prev := *config.Cfg
	config.Cfg.OutputType = config.ConfigString{Value: outputType}
	config.Cfg.MgmntUrl = config.ConfigString{Value: "https://management-api.suprsend.com/"}
	config.Cfg.Profile = config.ConfigString{Value: "staging"}
	t.Cleanup(func() { *config.Cfg = prev })
}

// Results go to stdout even when it is not a terminal (here, a pipe).
func TestReportPrettyWritesToPipedStdout(t *testing.T) {
	withOutputType(t, "pretty")
	out := captureStdout(t, func() {
		r := NewReport("template push", "evals-staging", false)
		r.Add("templates/welcome", StatusCommitted, "")
		r.Add("templates/reset", StatusUnchanged, "no changes to commit")
		r.Fail("templates/broken", errors.New("boom"))
		_ = r.Finish(errors.New("1 template(s) failed to push"))
	})
	for _, want := range []string{
		`template push: workspace "evals-staging" on management-api.suprsend.com (profile "staging")`,
		"committed    templates/welcome",
		"unchanged    templates/reset (no changes to commit)",
		"failed       templates/broken",
		"Done: 1 committed, 1 unchanged, 1 failed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
	// The failure reason is printed once, by the error, not in the report.
	if strings.Contains(out, "boom") {
		t.Errorf("pretty output repeats the failure reason:\n%s", out)
	}
}

func TestReportJSON(t *testing.T) {
	withOutputType(t, "json")
	out := captureStdout(t, func() {
		r := NewReport("workflow push", "staging", true)
		r.Add("workflows/welcome", StatusWouldCommit, "")
		_ = r.Finish(nil)
	})
	var got Report
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout is not one JSON document: %v\n%s", err, out)
	}
	if !got.OK || !got.DryRun || got.Workspace != "staging" || got.Counts[StatusWouldCommit] != 1 || len(got.Items) != 1 {
		t.Errorf("unexpected report: %+v", got)
	}
}

// A command that fails before doing anything prints no report; the error
// alone describes it.
func TestReportFinishWithoutItems(t *testing.T) {
	withOutputType(t, "json")
	out := captureStdout(t, func() {
		_ = NewReport("event pull", "staging", false).Finish(errors.New("resource not found"))
	})
	if out != "" {
		t.Errorf("expected no stdout, got %q", out)
	}
}

func TestClosestSlug(t *testing.T) {
	slugs := []string{"staging", "production", "evals-staging", "evals-pool-1"}
	if got := closestSlug("evals-stagign", slugs); got != "evals-staging" {
		t.Errorf("closestSlug(evals-stagign) = %q, want evals-staging", got)
	}
	if got := closestSlug("totally-different-name", slugs); got != "" {
		t.Errorf("closestSlug(totally-different-name) = %q, want no suggestion", got)
	}
}

// -q hides the header and warnings, never the results.
func TestReportQuietKeepsResults(t *testing.T) {
	withOutputType(t, "pretty")
	config.Cfg.Quiet = config.ConfigBool{Value: true}
	out := captureStdout(t, func() {
		r := NewReport("workflow push", "staging", true)
		r.Add("workflows/welcome", StatusWouldUpdate, "")
		_ = r.Finish(nil)
	})
	if !strings.Contains(out, "would-update workflows/welcome") || !strings.Contains(out, "Done: 1 would-update") {
		t.Errorf("quiet output is missing the results:\n%s", out)
	}
	if strings.Contains(out, "workflow push (dry run):") {
		t.Errorf("quiet output has the header:\n%s", out)
	}
}

func TestDryRunStatus(t *testing.T) {
	cases := []struct {
		status, detail string
		commit         bool
		want, contains string
	}{
		{StatusCreated, "", false, StatusWouldCreate, ""},
		{StatusUpdated, "sms/default", false, StatusWouldUpdate, "sms/default"},
		{StatusUpdated, "sms/default", true, StatusWouldUpdate, "then committed to live"},
		{StatusUnchanged, "", false, StatusUnchanged, ""},
		// Nothing to send is DryRunNothingToSend's business: it passes through.
		{StatusUnchanged, "", true, StatusUnchanged, ""},
		// An unchanged item with a note is one that is left alone, also by a commit.
		{StatusUnchanged, "not committed: pending draft", true, StatusUnchanged, "not committed"},
		{StatusSkipped, "changed in the workspace", true, StatusSkipped, "changed in the workspace"},
	}
	for _, c := range cases {
		got, detail := DryRunStatus(c.status, c.detail, c.commit)
		if got != c.want || !strings.Contains(detail, c.contains) {
			t.Errorf("DryRunStatus(%q, %q, %v) = %q, %q; want %q containing %q", c.status, c.detail, c.commit, got, detail, c.want, c.contains)
		}
	}
}

// With nothing to send, a commit publishes the draft unless it already is
// the live version, which the real run reports as unchanged.
func TestDryRunNothingToSend(t *testing.T) {
	cases := []struct {
		commit, draftIsLive bool
		want, contains      string
	}{
		{false, false, StatusUnchanged, ""},
		{false, true, StatusUnchanged, ""},
		{true, true, StatusUnchanged, "no changes to commit"},
		{true, false, StatusWouldCommit, "differs from live"},
	}
	for _, c := range cases {
		got, detail := DryRunNothingToSend(c.commit, c.draftIsLive)
		if got != c.want || !strings.Contains(detail, c.contains) {
			t.Errorf("DryRunNothingToSend(%v, %v) = %q, %q; want %q containing %q", c.commit, c.draftIsLive, got, detail, c.want, c.contains)
		}
	}
	// The detail is the real run's, so the two read the same.
	if _, real := PushStatus(mgmnt.NoChanges); real != "no changes to commit" {
		t.Errorf("the real run's detail changed to %q; keep DryRunNothingToSend in step", real)
	}
}
