package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/knqyf263/pet/path"
)

// loadNewConfig loads a config file that does not exist yet, with dir as the
// default config directory.
func loadNewConfig(t *testing.T, dir string) Config {
	t.Helper()
	t.Setenv("PET_CONFIG_DIR", dir)

	configFile, err := path.NewAbsolutePath(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}

	var cfg Config
	if err := cfg.Load(configFile); err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	return cfg
}

func TestLoad_NewConfigKeepsExistingSnippetFile(t *testing.T) {
	dir := t.TempDir()
	snippetFile := filepath.Join(dir, "snippet.toml")
	want := "[[Snippets]]\n  Description = \"ping\"\n  command = \"ping 8.8.8.8\"\n"
	if err := os.WriteFile(snippetFile, []byte(want), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := loadNewConfig(t, dir)

	if cfg.General.SnippetFile != snippetFile {
		t.Errorf("SnippetFile = %q, want %q", cfg.General.SnippetFile, snippetFile)
	}
	got, err := os.ReadFile(snippetFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("snippet file = %q, want %q", got, want)
	}
}

func TestLoad_NewConfigCreatesMissingSnippetFile(t *testing.T) {
	dir := t.TempDir()

	cfg := loadNewConfig(t, dir)

	info, err := os.Stat(cfg.General.SnippetFile)
	if err != nil {
		t.Fatalf("snippet file was not created: %v", err)
	}
	if info.Size() != 0 {
		t.Errorf("snippet file size = %d, want 0", info.Size())
	}
}
