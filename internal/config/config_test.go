package config

import (
	"os"
	"path/filepath"
	"testing"
)

const minimalYAML = `
format:
  - ["go", "fmt", "./..."]
check:
  - ["go", "vet", "./..."]
`

func writeYAML(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "operatorrc.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDir_SetsAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, minimalYAML)

	cfg, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(cfg.Path) {
		t.Errorf("Path not absolute: %s", cfg.Path)
	}
	if filepath.Dir(cfg.Path) != dir {
		t.Errorf("Path dir = %s, want %s", filepath.Dir(cfg.Path), dir)
	}
}

func TestLoadDir_NotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := LoadDir(dir)
	if err == nil {
		t.Fatal("expected error for missing config")
	}
}

func TestLoad_SetsAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, minimalYAML)

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(cfg.Path) {
		t.Errorf("Path not absolute: %s", cfg.Path)
	}
}
