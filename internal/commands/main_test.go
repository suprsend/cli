package commands

import (
	"os"
	"testing"
)

// TestMain points the API hosts at an address nothing listens on. The API
// client is created once per process from these, and cobra keeps flag values
// between runs, so without this a test that gets further than it expects
// would call the real API.
func TestMain(m *testing.M) {
	os.Setenv("SUPRSEND_MGMNT_URL", "http://127.0.0.1:1/")
	os.Setenv("SUPRSEND_BASE_URL", "http://127.0.0.1:1/")
	os.Exit(m.Run())
}
