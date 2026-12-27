package app

import (
	"strings"
	"testing"
	"time"

	"github.com/haigeek/MyMole/internal/mole"
)

func TestCurrentCleanStep(t *testing.T) {
	lines := []string{"➤ User essentials", "→ User app cache", "➤ Developer tools", "→ npm cache", "✓ npm cache, 13.29GB"}
	name, detail := currentCleanStep(lines)
	if name != "开发工具缓存" {
		t.Errorf("name = %q, want 开发工具缓存", name)
	}
	if detail != "npm cache, 13.29GB" {
		t.Errorf("detail = %q", detail)
	}
}

func TestCurrentOptimizeStep(t *testing.T) {
	lines := []string{"➤ DNS & Spotlight Check", "→ DNS cache flushed", "➤ Dock Refresh", "→ Dock refreshed"}
	name, detail := currentOptimizeStep(lines)
	if name != "Dock 刷新" {
		t.Errorf("name = %q, want Dock 刷新", name)
	}
	if detail != "Dock refreshed" {
		t.Errorf("detail = %q", detail)
	}
}

func TestBuildCleanChecklist(t *testing.T) {
	a := newTestApp()
	a.applyCleanReport(&mole.CleanReport{
		ScannedAt: time.Now(),
		TotalKB:   3 * 1024 * 1024,
		Categories: []mole.CleanCategory{
			{
				ID: "appcache", Name: "应用缓存", KB: 3 * 1024 * 1024,
				Paths: []mole.CleanPathEntry{
					{Path: "/tmp/cache/JetBrains", SizeKB: 2 * 1024 * 1024, IsDir: true},
					{Path: "/tmp/cache/Yarn", SizeKB: 1 * 1024 * 1024, IsDir: true},
				},
			},
		},
	})
	a.whitelistItems.Set([]string{})
	a.clean.tab.Set("junk")
	text, n := a.buildCleanChecklist()
	if n != 2 || !strings.Contains(text, "JetBrains IDE 缓存") || !strings.Contains(text, "Yarn 依赖包缓存") {
		t.Errorf("unexpected junk checklist: n=%d\n%s", n, text)
	}

	a.applyCandidates(a.clean.aiItems, a.clean.aiSelected, []mole.ScanCandidate{
		{Path: "/tmp/codex/log", Name: "Codex 运行日志", Tool: "Codex", RiskLevel: "safe", SizeKB: 512, DefaultPick: true},
		{Path: "/tmp/codex/wt", Name: "Codex 残留 Worktree", Tool: "Codex", RiskLevel: "review", SizeKB: 1024, DefaultPick: false},
	})
	a.clean.tab.Set("ai")
	aiText, aiN := a.buildCleanChecklist()
	if aiN != 1 || !strings.Contains(aiText, "Codex 运行日志") || strings.Contains(aiText, "Worktree") {
		t.Errorf("unexpected AI checklist: n=%d\n%s", aiN, aiText)
	}
}
