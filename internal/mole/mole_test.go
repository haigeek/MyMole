package mole

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/haigeek/MyMole/internal/platform"
)

func TestHumanSizeToKB(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		ok   bool
	}{
		{"12.27GB", 12.27 * 1024 * 1024, true},
		{"41.7 MB", 41.7 * 1024, true},
		{"818.4MB", 818.4 * 1024, true},
		{"604KB", 604, true},
		{"at least 148.5MB", 148.5 * 1024, true},
		{"2.03GB dry", 2.03 * 1024 * 1024, true},
		{"3 items", 0, false},
		{"would clean", 0, false},
	}
	for _, c := range cases {
		got, ok := HumanSizeToKB(c.in)
		if ok != c.ok || (ok && math.Abs(got-c.want) > 0.01) {
			t.Errorf("HumanSizeToKB(%q) = %v, %v; want %v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestFormatKB(t *testing.T) {
	if got := FormatKB(24.86 * 1024 * 1024); got != "24.86 GB" {
		t.Errorf("FormatKB = %q, want 24.86 GB", got)
	}
	if got := FormatKB(512); got != "512 KB" {
		t.Errorf("FormatKB = %q, want 512 KB", got)
	}
	if got := FormatKB(2.5 * 1024); got != "2.5 MB" {
		t.Errorf("FormatKB = %q, want 2.5 MB", got)
	}
	if got := FormatKB(0); got != "0 KB" {
		t.Errorf("FormatKB(0) = %q", got)
	}
}

const sampleCleanOutput = `Clean Your Mac

Dry Run Mode, Preview only, no deletions

System caches need sudo, run sudo -v && mo clean --dry-run for full preview

➤ User essentials
  → User app cache 223 items, 12.27GB dry
  → User app logs 36 items, 41.7MB dry
  → Trash · would empty, 5 items
@@MYMOLE_SECTION@@|user|12974592|259

➤ Browsers
  → Chrome cache, 2.03GB dry
  → Edge old versions, 1 dirs, 587.9MB dry
@@MYMOLE_SECTION@@|browsers|2654208|6

➤ Project artifacts
  → 16+ candidates, at least 630.6MB sampled from 3 items
@@MYMOLE_SECTION@@|project|0|0

@@MYMOLE_TOTAL@@|15628800|265
`

func TestParseCleanReport(t *testing.T) {
	at := time.Date(2026, 12, 26, 15, 21, 0, 0, time.Local)
	rep := ParseCleanReport(sampleCleanOutput, at)
	if rep == nil {
		t.Fatal("nil report")
	}
	if !rep.SystemSkipped {
		t.Error("SystemSkipped should be true")
	}
	if rep.TotalKB != 15628800 || rep.TotalFiles != 265 {
		t.Errorf("total = %v KB / %v files", rep.TotalKB, rep.TotalFiles)
	}
	if len(rep.Categories) != 2 {
		t.Fatalf("categories = %d, want 2", len(rep.Categories))
	}
	user := rep.Categories[0]
	if user.ID != "user" || user.Name != "用户缓存与日志" {
		t.Errorf("category[0] = %+v", user)
	}
	if user.KB != 12974592 || user.Files != 259 {
		t.Errorf("user kb/files = %v/%v", user.KB, user.Files)
	}
	if len(user.Items) != 3 {
		t.Fatalf("user items = %d, want 3", len(user.Items))
	}
	if user.Items[0].Label != "User app cache" || user.Items[0].Detail != "223 items" {
		t.Errorf("item[0] = %+v", user.Items[0])
	}
	if math.Abs(user.Items[0].SizeKB-12.27*1024*1024) > 0.01 {
		t.Errorf("item[0] size = %v", user.Items[0].SizeKB)
	}
	browsers := rep.Categories[1]
	if len(browsers.Items) != 2 {
		t.Fatalf("browser items = %d", len(browsers.Items))
	}
	if browsers.Items[1].Label != "Edge old versions" || browsers.Items[1].Detail != "1 dirs" {
		t.Errorf("edge item = %+v", browsers.Items[1])
	}
}

func TestParseOptimizeReport(t *testing.T) {
	out := `Optimize and Check
→ DRY RUN MODE, No files will be modified

⚙ System  4/24 GB RAM | 370/460 GB Disk | Uptime 32d

➤ DNS & Spotlight Check
  → DNS cache flushed
  → Spotlight index verified

➤ Dock Refresh
  → Dock refreshed

➤ Memory Optimization
  → Inactive memory released

======================================================================
Dry Run Complete, No Changes Made
Would apply 3 optimizations
`
	rep := ParseOptimizeReport(out, time.Now())
	if len(rep.Tasks) != 3 {
		t.Fatalf("tasks = %d, want 3", len(rep.Tasks))
	}
	if rep.Tasks[0].Name != "DNS & Spotlight Check" || len(rep.Tasks[0].Details) != 2 {
		t.Errorf("task[0] = %+v", rep.Tasks[0])
	}
	if rep.Count != 3 {
		t.Errorf("count = %d, want 3", rep.Count)
	}
	if rep.SystemSum != "4/24 GB RAM | 370/460 GB Disk | Uptime 32d" {
		t.Errorf("SystemSum = %q", rep.SystemSum)
	}
}

// 全部入口和脚本来自测试夹具，测试中仅允许读取模拟状态。
func TestBundledMoleOnly(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	resources := filepath.Join(dir, "My Mole.app", "Contents", "Resources")
	root := filepath.Join(resources, "mole-runtime")
	libexec := filepath.Join(root, "libexec")
	for _, sub := range []string{"bin", "lib/core"} {
		if err := os.MkdirAll(filepath.Join(libexec, sub), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"lib/core/common.sh", "bin/clean.sh", "bin/uninstall.sh", "bin/optimize.sh", "bin/status.sh", "bin/analyze.sh", "bin/analyze-go", "bin/status-go"} {
		if err := os.WriteFile(filepath.Join(libexec, name), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	const cli = `#!/bin/sh
VERSION="1.33.0"
[ "$*" = "status --json" ] || exit 1
echo '{"host":"bundled-test"}'
`
	entry := filepath.Join(root, "mole")
	if err := os.WriteFile(entry, []byte(cli), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOLE_BIN", entry)
	t.Setenv("PATH", root)
	if missing := BundledMole(dir); missing.Path != "" || missing.Err == nil {
		t.Fatal("内置版缺失时不得回退到 PATH 或 MOLE_BIN")
	}
	m := BundledMole(resources)
	if m.Err != nil || m.Version != "1.33.0" || m.Path != entry || m.Libexec != libexec {
		t.Fatalf("内置资源解析失败 %+v", m)
	}
	if link, err := os.Readlink(filepath.Join(m.Harness, "lib")); err != nil || link != filepath.Join(libexec, "lib") {
		t.Fatalf("辅助目录未指向内置资源 %q %v", link, err)
	}
	rep, err := m.Status(t.Context(), nil)
	if err != nil || rep.Host != "bundled-test" {
		t.Fatalf("读取模拟状态失败 %v", err)
	}
}

func TestStripMainCall(t *testing.T) {
	cases := map[string]string{
		"bare":     "#!/bin/bash\necho hi\nmain \"$@\"\n",
		"guarded":  "#!/bin/bash\nif [[ \"${BASH_SOURCE[0]}\" == \"$0\" ]]; then\n    main \"$@\"\nfi\n",
		"oneline":  "#!/bin/bash\n[[ \"${BASH_SOURCE[0]}\" != \"$0\" ]] || main \"$@\"\n",
		"comments": "#!/bin/bash\n# main \"$@\" sentinel\necho hi\nmain \"$@\"\n",
	}
	for name, src := range cases {
		got := StripMainCall(src)
		if strings.Contains(got, "main \"$@\"") && name != "comments" {
			t.Errorf("%s: main sentinel not stripped: %q", name, got)
		}
		// 必须能通过 bash -n 语法检查，且不会执行主流程
		cmd := exec.Command("/bin/bash", "-n")
		cmd.Stdin = strings.NewReader(got)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: bash -n failed: %v, out=%s, script=%q", name, err, out, got)
		}
		scriptPath := filepath.Join(t.TempDir(), name+".sh")
		if err := os.WriteFile(scriptPath, []byte(got), 0o600); err != nil {
			t.Fatalf("%s: write temp script failed: %v", name, err)
		}
		run := exec.Command("/bin/bash", "-c", `set -e; source "$1"; echo SOURCED_OK`, "_", scriptPath)
		out, err := run.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "SOURCED_OK") {
			t.Errorf("%s: source failed: %v, out=%s", name, err, out)
		}
	}
}

func TestEnsureHarnessRebuildsLegacyCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	libexec := filepath.Join(dir, "libexec")
	if err := os.MkdirAll(filepath.Join(libexec, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(libexec, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	cleanSrc := "#!/bin/bash\nif [[ \"${BASH_SOURCE[0]}\" == \"$0\" ]]; then\n    main \"$@\"\nfi\n"
	for _, name := range []string{"clean.sh", "uninstall.sh"} {
		if err := os.WriteFile(filepath.Join(libexec, "bin", name), []byte(cleanSrc), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	m := &Mole{Libexec: libexec, Version: "9.9.9"}
	if err := m.prepareHarness(); err != nil {
		t.Fatal(err)
	}
	// 模拟旧版本残留的损坏缓存与旧 marker
	marker := filepath.Join(m.Harness, ".source")
	if err := os.WriteFile(marker, []byte(libexec), 0o644); err != nil {
		t.Fatal(err)
	}
	broken := "if true; then\nfi\n"
	if err := os.WriteFile(filepath.Join(m.Harness, "bin", "clean.sh"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	m.Harness = ""
	if err := m.EnsureHarness(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(m.Harness, "bin", "clean.sh"))
	if err != nil || strings.Contains(string(got), "main \"$@\"") {
		t.Fatalf("legacy cache not rebuilt: %q err=%v", got, err)
	}
}

func TestCleanScriptGeneration(t *testing.T) {
	m := &Mole{Harness: "/tmp/harness"}
	script := m.CleanScript([]string{"appcache", "dev"}, true)
	for _, want := range []string{
		`source "/tmp/harness/bin/clean.sh"`,
		"DRY_RUN=true",
		"export MOLE_DRY_RUN=1",
		`__mymole_section "appcache" "App caches" clean_app_caches`,
		`__mymole_section "dev" "Developer tools" clean_developer_tools`,
	} {
		if !containsString(script, want) {
			t.Errorf("script missing %q\n%s", want, script)
		}
	}
	if containsString(script, "clean_browsers") {
		t.Error("script should not include unselected category")
	}
}

func TestUninstallScriptGeneration(t *testing.T) {
	m := &Mole{Harness: "/tmp/harness"}
	app := AppInfo{Name: "Demo", Path: "/Applications/Demo.app", BundleID: "com.example.demo", SizeKB: 2048}
	script := m.UninstallScript([]AppInfo{app}, false)
	for _, want := range []string{
		`__mymole_engine='/tmp/harness/bin/uninstall.sh'`,
		`source "$1"`,
		"export MOLE_DRY_RUN=0",
		`'0|/Applications/Demo.app|Demo|com.example.demo|2.0 MB|-|2048'`,
		`selected_apps=("$2")`,
	} {
		if !containsString(script, want) {
			t.Errorf("script missing %q\n%s", want, script)
		}
	}
}

func containsString(s, sub string) bool {
	return strings.Contains(s, sub)
}

func TestParseCleanReportDropsZeroKB(t *testing.T) {
	out := `➤ User essentials
  → User app cache 2 items, 0B dry
@@MYMOLE_SECTION@@|user|0|2
➤ Developer tools
  → npm cache directory, 49.2MB dry
@@MYMOLE_SECTION@@|dev|50380|1
@@MYMOLE_TOTAL@@|50380|3
`
	rep := ParseCleanReport(out, time.Now())
	if len(rep.Categories) != 1 || rep.Categories[0].ID != "dev" {
		t.Fatalf("categories = %+v", rep.Categories)
	}
}

func TestScanProjectArtifacts(t *testing.T) {
	root := t.TempDir()
	big := make([]byte, 1200*1024) // ~1.2 MB

	nm := filepath.Join(root, "webapp", "node_modules")
	if err := os.MkdirAll(nm, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nm, "bundle.js"), big, 0o644); err != nil {
		t.Fatal(err)
	}

	rsProj := filepath.Join(root, "rustapp")
	rsTarget := filepath.Join(rsProj, "target")
	if err := os.MkdirAll(rsTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(rsProj, "Cargo.toml"), []byte("[package]\nname='demo'\n"), 0o644)
	_ = os.WriteFile(filepath.Join(rsTarget, "bin"), big, 0o644)

	plainTarget := filepath.Join(root, "misc", "target")
	_ = os.MkdirAll(plainTarget, 0o755)
	_ = os.WriteFile(filepath.Join(plainTarget, "data"), big, 0o644)

	items, err := ScanProjectArtifacts(context.Background(), []string{root})
	if err != nil {
		t.Fatalf("ScanProjectArtifacts: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items (%+v), want 2", len(items), items)
	}
}

func TestScanInstallers(t *testing.T) {
	dir := t.TempDir()
	payload := make([]byte, 64*1024)
	_ = os.WriteFile(filepath.Join(dir, "App.dmg"), payload, 0o644)
	_ = os.WriteFile(filepath.Join(dir, "Setup.pkg"), payload, 0o644)
	_ = os.WriteFile(filepath.Join(dir, "notes.txt"), payload, 0o644)

	items, err := ScanInstallers(context.Background(), []string{dir})
	if err != nil {
		t.Fatalf("ScanInstallers: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d installers (%+v), want 2", len(items), items)
	}
}

func TestParseOptimizeHealthJSONAndScript(t *testing.T) {
	raw := `{
  "memory_used_gb": 10.5,
  "memory_total_gb": 24,
  "disk_used_gb": 200,
  "disk_total_gb": 512,
  "uptime_days": 5,
  "optimizations": [
    {"category": "system", "name": "Dock Refresh", "description": "Fix icons", "action": "dock_refresh", "safe": true},
    {"category": "system", "name": "Font Cache Rebuild", "description": "Rebuild fonts", "action": "font_cache_rebuild", "safe": true}
  ]
}`
	rep, ok := ParseOptimizeHealthJSON(raw, time.Now())
	if !ok || !rep.Structured || len(rep.Tasks) != 2 {
		t.Fatalf("unexpected report: ok=%v rep=%+v", ok, rep)
	}
	if rep.Tasks[0].Action != "dock_refresh" {
		t.Errorf("action = %q", rep.Tasks[0].Action)
	}
	m := &Mole{Harness: "/tmp/h"}
	script := m.OptimizeActionsScript([]string{"dock_refresh"})
	if !strings.Contains(script, `execute_optimization "dock_refresh"`) || strings.Contains(script, "font_cache_rebuild") {
		t.Errorf("unexpected optimize script:\n%s", script)
	}
}

func TestCleanScriptBlocksSudoWhenNonElevated(t *testing.T) {
	m := &Mole{Harness: "/tmp/h"}
	for _, tc := range []struct {
		name          string
		dry           bool
		includeSystem bool
		wantBlock     bool
	}{
		{"dry", true, false, true},
		{"non-elevated run", false, false, true},
		{"elevated run", false, true, false},
	} {
		script := m.CleanScriptWithSystem([]string{"appcache"}, tc.dry, tc.includeSystem)
		hasNoAuth := strings.Contains(script, "export MOLE_TEST_NO_AUTH=1")
		hasSudoStub := strings.Contains(script, "sudo() { return 1; }")
		if hasNoAuth != tc.wantBlock || hasSudoStub != tc.wantBlock {
			t.Errorf("%s: hasNoAuth=%v hasSudoStub=%v, want %v", tc.name, hasNoAuth, hasSudoStub, tc.wantBlock)
		}
	}
}

func TestParseCleanPathLineAndReport(t *testing.T) {
	home, _ := os.UserHomeDir()
	raw := strings.Join([]string{
		"@@MYMOLE_PATH@@|user|~/Library/Caches  # 11.8GB, 226 items",
		"@@MYMOLE_PATH@@|user|~/Library/Logs/app.log  # 42.5MB",
		"@@MYMOLE_PATH@@|user|~/Library/Caches  # 12.0GB, 230 items",
		"→ User app cache 226 items, 11.8GB dry",
		"@@MYMOLE_SECTION@@|user|12625344|231",
		"@@MYMOLE_TOTAL@@|12625344|231",
	}, "\n")
	rep := ParseCleanReport(raw, time.Now())
	if rep == nil || len(rep.Categories) != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}
	paths := rep.Categories[0].Paths
	if len(paths) != 2 {
		t.Fatalf("got %d paths (%+v), want 2", len(paths), paths)
	}
	wantFirst := filepath.Join(home, "Library", "Caches")
	if paths[0].Path != wantFirst || paths[0].ItemCount != 230 || !paths[0].IsDir {
		t.Errorf("paths[0] = %+v, want Path=%q ItemCount=230 IsDir=true", paths[0], wantFirst)
	}
	if paths[0].SizeKB < paths[1].SizeKB {
		t.Errorf("paths not sorted descending by size: %+v", paths)
	}
	if !strings.HasSuffix(paths[1].Path, filepath.Join("Library", "Logs", "app.log")) {
		t.Errorf("paths[1].Path = %q", paths[1].Path)
	}
}

func TestParseCleanReportLedgerAndCircleIcon(t *testing.T) {
	home, _ := os.UserHomeDir()
	raw := strings.Join([]string{
		"@@MYMOLE_PATH@@|appcache|" + filepath.Join(home, "/Library/Caches/Demo") + "  # 2048KB, 5 items",
		"○ Demo cache · 5 items, 2.0MB dry",
		"@@MYMOLE_SECTION@@|appcache|2048|5",
		"@@MYMOLE_TOTAL@@|2048|5",
	}, "\n")
	rep := ParseCleanReport(raw, time.Now())
	if rep == nil || len(rep.Categories) != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}
	cat := rep.Categories[0]
	if len(cat.Items) != 1 || cat.Items[0].Label != "Demo cache" || cat.Items[0].Detail != "5 items" || cat.Items[0].SizeKB != 2048 {
		t.Errorf("items = %+v", cat.Items)
	}
	if len(cat.Paths) != 1 || cat.Paths[0].SizeKB != 2048 || cat.Paths[0].ItemCount != 5 {
		t.Errorf("paths = %+v", cat.Paths)
	}
}

func TestUninstallScriptNonInteractiveAndPipeSafe(t *testing.T) {
	m := &Mole{Harness: "/tmp/h"}
	apps := []AppInfo{{Name: "Demo", Path: "/Applications/Demo.app", BundleID: "com.demo.app", SizeKB: 1024}}
	script := m.UninstallScriptMode(apps, false, false)
	for _, want := range []string{
		"export MOLE_TEST_NO_AUTH=1",
		"sudo() { return 1; }",
		`/bin/bash -c '`,
		`"$entry" </dev/null >"$__mymole_uout" 2>&1 || rc=$?`,
		`/bin/cat "$__mymole_uout"`} {
		if !strings.Contains(script, want) {
			t.Errorf("non-elevated uninstall script missing %q:\n%s", want, script)
		}
	}
	elevated := m.UninstallScriptMode(apps, false, true)
	if strings.Contains(elevated, "sudo() { return 1; }") {
		t.Errorf("elevated uninstall script should not stub sudo:\n%s", elevated)
	}
}

func TestListCleanPathChildren(t *testing.T) {
	root := t.TempDir()
	bigDir := filepath.Join(root, "big")
	smallDir := filepath.Join(root, "small")
	_ = os.MkdirAll(bigDir, 0o755)
	_ = os.MkdirAll(smallDir, 0o755)
	_ = os.WriteFile(filepath.Join(bigDir, "a.bin"), make([]byte, 256*1024), 0o644)
	_ = os.WriteFile(filepath.Join(smallDir, "b.bin"), make([]byte, 16*1024), 0o644)
	_ = os.WriteFile(filepath.Join(root, "mid.dat"), make([]byte, 96*1024), 0o644)

	entries, total, err := ListCleanPathChildren(context.Background(), root, 10)
	if err != nil {
		t.Fatalf("ListCleanPathChildren: %v", err)
	}
	if total != 3 || len(entries) != 3 {
		t.Fatalf("total=%d len=%d entries=%+v", total, len(entries), entries)
	}
	if filepath.Base(entries[0].Path) != "big" || !entries[0].IsDir {
		t.Errorf("entries[0] = %+v, want big dir", entries[0])
	}
	if filepath.Base(entries[1].Path) != "mid.dat" || entries[1].IsDir {
		t.Errorf("entries[1] = %+v, want mid.dat file", entries[1])
	}
	if filepath.Base(entries[2].Path) != "small" || !entries[2].IsDir {
		t.Errorf("entries[2] = %+v, want small dir", entries[2])
	}
}

func TestCleanScriptWithExcludes(t *testing.T) {
	m := &Mole{Harness: "/tmp/h"}
	home, _ := os.UserHomeDir()
	script := m.CleanScriptWithExcludes([]string{"user"}, false, false, []string{
		"~/Library/Caches/JetBrains",
		"/tmp/foo/",
		"/tmp/foo",
	})
	want1 := fmt.Sprintf("WHITELIST_PATTERNS+=(%q)", filepath.Join(home, "Library", "Caches", "JetBrains"))
	want2 := `WHITELIST_PATTERNS+=("/tmp/foo")`
	if !strings.Contains(script, want1) || !strings.Contains(script, want2) {
		t.Errorf("script missing excludes:\n%s", script)
	}
	if strings.Count(script, want2) != 1 {
		t.Errorf("expected deduplicated exclude %q, got:\n%s", want2, script)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := platform.RunCommand(ctx, nil, script, "/bin/bash", "-n"); err != nil {
		t.Fatalf("bash -n failed: %v (out=%q)", err, out)
	}
}

func TestScanAIArtifactsCodexPiAGY(t *testing.T) {
	home := t.TempDir()
	now := time.Now()
	day10 := now.Add(-10 * 24 * time.Hour)
	day20 := now.Add(-20 * 24 * time.Hour)
	writeSized := func(rel string, sizeKB int, mtime time.Time) {
		p := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, make([]byte, sizeKB*1024), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, mtime, mtime)
		_ = os.Chtimes(filepath.Dir(p), mtime, mtime)
	}

	writeSized(".codex/log/run.log", 80, now)
	writeSized(".codex/worktrees/old-wt/tmp.bin", 300, day10)
	writeSized(".codex/sessions/2025-01/rollout.jsonl", 80, day20)
	writeSized(".codex/config.toml", 80, day20)
	writeSized(".codex/auth.json", 80, day20)
	writeSized(".codex/skills/demo/SKILL.md", 80, day20)

	writeSized(".pi/agent/logs/pi.log", 80, now)
	writeSized(".pi/agent/sessions/--Users-me-dev-demo--/s1.jsonl", 80, day20)
	writeSized(".pi/agent/settings.json", 80, day20)
	writeSized(".pi/agent/models.json", 80, day20)
	writeSized(".pi/agent/prompts/p.md", 80, day20)

	writeSized("Library/Caches/com.google.antigravity/cache.bin", 80, now)
	writeSized(".gemini/antigravity-cli/brain/old-conv-1234/transcript.jsonl", 300, day20)
	writeSized(".gemini/antigravity-cli/brain/mid-conv-5678/scratch/tmp.dat", 80, day10)
	writeSized(".gemini/antigravity-cli/brain/old-conv-1234/scratch/dup.dat", 80, day20)
	_ = os.Chtimes(filepath.Join(home, ".gemini/antigravity-cli/brain/old-conv-1234"), day20, day20)
	writeSized(".gemini/config/skills/s/SKILL.md", 80, day20)

	items, err := ScanAIArtifacts(context.Background(), home)
	if err != nil {
		t.Fatalf("ScanAIArtifacts: %v", err)
	}
	byName := map[string]ScanCandidate{}
	for _, it := range items {
		if isProtectedAIPath(it.Path) {
			t.Errorf("protected path leaked into scan results: %s", it.Path)
		}
		if strings.Contains(it.Name, "old-conv") && strings.Contains(it.Name, "草稿") {
			t.Errorf("should not double-count scratch inside >14d old conversation: %+v", it)
		}
		byName[it.Name] = it
	}
	want := []struct {
		name string
		tool string
		risk string
		pick bool
	}{
		{"Codex 运行日志", "Codex", "safe", true},
		{"Codex 残留 Worktree：old-wt", "Codex", "review", false},
		{"Codex 旧会话：2025-01", "Codex", "review", false},
		{"Pi 运行日志", "Pi", "safe", true},
		{"Pi 旧会话：dev/demo", "Pi", "review", false},
		{"AGY 应用缓存", "Antigravity (AGY)", "safe", true},
		{"AGY 旧会话：old-conv", "Antigravity (AGY)", "review", false},
		{"AGY 临时草稿：mid-conv", "Antigravity (AGY)", "safe", true},
	}
	for _, tc := range want {
		got, ok := byName[tc.name]
		if !ok {
			t.Errorf("missing expected candidate %q (got keys: %+v)", tc.name, items)
			continue
		}
		if got.Tool != tc.tool || got.RiskLevel != tc.risk || got.DefaultPick != tc.pick {
			t.Errorf("%q = {tool:%q risk:%q pick:%v}, want {%q %q %v}", tc.name, got.Tool, got.RiskLevel, got.DefaultPick, tc.tool, tc.risk, tc.pick)
		}
	}
}

func TestDescribeCleanPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path      string
		wantTitle string
		wantHint  bool
	}{
		{filepath.Join(home, "Library/Caches"), "用户应用缓存", true},
		{filepath.Join(home, "Library/Caches/JetBrains"), "JetBrains IDE 缓存", true},
		{filepath.Join(home, "Library/Caches/Yarn"), "Yarn 依赖包缓存", true},
		{filepath.Join(home, "Library/Caches/go-build"), "Go 构建缓存", true},
		{filepath.Join(home, "Library/Caches/@deepseek-aidsh-desktop-updater"), "更新安装包残留", true},
		{filepath.Join(home, "Library/Caches/com.todesktop.230313mzl4w4u92.ShipIt"), "更新安装包残留", true},
		{filepath.Join(home, "Library/Caches/com.google.antigravity"), "Antigravity (AGY) 缓存", true},
		{filepath.Join(home, "Library/Caches/Google/Chrome"), "Chrome 浏览器缓存", true},
		{"/tmp/unknown-xyz-123", "", false},
	}
	for _, tc := range cases {
		title, hint := DescribeCleanPath(tc.path)
		if title != tc.wantTitle {
			t.Errorf("DescribeCleanPath(%q) title = %q, want %q", tc.path, title, tc.wantTitle)
		}
		if (hint != "") != tc.wantHint {
			t.Errorf("DescribeCleanPath(%q) hint = %q, wantHint=%v", tc.path, hint, tc.wantHint)
		}
	}
}

func TestEstimateAppleStorageCNY(t *testing.T) {
	if got := EstimateAppleStorageCNY(50 * 1024); got != 0 {
		t.Errorf("expected 0 for 50MB, got %d", got)
	}
	if got := EstimateAppleStorageCNY(10 * 1024 * 1024); got <= 0 {
		t.Errorf("expected positive CNY for 10GB, got %d", got)
	}
	if got := EstimateAppleStorageCNY(256 * 1024 * 1024); got != 1500 {
		t.Errorf("expected 1500 for 256GB, got %d", got)
	}
}

func TestHealthScoreFactors(t *testing.T) {
	healthy := &StatusReport{
		Disks:         []StatusDisk{{UsedPercent: 45}},
		Memory:        StatusMemory{UsedPercent: 52},
		CPU:           StatusCPU{Usage: 18},
		UptimeSeconds: 2 * 86400,
		Thermal:       StatusThermal{CPUTemp: 48},
		Batteries:     []StatusBattery{{Health: "Normal", CycleCount: 120}},
	}
	if got := HealthScoreFactors(healthy); len(got) != 0 {
		t.Errorf("expected no factors for healthy report, got %+v", got)
	}

	warn := &StatusReport{
		Disks:         []StatusDisk{{UsedPercent: 93}},
		Memory:        StatusMemory{UsedPercent: 88},
		UptimeSeconds: 32 * 86400,
	}
	got := HealthScoreFactors(warn)
	if len(got) != 3 {
		t.Fatalf("expected 3 factors, got %+v", got)
	}
	if !got[0].Severe || !strings.Contains(got[0].Label, "磁盘空间紧张") {
		t.Errorf("unexpected first factor: %+v", got[0])
	}
	if !strings.Contains(got[1].Label, "内存压力偏高") {
		t.Errorf("unexpected second factor: %+v", got[1])
	}
	if !got[2].Severe || !strings.Contains(got[2].Label, "32 天") {
		t.Errorf("unexpected third factor: %+v", got[2])
	}
}
