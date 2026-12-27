package platform

import (
	"context"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLineWriterCRAndTruncation(t *testing.T) {
	var got []string
	w := NewLineWriter(func(line string) { got = append(got, line) })
	// \r 进度行、ANSI 颜色、超长行
	long := ""
	for i := 0; i < 400; i++ {
		long += "x"
	}
	_, _ = w.Write([]byte("\x1b[32mhello\x1b[0m\rprogress 1\n" + long + "\r\n"))
	if len(got) != 3 {
		t.Fatalf("lines = %d (%v)", len(got), got)
	}
	if got[0] != "hello" || got[1] != "progress 1" {
		t.Errorf("lines[0..1] = %q", got[:2])
	}
	if r := []rune(got[2]); len(r) != maxLogLineRunes+1 || r[len(r)-1] != '…' {
		t.Errorf("long line not truncated: len=%d", len(r))
	}
}

func TestRunCommandDetachedSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := RunCommand(ctx, nil, "", "/bin/bash", "-c", "echo ok && (cat /dev/tty </dev/tty >/dev/null 2>&1 || echo no_tty)")
	if err != nil {
		t.Fatalf("RunCommand failed: %v (out=%q)", err, out)
	}
	if !strings.Contains(out, "ok") || !strings.Contains(out, "no_tty") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestWhitelistReadWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "whitelist")

	if err := SaveWhitelist(path, []string{"~/a/*", "", "# comment", "~/b/*", "~/a/*"}); err != nil {
		t.Fatalf("SaveWhitelist: %v", err)
	}
	items, err := LoadWhitelist(path)
	if err != nil {
		t.Fatalf("LoadWhitelist: %v", err)
	}
	if len(items) != 2 || items[0] != "~/a/*" || items[1] != "~/b/*" {
		t.Fatalf("items = %v", items)
	}
	if err := AddToWhitelist(path, "~/c/*"); err != nil {
		t.Fatalf("AddToWhitelist: %v", err)
	}
	if err := RemoveFromWhitelist(path, "~/a/*"); err != nil {
		t.Fatalf("RemoveFromWhitelist: %v", err)
	}
	items, err = LoadWhitelist(path)
	if err != nil {
		t.Fatalf("LoadWhitelist after edit: %v", err)
	}
	if len(items) != 2 || items[0] != "~/b/*" || items[1] != "~/c/*" {
		t.Fatalf("items after edit = %v", items)
	}
}

func TestStartupItemPlistParse(t *testing.T) {
	raw := []byte(`{"Label":"com.example.helper","ProgramArguments":["/usr/bin/true","--flag"],"RunAtLoad":true,"Disabled":false}`)
	it, ok := ParseStartupPlistJSON(raw, "/Users/demo/Library/LaunchAgents/com.example.helper.plist", "user", "LaunchAgent")
	if !ok {
		t.Fatal("ParseStartupPlistJSON returned false")
	}
	if it.Label != "com.example.helper" || !it.Enabled || !it.CanToggle || !it.RunAtLoad {
		t.Errorf("unexpected item: %+v", it)
	}
	if it.Program != "/usr/bin/true --flag" {
		t.Errorf("program = %q", it.Program)
	}
	disabled := ParseLaunchctlDisabled(`"com.example.helper" => disabled` + "\n" + `"com.other" => enabled`)
	if !disabled["com.example.helper"] || disabled["com.other"] {
		t.Errorf("unexpected disabled map: %+v", disabled)
	}
}

func TestMatchRunningAppForPath(t *testing.T) {
	procs := map[string]bool{
		"google chrome": true,
		"antigravity":   true,
		"goland":        true,
	}
	cases := []struct {
		path string
		want string
	}{
		{"/Users/demo/Library/Caches/Google/Chrome", "Google Chrome"},
		{"/Users/demo/Library/Caches/com.google.antigravity", "Antigravity"},
		{"/Users/demo/Library/Caches/JetBrains/GoLand2025.1", "JetBrains IDE"},
		{"/Users/demo/Library/Caches/Firefox", ""},
		{"/tmp/random-folder", ""},
	}
	for _, tc := range cases {
		if got := MatchRunningAppForPath(tc.path, procs); got != tc.want {
			t.Errorf("MatchRunningAppForPath(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestMeanTemperature(t *testing.T) {
	readings := map[string]float64{"a": 41, "b": 51, "c": -1, "d": math.NaN(), "e": math.Inf(1), "f": 130}
	if v := MeanTemperature([]string{"a", "b", "c", "d", "e", "f", "missing"}, func(k string) float64 { return readings[k] }); v != 46 {
		t.Fatalf("平均温度 %v", v)
	}
}
