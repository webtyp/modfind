package modfind_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"webtyp.com/modfind"
)

// A failed `go list -m -json all` carries go's own reason: «exit status 1» alone hid a private module that a release
// workflow could not fetch (D41 run 2).
func TestDiscover_ErrorSaysWhyGoListFailed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.25\n\nrequire example.com/missing v0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOMODCACHE", t.TempDir())
	t.Setenv("GOFLAGS", "-modcacherw")
	t.Setenv("GOPROXY", "off")
	_, err := modfind.New().Discover(dir)
	if err == nil || !strings.Contains(err.Error(), "example.com/missing") {
		t.Fatalf("the error must name what go could not resolve, got %v", err)
	}
}
