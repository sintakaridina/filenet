package clipboard

import (
	"path/filepath"
	"strings"
	"testing"
)

func norm(paths []string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = strings.ReplaceAll(p, "\\", "/")
	}
	return out
}

func TestNormalizeClipboardPathFileURI(t *testing.T) {
	got, err := normalizeClipboardPath("file:///home/sinta/Downloads/test.zip")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Clean("/home/sinta/Downloads/test.zip")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestNormalizeClipboardPathsPlain(t *testing.T) {
	paths, err := normalizeClipboardPaths([]string{"/home/sinta/a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if paths[0] != filepath.Clean("/home/sinta/a.txt") {
		t.Fatalf("unexpected: %v", paths)
	}
}

func TestParseURIList(t *testing.T) {
	text := "# comment\nfile:///home/user/a.txt\nfile:///home/user/b.png\n"
	paths, err := parseURIList(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths, got %d", len(paths))
	}
	norm := norm(paths)
	if norm[0] != "/home/user/a.txt" || norm[1] != "/home/user/b.png" {
		t.Fatalf("unexpected paths: %v", norm)
	}
}

func TestParseURIListEmpty(t *testing.T) {
	_, err := parseURIList("https://example.com\n")
	if err == nil {
		t.Fatal("expected error for non-file URIs")
	}
}

func TestParseURIListWindowsPath(t *testing.T) {
	text := "file:///C:/Users/test/doc.pdf\n"
	paths, err := parseURIList(text)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(norm(paths)[0], "doc.pdf") {
		t.Fatalf("unexpected path: %v", paths)
	}
}
