package commands

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/suprsend/cli/internal/utils"
)

// A sync dry run pulls into a copy of the sync directory, so the local
// files are never touched and local-only assets are still part of the
// preview.
func TestDryRunDirCopiesTheSyncDirectory(t *testing.T) {
	src := t.TempDir()
	wf := filepath.Join(src, "workflows", "local-only", "workflow.json")
	if err := os.MkdirAll(filepath.Dir(wf), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wf, []byte(`{"name":"Local only"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// Not an asset directory of this run: must not be copied.
	if err := os.MkdirAll(filepath.Join(src, "schemas", "s1"), 0o755); err != nil {
		t.Fatal(err)
	}

	scratch, err := dryRunDir(src, []string{"workflow", "template"})
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)

	copied := filepath.Join(scratch, "workflows", "local-only", "workflow.json")
	if data, err := os.ReadFile(copied); err != nil || string(data) != `{"name":"Local only"}` {
		t.Fatalf("copy = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(scratch, "schemas")); !os.IsNotExist(err) {
		t.Errorf("a directory of an asset type that isn't synced was copied")
	}
	// Writing into the copy leaves the source alone.
	if err := os.WriteFile(copied, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(wf); string(data) != `{"name":"Local only"}` {
		t.Errorf("the source file changed: %q", data)
	}
}

// Symbolic links in the sync directory are copied as what they point at. A
// link kept as a link would lead back into the original directory, and the
// dry run's pull would overwrite the real file through it.
func TestDryRunDirFollowsSymlinks(t *testing.T) {
	outside := t.TempDir()
	realFile := filepath.Join(outside, "workflow.json")
	if err := os.WriteFile(realFile, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	realDir := filepath.Join(outside, "shared")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(realDir, "workflow.json"), []byte("shared"), 0o644); err != nil {
		t.Fatal(err)
	}

	src := t.TempDir()
	abs := filepath.Join(src, "workflows", "abs")
	if err := os.MkdirAll(abs, 0o755); err != nil {
		t.Fatal(err)
	}
	// A file linked by absolute path, and a slug directory linked by a relative one.
	if err := os.Symlink(realFile, filepath.Join(abs, "workflow.json")); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	rel, err := filepath.Rel(filepath.Join(src, "workflows"), realDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, filepath.Join(src, "workflows", "rel")); err != nil {
		t.Fatal(err)
	}

	scratch, err := dryRunDir(src, []string{"workflow"})
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)

	for _, name := range []string{"abs", "rel"} {
		copied := filepath.Join(scratch, "workflows", name, "workflow.json")
		info, err := os.Lstat(copied)
		if err != nil || !info.Mode().IsRegular() {
			t.Fatalf("%s: the copy is not a regular file: %v, %v", name, info, err)
		}
		if err := os.WriteFile(copied, []byte("from the source workspace"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if data, _ := os.ReadFile(realFile); string(data) != "original" {
		t.Errorf("the linked file was overwritten: %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(realDir, "workflow.json")); string(data) != "shared" {
		t.Errorf("the file in the linked directory was overwritten: %q", data)
	}
}

// A link that points back at a directory being copied is an error, not an
// endless copy.
func TestDryRunDirStopsOnALinkLoop(t *testing.T) {
	src := t.TempDir()
	dir := filepath.Join(src, "workflows", "a")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(src, "workflows"), filepath.Join(dir, "loop")); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	scratch, err := dryRunDir(src, []string{"workflow"})
	if err == nil {
		os.RemoveAll(scratch)
		t.Fatal("no error for a link loop")
	}
}

// What a sync of the category tree would do depends on the destination's
// live tree too: the service refuses a push that equals it as "no changes"
// and rolls it back, so nothing is removed and a pending draft stays.
func TestCategoryDryRun(t *testing.T) {
	tree := func(slugs ...string) any {
		cats := []any{}
		for _, s := range slugs {
			cats = append(cats, map[string]any{"category": s, "name": s})
		}
		return []any{map[string]any{"root_category": "transactional", "sections": []any{map[string]any{"name": "", "categories": cats}}}}
	}
	removed := "removes categories that are only in production: extra"
	cases := []struct {
		name                string
		source, draft, live any
		want, contains      string
	}{
		{"no categories in the destination yet", tree("a"), nil, nil, utils.StatusWouldCreate, "then committed"},
		{"differs from draft and live", tree("a"), tree("a", "extra"), tree("b"), utils.StatusWouldUpdate, removed},
		{"equals live, draft has pending changes", tree("a"), tree("a", "extra"), tree("a"), utils.StatusUnchanged, "pending draft there is left"},
		{"equals live and draft", tree("a"), tree("a"), tree("a"), utils.StatusUnchanged, "matches what is live"},
		{"equals the draft, which isn't live yet", tree("a"), tree("a"), tree("b"), utils.StatusWouldCommit, ""},
	}
	for _, c := range cases {
		status, detail := categoryDryRun(c.source, c.draft, c.live, "production", removed)
		if status != c.want || !strings.Contains(detail, c.contains) {
			t.Errorf("%s: got %q (%s); want %q containing %q", c.name, status, detail, c.want, c.contains)
		}
		if c.want == utils.StatusUnchanged && strings.Contains(detail, "removes") {
			t.Errorf("%s: an unchanged tree announces removals: %s", c.name, detail)
		}
	}
}

// A dry run must not write the state file. Loading a file in the version 1
// layout marks it changed, so saving after a dry run would rewrite it.
func TestDryRunLeavesAnOldStateFileAlone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("a dry run sent %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"message":"workflow not found"}`))
	}))
	defer srv.Close()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SUPRSEND_SERVICE_TOKEN", "tok")
	t.Setenv("SUPRSEND_MGMNT_URL", srv.URL+"/")
	t.Setenv("SUPRSEND_PROFILE", "")
	t.Setenv("SUPRSEND_REQUIRE_WORKSPACE", "")
	// The API client is created once per process: drop the one an earlier
	// test may have left, so this run talks to the fake server.
	previous := utils.SDKInstance
	utils.SDKInstance = nil
	t.Cleanup(func() {
		utils.SDKInstance = previous
		rootCmd.SetArgs(nil)
	})

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "welcome"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "welcome", "workflow.json"), []byte(`{"name":"Welcome","tree":{"nodes":[]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(dir, ".suprsend-state.json")
	v1 := `{"version":1,"workspaces":{"staging":{"other":{"remote":"aaaa","local":"aaaa"}}}}`
	if err := os.WriteFile(statePath, []byte(v1), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCaptured(t, "workflow", "push", "--dry-run", "--dir", dir, "-w", "staging", "--config", "")
	if err != nil || !strings.Contains(out, "would-create") {
		t.Fatalf("dry run: %v\n%s", err, out)
	}
	if data, _ := os.ReadFile(statePath); string(data) != v1 {
		t.Errorf("the dry run rewrote the state file:\n%s", data)
	}
}
