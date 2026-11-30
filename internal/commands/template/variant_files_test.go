package template

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/suprsend/cli/internal/clierr"
)

// A variant.json that refers to a body file which isn't there must fail:
// pushing on would send the literal "@body.raw.html" as the email body.
func TestMissingBodyFileIsAnError(t *testing.T) {
	dir := t.TempDir()
	variant := `{"channel":"email","id":"default","content":{"body":{"type":"raw","raw":{"html":"@body.raw.html"}}}}`
	if err := os.WriteFile(filepath.Join(dir, "variant.json"), []byte(variant), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := readAndAssembleVariant(dir)
	var ce *clierr.CLIError
	if !errors.As(err, &ce) || ce.Code != clierr.CodeFileNotFound {
		t.Fatalf("err = %v, want a file-not-found error", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "body.raw.html"), []byte("<p>hi</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readAndAssembleVariant(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, _, html, _ := getNestedValue(got, "content.body.raw.html")
	if html != "<p>hi</p>" {
		t.Errorf("body = %q, want the file's content", html)
	}
}
