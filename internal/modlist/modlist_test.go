package modlist

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Mordeak/cp77-modorder-gui/internal/conflict"
)

func TestWriteUsesCRLFAndPreservesOriginalBackup(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "modlist.txt")
	original := "old.archive\n"
	if err := os.WriteFile(dest, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	mods := []*conflict.ModInfo{{Name: "first.archive"}, {Name: "second.archive"}}
	if err := Write(dir, mods, ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if want := "first.archive\r\nsecond.archive\r\n"; string(data) != want {
		t.Fatalf("written bytes = %q, want %q", data, want)
	}
	backups, err := os.ReadDir(filepath.Join(dir, "modlist.old"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups = %v, error = %v", backups, err)
	}
	backup, err := os.ReadFile(filepath.Join(dir, "modlist.old", backups[0].Name()))
	if err != nil || string(backup) != original {
		t.Fatalf("backup bytes = %q, error = %v", backup, err)
	}
}

func TestNormalizeLineEndings(t *testing.T) {
	for _, input := range []string{
		"first.archive\nsecond.archive\n",
		"first.archive\r\nsecond.archive\r\n",
		"first.archive\r\nsecond.archive\n",
		"first.archive\nsecond.archive",
		"first.archive\rsecond.archive\r",
	} {
		want := "first.archive\r\nsecond.archive\r\n"
		if got := string(NormalizeLineEndings([]byte(input))); got != want {
			t.Errorf("normalize %q = %q, want %q", input, got, want)
		}
	}
	if got := NormalizeLineEndings(nil); len(got) != 0 {
		t.Fatalf("empty modlist must stay empty, got %q", got)
	}
}
