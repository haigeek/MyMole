package ui

import "testing"

func TestLastLogLine(t *testing.T) {
	lines := []string{"➤ App caches", "", "  → Chrome cache", "   ", "✓ done"}
	if got := LastLogLine(lines); got != "done" {
		t.Errorf("LastLogLine = %q", got)
	}
	if got := LastLogLine([]string{"➤ Developer tools"}); got != "Developer tools" {
		t.Errorf("LastLogLine = %q", got)
	}
}

func TestBuildTreemapTiles(t *testing.T) {
	var entries []TreemapEntry
	for i := 0; i < 8; i++ {
		entries = append(entries, TreemapEntry{Name: string(rune('A' + i)), Size: int64(8-i) * 1000, IsDir: true})
	}
	tiles := BuildTreemapTiles(36000, entries)
	if len(tiles) != 6 {
		t.Fatalf("tiles = %d, want 6", len(tiles))
	}
	if !tiles[5].IsOther || tiles[5].Count != 3 {
		t.Errorf("last tile = %+v", tiles[5])
	}
	if tiles[5].Size != 1000+2000+3000 {
		t.Errorf("other size = %d", tiles[5].Size)
	}
}

func TestAccentThemePresets(t *testing.T) {
	wantIDs := []string{"blue", "graphite", "cyan", "amber"}
	if len(AccentPresets) != len(wantIDs) {
		t.Fatalf("presets = %d, want %d", len(AccentPresets), len(wantIDs))
	}
	for i, id := range wantIDs {
		p := AccentPresetByID(id)
		if p.ID != id {
			t.Errorf("preset[%d] = %q, want %q", i, p.ID, id)
		}
		l, d := ThemePairFor(id)
		if l.Accent != p.LightAccent || d.Accent != p.DarkAccent {
			t.Errorf("ThemePairFor(%q) accent mismatch", id)
		}
	}
	if got := AccentPresetByID("violet").ID; got != "cyan" {
		t.Errorf("legacy violet preset = %q, want cyan", got)
	}
	if got := AccentPresetByID("unknown").ID; got != "blue" {
		t.Errorf("fallback preset = %q, want blue", got)
	}
	if HealthColor(68) != ColBrand || UsageColor(78) != ColBrand {
		t.Errorf("expected health/usage mid values to follow ColBrand")
	}
	if HealthColor(30) != ColBad || UsageColor(95) != ColBad {
		t.Errorf("expected critical health/usage values to use ColBad")
	}
}
