package mole

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/haigeek/MyMole/internal/platform"
)

// Mole 描述随应用发布的命令行工具。
type Mole struct {
	Path    string // mole 可执行文件路径
	Libexec string // mole 的 libexec 目录（含 lib/ 与 bin/）
	Version string // mole 版本号
	Harness string // 我们生成的辅助目录：去掉 main 调用的脚本 + lib 软链
	Err     error  // 内置资源不可用时的原因
}

var reVersion = regexp.MustCompile(`(?m)^VERSION="([0-9][a-zA-Z0-9._+-]*)"`)

// FindMole 定位应用包内内置的 Mole，避免用户 PATH 中的其他版本改变清理行为。
func FindMole() *Mole {
	resources, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return &Mole{Err: err}
	}
	// go run 使用未合并的项目资源目录，MyGo 构建会合并平台资源。
	if filepath.Base(resources) == "resources" {
		resources = filepath.Join(resources, runtime.GOOS+"-"+runtime.GOARCH)
	}
	return BundledMole(resources)
}

// BundledMole 从指定资源目录解析并准备内置 Mole 运行环境。
func BundledMole(resources string) *Mole {
	root := filepath.Join(resources, "mole-runtime")
	m := &Mole{Path: filepath.Join(root, "mole"), Libexec: filepath.Join(root, "libexec")}
	for _, name := range []string{"mole", "libexec/bin/status.sh", "libexec/bin/status-go", "libexec/bin/analyze.sh", "libexec/bin/analyze-go"} {
		info, err := os.Stat(filepath.Join(root, name))
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return &Mole{Err: fmt.Errorf("内置 Mole 组件不可用：%s", name)}
		}
	}
	data, err := os.ReadFile(m.Path)
	if err != nil {
		return &Mole{Err: err}
	}
	if match := reVersion.FindSubmatch(data); match != nil {
		m.Version = string(match[1])
	}
	if err := m.prepareHarness(); err != nil {
		return &Mole{Err: err}
	}
	return m
}

// prepareHarness 在应用数据目录中准备辅助脚本：
// 复制去掉末尾 main 调用的 clean.sh / uninstall.sh，并把 lib 目录软链过去，
// 这样我们可以 source 这些脚本，按需调用 mole 内部的清理与卸载函数。
func (m *Mole) prepareHarness() error {
	if m.Libexec == "" {
		return errors.New("无法定位 mole 的 libexec 目录")
	}
	version := m.Version
	if version == "" {
		version = "unknown"
	}
	// 与旧版本使用过的本机 Mole 辅助目录分开，避免复用旧链接。
	dir := filepath.Join(platform.AppSupportDir(), "harness-"+version+"-bundled")
	marker := filepath.Join(dir, ".source")
	if data, err := os.ReadFile(marker); err == nil && strings.TrimSpace(string(data)) == m.Libexec {
		if link, err := os.Readlink(filepath.Join(dir, "lib")); err == nil && link == filepath.Join(m.Libexec, "lib") {
			if _, err := os.Stat(filepath.Join(dir, "bin", "clean.sh")); err == nil {
				if _, err := os.Stat(filepath.Join(dir, "bin", "uninstall.sh")); err == nil {
					_, optSrcErr := os.Stat(filepath.Join(m.Libexec, "bin", "optimize.sh"))
					_, optDstErr := os.Stat(filepath.Join(dir, "bin", "optimize.sh"))
					if optSrcErr != nil || optDstErr == nil {
						m.Harness = dir
						return nil
					}
				}
			}
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		return err
	}
	if err := os.Symlink(filepath.Join(m.Libexec, "lib"), filepath.Join(dir, "lib")); err != nil {
		return err
	}
	for _, name := range []string{"clean.sh", "uninstall.sh"} {
		src, err := os.ReadFile(filepath.Join(m.Libexec, "bin", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "bin", name), []byte(StripMainCall(string(src))), 0o644); err != nil {
			return err
		}
	}
	// optimize.sh 为可选增强脚本（旧版本 mole 若缺失则回退 CLI）
	if src, err := os.ReadFile(filepath.Join(m.Libexec, "bin", "optimize.sh")); err == nil {
		_ = os.WriteFile(filepath.Join(dir, "bin", "optimize.sh"), []byte(StripMainCall(string(src))), 0o644)
	}
	if err := os.WriteFile(marker, []byte(m.Libexec), 0o644); err != nil {
		return err
	}
	m.Harness = dir
	return nil
}

// EnsureHarness 确保辅助脚本仍然存在（可能被用户手动清理或系统清理）。
func (m *Mole) EnsureHarness() error {
	if m.Libexec == "" {
		return errors.New("无法定位 mole 的 libexec 目录")
	}
	if m.Harness != "" {
		if _, err := os.Stat(filepath.Join(m.Harness, "bin", "clean.sh")); err == nil {
			if _, err := os.Stat(filepath.Join(m.Harness, "bin", "uninstall.sh")); err == nil {
				return nil
			}
		}
	}
	return m.prepareHarness()
}

// StripMainCall 去掉脚本末尾的 main "$@" 调用，使脚本可以被 source 而不执行主流程。
func StripMainCall(src string) string {
	lines := strings.Split(src, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == `main "$@"` {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// runCLI 执行 mole 可执行文件。
func (m *Mole) runCLI(ctx context.Context, log func(string), args ...string) (string, error) {
	if m.Err != nil && m.Path == "" {
		return "", m.Err
	}
	return platform.RunCommand(ctx, log, "", m.Path, args...)
}

// VersionText 返回用于展示的版本文本。
func (m *Mole) VersionText() string {
	if m == nil {
		return ""
	}
	if m.Version != "" {
		return "Mole " + m.Version
	}
	return "Mole"
}

// 路径和应用元数据都是字面量，不能让 Bash 展开其中的变量或命令。
func bashLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
