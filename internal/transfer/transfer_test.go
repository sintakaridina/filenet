package transfer

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAuthenticate(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	secret := "test-secret"
	errCh := make(chan error, 2)
	go func() {
		errCh <- Authenticate(server, secret, true)
	}()
	go func() {
		errCh <- Authenticate(client, secret, false)
	}()
	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil {
			t.Fatalf("auth failed: %v", err)
		}
	}
}

func TestAuthenticateWrongSecret(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	go func() {
		_ = Authenticate(server, "right", true)
	}()
	err := Authenticate(client, "wrong", false)
	if err == nil {
		t.Fatal("expected auth error")
	}
}

func TestManifestRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	manifest := Manifest{
		Files: []FileEntry{{Name: "a.txt", Size: 42}},
	}
	if err := WriteManifest(&buf, manifest); err != nil {
		t.Fatal(err)
	}
	got, err := ReadManifest(bufio.NewReader(&buf))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != 1 || got.Files[0].Name != "a.txt" {
		t.Fatalf("unexpected manifest: %+v", got)
	}
}

func TestFileStreamRoundTrip(t *testing.T) {
	payload := bytes.Repeat([]byte("abc"), 10000)
	var wire bytes.Buffer
	if err := WriteFileStream(&wire, bytes.NewReader(payload), int64(len(payload))); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := ReadFileStream(&wire, &out, int64(len(payload))); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, out.Bytes()) {
		t.Fatal("payload mismatch")
	}
}

func TestEndToEndTransfer(t *testing.T) {
	dir := t.TempDir()
	staging, err := NewStaging(filepath.Join(dir, "staging"))
	if err != nil {
		t.Fatal(err)
	}

	secret := "e2e-secret"
	srv := NewServer(secret, staging)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	srv.listener = ln
	go srv.acceptLoop()

	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	srcFile := filepath.Join(srcDir, "hello.txt")
	content := []byte("hello network drive")
	if err := os.WriteFile(srcFile, content, 0o644); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := Send(ln.Addr().String(), secret, []SendItem{{Path: srcFile}})
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("send: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for send")
	}

	current := staging.Current()
	if current == nil || len(current.Files) != 1 {
		t.Fatalf("expected staged file, got %+v", current)
	}
	data, err := os.ReadFile(current.Files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, data) {
		t.Fatal("content mismatch")
	}
}

func TestManifestJSON(t *testing.T) {
	m := Manifest{Files: []FileEntry{{Name: "x", Size: 1, RelativePath: "sub/x"}}}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("relative_path")) {
		t.Fatalf("unexpected json: %s", b)
	}
}

func TestUniqueDestPath(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(base, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := uniqueDestPath(dir, "file.txt")
	if got == base {
		t.Fatalf("expected unique path, got same: %s", got)
	}
}

func TestStagingPaste(t *testing.T) {
	dir := t.TempDir()
	staging, err := NewStaging(filepath.Join(dir, "staging"))
	if err != nil {
		t.Fatal(err)
	}
	transfer, err := staging.CreateTransfer(Manifest{Files: []FileEntry{{Name: "a.txt", Size: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(transfer.Dir, "a.txt")
	if err := os.WriteFile(src, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	transfer.Files = []string{src}

	destDir := filepath.Join(dir, "dest")
	pasted, err := transfer.PasteTo(destDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(pasted) != 1 {
		t.Fatalf("expected 1 pasted file, got %d", len(pasted))
	}
	data, err := os.ReadFile(pasted[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "abc" {
		t.Fatalf("unexpected content: %s", data)
	}
}
