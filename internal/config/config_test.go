package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndValidate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
listen_port: 9876
peer_host: "10.0.0.2"
shared_secret: "secret"
hotkeys:
  send: "ctrl+shift+c"
  paste: "ctrl+shift+v"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PeerHost != "10.0.0.2" || cfg.PeerPort != 9876 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestValidateMissingPeer(t *testing.T) {
	cfg := Default()
	cfg.SharedSecret = "x"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for missing peer_host")
	}
}
