package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Hotkeys struct {
	Send  string `yaml:"send"`
	Paste string `yaml:"paste"`
}

type Config struct {
	ListenPort   int     `yaml:"listen_port"`
	PeerHost     string  `yaml:"peer_host"`
	PeerPort     int     `yaml:"peer_port"`
	SharedSecret string  `yaml:"shared_secret"`
	StagingDir   string  `yaml:"staging_dir"`
	Hotkeys      Hotkeys `yaml:"hotkeys"`
}

func Default() Config {
	return Config{
		ListenPort: 9876,
		PeerPort:   9876,
		Hotkeys: Hotkeys{
			Send:  "ctrl+shift+c",
			Paste: "ctrl+shift+v",
		},
	}
}

func Load(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.ListenPort <= 0 || c.ListenPort > 65535 {
		return fmt.Errorf("invalid listen_port: %d", c.ListenPort)
	}
	if c.PeerHost == "" {
		return fmt.Errorf("peer_host is required")
	}
	if c.PeerPort <= 0 {
		c.PeerPort = c.ListenPort
	}
	if c.SharedSecret == "" {
		return fmt.Errorf("shared_secret is required")
	}
	c.SharedSecret = strings.TrimSpace(c.SharedSecret)
	c.PeerHost = strings.TrimSpace(c.PeerHost)
	if c.Hotkeys.Send == "" {
		c.Hotkeys.Send = "ctrl+shift+c"
	}
	if c.Hotkeys.Paste == "" {
		c.Hotkeys.Paste = "ctrl+shift+v"
	}
	return nil
}

func (c *Config) ResolveStagingDir() (string, error) {
	if c.StagingDir != "" {
		return c.StagingDir, nil
	}
	dir := filepath.Join(os.TempDir(), "filenet-staging")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create staging dir: %w", err)
	}
	return dir, nil
}

func (c *Config) PeerAddress() string {
	return fmt.Sprintf("%s:%d", c.PeerHost, c.PeerPort)
}
