package commands

import (
	"os"
	"path/filepath"
	"testing"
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
