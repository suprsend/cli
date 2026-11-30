package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Saving tightens a config file that an older version wrote as 0644: the
// file holds service tokens, and WriteFile alone keeps an existing file's
// mode.
func TestSaveProfileConfigTightensExistingFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not enforced on Windows")
	}
	path := filepath.Join(t.TempDir(), "suprsend.yaml")
	if err := os.WriteFile(path, []byte("profiles: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &ProfileConfig{Profiles: map[string]Profile{"a": {ServiceToken: ConfigString{Value: "tok"}}}}
	if err := SaveProfileConfig(cfg, path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
}
