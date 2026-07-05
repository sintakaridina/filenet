package paths

import (
	"path/filepath"
	"testing"
)

func TestFileURIToLocal(t *testing.T) {
	path, ok := FileURIToLocal("file:///home/sinta/Documents")
	want := filepath.Clean("/home/sinta/Documents")
	if !ok || path != want {
		t.Fatalf("got %q ok=%v want %q", path, ok, want)
	}
}
