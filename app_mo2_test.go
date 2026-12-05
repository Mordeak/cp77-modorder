package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Mordeak/cp77-modorder-gui/internal/config"
)

func writeMO2TestArchive(t *testing.T, path string, hashes ...uint64) {
	t.Helper()
	data := make([]byte, 16+28+56*len(hashes))
	copy(data, "RDAR")
	binary.LittleEndian.PutUint64(data[8:16], 16)
	binary.LittleEndian.PutUint32(data[32:36], uint32(len(hashes)))
	for i, hash := range hashes {
		binary.LittleEndian.PutUint64(data[44+56*i:], hash)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(path, data, 0o644); err != nil { t.Fatal(err) }
}

func TestMO2ArchiveOutput(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(map[bool]string{false: "default output", true: "custom output"}[custom], func(t *testing.T) {
			root := t.TempDir()
			profileDir := filepath.Join(root, "profiles", "Default")
			if err := os.MkdirAll(profileDir, 0o755); err != nil { t.Fatal(err) }
			profile := "# MO2 profile\r\n+High priority folder\r\n-Disabled folder\r\n+Low priority folder\r\n"
			profilePath := filepath.Join(profileDir, "modlist.txt")
			if err := os.WriteFile(profilePath, []byte(profile), 0o644); err != nil { t.Fatal(err) }
			modPath := func(folder, name string) string { return filepath.Join(root, "mods", folder, "archive", "pc", "mod", name) }
			writeMO2TestArchive(t, modPath("High priority folder", "one.archive"), 1)
			writeMO2TestArchive(t, modPath("High priority folder", "two.archive"), 2)
			writeMO2TestArchive(t, modPath("Low priority folder", "one.archive"), 99)
			writeMO2TestArchive(t, modPath("Low priority folder", "three.archive"), 1)
			writeMO2TestArchive(t, modPath("Disabled folder", "disabled.archive"), 1)
			app := &App{cfg: &config.Config{Priorities: map[string]int{}}, cfgPath: filepath.Join(root, "config.json")}
			output := ""
			if custom { output = filepath.Join(root, "custom overwrite", "archive", "pc", "mod") }
			result, err := app.ScanMO2(root, "Default", output)
			if err != nil { t.Fatal(err) }
			if len(result.Rows) != 3 { t.Fatalf("rows = %d, want 3 individual active archives", len(result.Rows)) }
			if result.Rows[0].Name != "one.archive" || result.Rows[0].Mod.Wins != 1 {
				t.Fatalf("wrong priority winner or archive name: %+v", result.Rows[0])
			}
			for _, row := range result.Rows {
				if !strings.HasSuffix(row.Name, ".archive") { t.Fatalf("folder name leaked: %s", row.Name) }
			}
			wantOutput := output
			if wantOutput == "" { wantOutput = filepath.Join(root, "overwrite", "archive", "pc", "mod") }
			if app.modDir != wantOutput { t.Fatalf("output = %s, want %s", app.modDir, wantOutput) }
			if _, err := app.WriteModlist(); err != nil { t.Fatal(err) }
			dest := filepath.Join(wantOutput, "modlist.txt")
			data, err := os.ReadFile(dest)
			if err != nil { t.Fatal(err) }
			initial := []string{"one.archive", "two.archive", "three.archive"}
			if !slices.Equal(strings.Fields(string(data)), initial) { t.Fatalf("written order: %s", data) }
			if _, err := app.SetModlistOrder([]string{"three.archive", "one.archive", "two.archive"}); err != nil { t.Fatal(err) }
			if _, err := app.WriteModlist(); err != nil { t.Fatal(err) }
			backups, err := app.ListBackups()
			if err != nil || len(backups) != 1 { t.Fatalf("backups = %v, error %v", backups, err) }
			restored, err := app.RestoreBackup(backups[0])
			if err != nil { t.Fatal(err) }
			if restored.Rows[0].Name != "one.archive" || restored.Rows[0].Mod.Wins != 1 { t.Fatal("restore did not recompute the winning archive") }
			if _, err := app.ScanMO2(root, "Default", output); err != nil { t.Fatal(err) }
			preview, err := app.GetApplyPreview()
			if err != nil || !slices.Equal(preview.Names, initial) { t.Fatalf("rescan order: %+v, %v", preview, err) }
			unchanged, err := os.ReadFile(profilePath)
			if err != nil || string(unchanged) != profile { t.Fatal("MO2 profile was changed") }
			if _, err := os.Stat(filepath.Join(root, "mods", "modlist.txt")); !os.IsNotExist(err) { t.Fatal("modlist.txt must not be written directly in mods") }
			if _, err := app.ScanMO2(root, "Default", profileDir); err == nil { t.Fatal("profile directory must be rejected as output") }
		})
	}
}
