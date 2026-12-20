package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyPulseDir(t *testing.T) {
	root := t.TempDir()
	oldDir := filepath.Join(root, "Pulse")
	newDir := filepath.Join(root, "Rim")
	if err := os.MkdirAll(oldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(newDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "settings.json"), []byte(`{"dock":"top"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "usage-cache.json"), []byte(`{"codex":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	migrateLegacyPulseDir(oldDir, newDir)

	gotSettings, err := os.ReadFile(filepath.Join(newDir, "settings.json"))
	if err != nil || string(gotSettings) != `{"dock":"top"}` {
		t.Fatalf("unexpected migrated settings: %q err=%v", string(gotSettings), err)
	}
	gotCache, err := os.ReadFile(filepath.Join(newDir, "usage-cache.json"))
	if err != nil || string(gotCache) != `{"codex":{}}` {
		t.Fatalf("unexpected migrated cache: %q err=%v", string(gotCache), err)
	}

	if err := os.WriteFile(filepath.Join(newDir, "settings.json"), []byte(`{"dock":"right"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	migrateLegacyPulseDir(oldDir, newDir)
	gotAfter, _ := os.ReadFile(filepath.Join(newDir, "settings.json"))
	if string(gotAfter) != `{"dock":"right"}` {
		t.Fatalf("migration overwrote existing settings: %q", string(gotAfter))
	}
}
