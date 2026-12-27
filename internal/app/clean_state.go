package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

var cleanSubTabs = []kit.SubTabItem{
	{ID: "junk", Label: "系统垃圾", Icon: kit.IcoBroom},
	{ID: "purge", Label: "项目产物", Icon: kit.IcoHammer},
	{ID: "installer", Label: "旧安装包", Icon: kit.IcoArchive},
	{ID: "ai", Label: "AI 工具", Icon: kit.IcoCpuBot},
}

// ---------------------------------------------------------------------------
// 系统垃圾扫描与执行
// ---------------------------------------------------------------------------

// ensureCleanScan 在需要时异步执行清理扫描（dry-run）。
func (a *app) ensureCleanScan(c *ui.Context, force bool) {
	if a.offline || a.mole.Libexec == "" {
		return
	}
	if a.clean.scanJob.IsRunning() {
		return
	}
	if !force && a.clean.report.Peek() != nil {
		return
	}
	kit.StartJob(c, a.clean.scanJob,
		func(ctx context.Context, log func(string)) (*mole.CleanReport, error) {
			rep, err := a.mole.CleanDryRun(ctx, func(line string) {
				if strings.Contains(line, "@@MYMOLE_") {
					return
				}
				log(line)
			})
			// 用户停止扫描后保留之前的报告，不展示中断产生的部分结果。
			if ctx.Err() != nil {
				return nil, nil
			}
			return rep, err
		},
		func(rep *mole.CleanReport, err error) {
			if err != nil {
				a.clean.scanJob.Err.Set(err.Error())
				return
			}
			if rep != nil {
				a.clean.detailsOpen.Set(false)
				a.applyCleanReport(rep)
				a.refreshCleanEnv(c)
			}
		},
	)
}

// refreshCleanEnv 异步刷新磁盘可用空间与运行中进程快照。
func (a *app) refreshCleanEnv(c *ui.Context) {
	if a.offline {
		return
	}
	go func() {
		free, err := platform.DiskFreeBytes("/")
		procs := platform.RunningProcessNames()
		c.Post(func() {
			if err == nil {
				a.clean.diskFreeBytes.Set(free)
			}
			if procs != nil {
				a.clean.runningProcs.Set(procs)
			}
		})
	}()
}

// postCleanFreeHint 响应式返回“清理后磁盘可用 XX”提示（无数据时返回空字符串）。
func (a *app) postCleanFreeHint(selectedKB float64) string {
	free := a.clean.diskFreeBytes.Get()
	if free == 0 {
		if rep := a.status.data.Get(); rep != nil && len(rep.Disks) > 0 && rep.Disks[0].Total > rep.Disks[0].Used {
			free = uint64(rep.Disks[0].Total - rep.Disks[0].Used)
		}
	}
	if free == 0 {
		return ""
	}
	return "清理后磁盘可用 " + mole.FormatBytes(float64(free)+selectedKB*1024)
}

// selectAllClean 勾选全部有可清理内容的分类与非白名单路径。
func (a *app) selectAllClean() {
	rep := a.clean.report.Peek()
	if rep == nil {
		return
	}
	for _, cat := range rep.Categories {
		if sig := a.clean.selected[cat.ID]; sig != nil {
			sig.Set(cat.KB > 0)
		}
		for _, entry := range cat.Paths {
			a.cleanPathIncludedSig(entry.Path).Set(!a.isWhitelistedPathPeek(entry.Path))
			if ks := a.clean.pathChildren[entry.Path]; ks != nil {
				for _, ch := range ks.Peek() {
					a.cleanPathIncludedSig(ch.Path).Set(!a.isWhitelistedPathPeek(ch.Path))
				}
			}
		}
	}
}

// selectNoneClean 取消勾选全部分类。
func (a *app) selectNoneClean() {
	rep := a.clean.report.Peek()
	if rep == nil {
		return
	}
	for _, cat := range rep.Categories {
		if sig := a.clean.selected[cat.ID]; sig != nil {
			sig.Set(false)
		}
	}
}

// selectRecommendedClean 恢复推荐选择：勾选可清理分类并自动跳过白名单路径。
func (a *app) selectRecommendedClean() {
	a.selectAllClean()
}

// applyCleanReport 在主线程接收扫描结果，并为每个分类建立选择信号（重新扫描时保留已有选择）。
func (a *app) applyCleanReport(rep *mole.CleanReport) {
	a.clean.showAllPaths = map[string]*ui.Signal[bool]{}
	a.clean.pathExpanded = map[string]*ui.Signal[bool]{}
	a.clean.pathChildren = map[string]*ui.Signal[[]mole.CleanPathEntry]{}
	a.clean.pathLoading = map[string]*ui.Signal[bool]{}
	a.clean.pathIncluded = map[string]*ui.Signal[bool]{}
	a.clean.pathShowAllChildren = map[string]*ui.Signal[bool]{}
	for _, cat := range rep.Categories {
		if _, ok := a.clean.selected[cat.ID]; !ok {
			a.clean.selected[cat.ID] = ui.NewSignal(true)
		}
		if _, ok := a.clean.expanded[cat.ID]; !ok {
			a.clean.expanded[cat.ID] = ui.NewSignal(false)
		}
	}
	a.clean.report.Set(rep)
}

func (a *app) ensureWhitelistLoaded() {
	if a.offline || a.whitelistItems.Peek() != nil {
		return
	}
	items, err := platform.LoadWhitelist(platform.WhitelistPath())
	if err != nil {
		a.whitelistItems.Set([]string{})
		return
	}
	a.whitelistItems.Set(items)
}

// isWhitelistedPath 检查某路径（或其父目录）是否已在永久白名单中（使用 Get 供绑定跟踪）。
func (a *app) isWhitelistedPath(absPath string) bool {
	normAbs := strings.TrimRight(absPath, "/")
	for _, raw := range a.whitelistItems.Get() {
		pat := strings.TrimRight(mole.ExpandHomePath(strings.TrimSpace(raw)), "/")
		if pat == "" {
			continue
		}
		if normAbs == pat || strings.HasPrefix(normAbs, pat+"/") {
			return true
		}
	}
	return false
}

func (a *app) isWhitelistedPathPeek(absPath string) bool {
	normAbs := strings.TrimRight(absPath, "/")
	for _, raw := range a.whitelistItems.Peek() {
		pat := strings.TrimRight(mole.ExpandHomePath(strings.TrimSpace(raw)), "/")
		if pat == "" {
			continue
		}
		if normAbs == pat || strings.HasPrefix(normAbs, pat+"/") {
			return true
		}
	}
	return false
}

func (a *app) cleanPathIncludedSig(path string) *ui.Signal[bool] {
	if a.clean.pathIncluded == nil {
		a.clean.pathIncluded = map[string]*ui.Signal[bool]{}
	}
	sig := a.clean.pathIncluded[path]
	if sig == nil {
		sig = ui.NewSignal(!a.isWhitelistedPathPeek(path))
		a.clean.pathIncluded[path] = sig
	}
	return sig
}

// setCleanPathIncluded 更新某条具体路径（及其已加载子项/父级）的本次清理勾选状态。
func (a *app) setCleanPathIncluded(catID, path string, val bool) {
	sig := a.cleanPathIncludedSig(path)
	sig.Set(val)
	if kidsSig := a.clean.pathChildren[path]; kidsSig != nil {
		for _, ch := range kidsSig.Peek() {
			if a.isWhitelistedPathPeek(ch.Path) {
				a.cleanPathIncludedSig(ch.Path).Set(false)
				continue
			}
			a.cleanPathIncludedSig(ch.Path).Set(val)
		}
	}
	if val {
		if catSig := a.clean.selected[catID]; catSig != nil && !catSig.Peek() {
			catSig.Set(true)
		}
		// 若该路径是某个已加载目录的子项，确保父目录不再处于整体排除状态
		norm := strings.TrimRight(path, "/")
		for parentDir, kidsSig := range a.clean.pathChildren {
			pNorm := strings.TrimRight(parentDir, "/")
			if pNorm != "" && strings.HasPrefix(norm, pNorm+"/") {
				for _, ch := range kidsSig.Peek() {
					if ch.Path == path {
						a.cleanPathIncludedSig(parentDir).Set(true)
						break
					}
				}
			}
		}
	}
}

// setCleanDirAllChildren 一键全选或全不选某个目录下的全部已加载子项。
func (a *app) setCleanDirAllChildren(catID, dir string, val bool) {
	a.cleanPathIncludedSig(dir).Set(val && !a.isWhitelistedPathPeek(dir))
	if kidsSig := a.clean.pathChildren[dir]; kidsSig != nil {
		for _, ch := range kidsSig.Peek() {
			if val && a.isWhitelistedPathPeek(ch.Path) {
				a.cleanPathIncludedSig(ch.Path).Set(false)
				continue
			}
			a.cleanPathIncludedSig(ch.Path).Set(val)
		}
	}
	if val {
		if catSig := a.clean.selected[catID]; catSig != nil && !catSig.Peek() {
			catSig.Set(true)
		}
	}
}

// excludedCleanPaths 收集当前选中分类中被用户取消勾选的具体路径（供执行清理与确认框使用）。
func (a *app) excludedCleanPaths() []string {
	rep := a.clean.report.Peek()
	if rep == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		p = strings.TrimRight(strings.TrimSpace(p), "/")
		if p == "" || p == "/" || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	for _, cat := range rep.Categories {
		catSig := a.clean.selected[cat.ID]
		if catSig == nil || !catSig.Peek() || cat.KB <= 0 {
			continue
		}
		for _, entry := range cat.Paths {
			var kids []mole.CleanPathEntry
			if ks := a.clean.pathChildren[entry.Path]; ks != nil {
				kids = ks.Peek()
			}
			if len(kids) > 0 {
				var unchecked []string
				for _, ch := range kids {
					if sig := a.clean.pathIncluded[ch.Path]; sig != nil && !sig.Peek() {
						unchecked = append(unchecked, ch.Path)
					}
				}
				entryOff := false
				if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Peek() {
					entryOff = true
				}
				if len(unchecked) == len(kids) && entryOff {
					add(entry.Path)
				} else {
					for _, p := range unchecked {
						add(p)
					}
				}
				continue
			}
			if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Peek() {
				add(entry.Path)
			}
		}
	}
	sort.Strings(out)
	return out
}

// excludedCleanPathCount 响应式返回当前选中分类中被排除的路径条数（供底部文案使用）。
func (a *app) excludedCleanPathCount() int {
	rep := a.clean.report.Get()
	if rep == nil {
		return 0
	}
	seen := map[string]bool{}
	for _, cat := range rep.Categories {
		catSig := a.clean.selected[cat.ID]
		if catSig == nil || !catSig.Get() || cat.KB <= 0 {
			continue
		}
		for _, entry := range cat.Paths {
			var kids []mole.CleanPathEntry
			if ks := a.clean.pathChildren[entry.Path]; ks != nil {
				kids = ks.Get()
			}
			if len(kids) > 0 {
				unchecked := 0
				for _, ch := range kids {
					if sig := a.clean.pathIncluded[ch.Path]; sig != nil && !sig.Get() {
						unchecked++
						seen[ch.Path] = true
					}
				}
				if unchecked == len(kids) {
					if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Get() {
						delete(seen, entry.Path)
						for _, ch := range kids {
							delete(seen, ch.Path)
						}
						seen[entry.Path] = true
					}
				}
				continue
			}
			if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Get() {
				seen[entry.Path] = true
			}
		}
	}
	return len(seen)
}

func (a *app) cleanPathSignals(dir string) (exp *ui.Signal[bool], children *ui.Signal[[]mole.CleanPathEntry], loading *ui.Signal[bool]) {
	exp = a.clean.pathExpanded[dir]
	if exp == nil {
		exp = ui.NewSignal(false)
		a.clean.pathExpanded[dir] = exp
	}
	children = a.clean.pathChildren[dir]
	if children == nil {
		children = ui.NewSignalFunc[[]mole.CleanPathEntry](nil, nil)
		a.clean.pathChildren[dir] = children
	}
	loading = a.clean.pathLoading[dir]
	if loading == nil {
		loading = ui.NewSignal(false)
		a.clean.pathLoading[dir] = loading
	}
	return exp, children, loading
}

// toggleCleanPathExpand 切换目录路径的二级展开，并在首次展开时异步读取全部子项占用。
func (a *app) toggleCleanPathExpand(c *ui.Context, dir string) {
	exp, children, loading := a.cleanPathSignals(dir)
	next := !exp.Peek()
	exp.Set(next)
	if !next || a.offline || children.Peek() != nil || loading.Peek() {
		return
	}
	loading.Set(true)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		entries, _, err := mole.ListCleanPathChildren(ctx, dir, 0)
		if err != nil {
			entries = []mole.CleanPathEntry{}
		}
		c.Post(func() {
			parentInc := a.cleanPathIncludedSig(dir).Peek()
			for _, ch := range entries {
				inc := parentInc && !a.isWhitelistedPathPeek(ch.Path)
				a.clean.pathIncluded[ch.Path] = ui.NewSignal(inc)
			}
			children.Set(entries)
			loading.Set(false)
		})
	}()
}

// addPathToWhitelist 将具体路径加入永久白名单，同时刷新内存状态、取消勾选并提供一键撤销。
func (a *app) addPathToWhitelist(c *ui.Context, absPath string) {
	pattern := mole.ShortenHomePath(absPath)
	if a.offline {
		cur := append([]string(nil), a.whitelistItems.Peek()...)
		exists := false
		for _, it := range cur {
			if strings.TrimSpace(it) == pattern {
				exists = true
				break
			}
		}
		if !exists {
			cur = append(cur, pattern)
		}
		a.whitelistItems.Set(cur)
		a.cleanPathIncludedSig(absPath).Set(false)
		c.ToastAction("已加入白名单："+pattern, "撤销", func() {
			a.removePathFromWhitelist(c, absPath, pattern)
		})
		return
	}
	wp := platform.WhitelistPath()
	if err := platform.AddToWhitelist(wp, pattern); err != nil {
		c.Toast("加入白名单失败：" + err.Error())
		return
	}
	if items, err := platform.LoadWhitelist(wp); err == nil {
		a.whitelistItems.Set(items)
	}
	a.cleanPathIncludedSig(absPath).Set(false)
	c.ToastAction("已加入白名单："+pattern, "撤销", func() {
		a.removePathFromWhitelist(c, absPath, pattern)
	})
}

// removePathFromWhitelist 从永久白名单移除指定规则并恢复该路径的清理勾选。
func (a *app) removePathFromWhitelist(c *ui.Context, absPath, pattern string) {
	cur := a.whitelistItems.Peek()
	next := make([]string, 0, len(cur))
	for _, it := range cur {
		if strings.TrimSpace(it) != pattern {
			next = append(next, it)
		}
	}
	if !a.offline {
		if err := platform.SaveWhitelist(platform.WhitelistPath(), next); err != nil {
			c.Toast("撤销白名单失败：" + err.Error())
			return
		}
	}
	a.whitelistItems.Set(next)
	a.cleanPathIncludedSig(absPath).Set(true)
	c.Toast("已撤销白名单：" + pattern)
}

// buildCleanChecklist 将当前子页签已勾选的清理项格式化为纯文本清单。
func (a *app) buildCleanChecklist() (string, int) {
	tab := a.clean.tab.Peek()
	var lines []string
	var totalKB float64
	switch tab {
	case "ai", "purge", "installer":
		var (
			items []mole.ScanCandidate
			sel   map[string]*ui.Signal[bool]
			title string
		)
		switch tab {
		case "ai":
			items, sel, title = a.clean.aiItems.Peek(), a.clean.aiSelected, "AI 工具清理清单"
		case "purge":
			items, sel, title = a.clean.purgeItems.Peek(), a.clean.purgeSelected, "项目构建产物清理清单"
		default:
			items, sel, title = a.clean.installerItems.Peek(), a.clean.installerSelected, "旧安装包清理清单"
		}
		var picked []string
		for _, it := range items {
			if sig := sel[it.Path]; sig != nil && sig.Peek() {
				totalKB += it.SizeKB
				picked = append(picked, fmt.Sprintf("- %s (%s) — %s", it.Name, mole.FormatKB(it.SizeKB), mole.ShortenHomePath(it.Path)))
			}
		}
		if len(picked) == 0 {
			return "", 0
		}
		lines = append(lines, fmt.Sprintf("# %s（%d 项，约 %s）", title, len(picked), mole.FormatKB(totalKB)))
		lines = append(lines, picked...)
		return strings.Join(lines, "\n"), len(picked)
	default:
		rep := a.clean.report.Peek()
		if rep == nil {
			return "", 0
		}
		var picked []string
		for _, cat := range rep.Categories {
			if sig := a.clean.selected[cat.ID]; sig == nil || !sig.Peek() || cat.KB <= 0 {
				continue
			}
			if len(cat.Paths) == 0 {
				totalKB += cat.KB
				picked = append(picked, fmt.Sprintf("- [%s] %s", cat.Name, mole.FormatKB(cat.KB)))
				continue
			}
			for _, entry := range cat.Paths {
				if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Peek() {
					continue
				}
				if a.isWhitelistedPathPeek(entry.Path) {
					continue
				}
				totalKB += entry.SizeKB
				desc := mole.ShortenHomePath(entry.Path)
				if t, _ := mole.DescribeCleanPath(entry.Path); t != "" {
					desc = t + " · " + desc
				}
				picked = append(picked, fmt.Sprintf("- [%s] %s (%s)", cat.Name, desc, mole.FormatKB(entry.SizeKB)))
			}
		}
		if len(picked) == 0 {
			return "", 0
		}
		lines = append(lines, fmt.Sprintf("# 系统垃圾清理清单（%d 项，约 %s）", len(picked), mole.FormatKB(totalKB)))
		lines = append(lines, picked...)
		return strings.Join(lines, "\n"), len(picked)
	}
}

// removeCleanPathFromReport 从当前报告与子项缓存中移除已单独删除的路径，并扣减相应大小。
func (a *app) removeCleanPathFromReport(catID, parentDir, targetPath string) {
	delete(a.clean.pathIncluded, targetPath)
	delete(a.clean.pathExpanded, targetPath)
	delete(a.clean.pathChildren, targetPath)
	delete(a.clean.pathLoading, targetPath)

	var freedKB float64
	if parentDir != "" {
		if kidsSig := a.clean.pathChildren[parentDir]; kidsSig != nil {
			oldKids := kidsSig.Peek()
			newKids := make([]mole.CleanPathEntry, 0, len(oldKids))
			for _, ch := range oldKids {
				if ch.Path == targetPath {
					freedKB = ch.SizeKB
					continue
				}
				newKids = append(newKids, ch)
			}
			kidsSig.Set(newKids)
		}
	}

	rep := a.clean.report.Peek()
	if rep == nil {
		return
	}
	nextRep := *rep
	nextRep.Categories = make([]mole.CleanCategory, len(rep.Categories))
	copy(nextRep.Categories, rep.Categories)
	for i := range nextRep.Categories {
		cat := &nextRep.Categories[i]
		if cat.ID != catID {
			continue
		}
		if parentDir == "" {
			newPaths := make([]mole.CleanPathEntry, 0, len(cat.Paths))
			for _, p := range cat.Paths {
				if p.Path == targetPath {
					freedKB = p.SizeKB
					continue
				}
				newPaths = append(newPaths, p)
			}
			cat.Paths = newPaths
		} else {
			newPaths := make([]mole.CleanPathEntry, len(cat.Paths))
			copy(newPaths, cat.Paths)
			for j := range newPaths {
				if newPaths[j].Path != parentDir {
					continue
				}
				newPaths[j].SizeKB -= freedKB
				if newPaths[j].SizeKB < 0 {
					newPaths[j].SizeKB = 0
				}
				if newPaths[j].ItemCount > 0 {
					newPaths[j].ItemCount--
				}
				break
			}
			cat.Paths = newPaths
		}
		cat.KB -= freedKB
		if cat.KB < 0 {
			cat.KB = 0
		}
		break
	}
	nextRep.TotalKB -= freedKB
	if nextRep.TotalKB < 0 {
		nextRep.TotalKB = 0
	}
	a.clean.report.Set(&nextRep)
}

// confirmDeleteCleanPath 确认后将单条清理路径安全移入废纸篓，并立即更新列表。
func (a *app) confirmDeleteCleanPath(c *ui.Context, catID, parentDir string, entry mole.CleanPathEntry) {
	cleaned := filepath.Clean(strings.TrimSpace(entry.Path))
	if cleaned == "" || cleaned == "." || cleaned == "/" {
		return
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && cleaned == filepath.Clean(home) {
		return
	}
	display := mole.ShortenHomePath(entry.Path)
	a.ask("移入废纸篓？",
		fmt.Sprintf("确定将 %s（%s）移入废纸篓吗？移入后可在废纸篓中恢复。", display, mole.FormatKB(entry.SizeKB)),
		func() {
			if a.offline {
				a.removeCleanPathFromReport(catID, parentDir, entry.Path)
				c.Toast("已移入废纸篓：" + display)
				return
			}
			go func() {
				err := mygo.Shell.TrashItem(entry.Path)
				c.Post(func() {
					if err != nil {
						c.Toast("删除失败：" + err.Error())
						return
					}
					a.removeCleanPathFromReport(catID, parentDir, entry.Path)
					c.Toast("已移入废纸篓：" + display)
				})
			}()
		})
}

// selectedCleanIDs 返回已勾选且确实有可清理内容的分类 ID。
func (a *app) selectedCleanIDs() []string {
	rep := a.clean.report.Peek()
	if rep == nil {
		return nil
	}
	var ids []string
	for _, cat := range rep.Categories {
		if sig := a.clean.selected[cat.ID]; sig != nil && sig.Peek() && cat.KB > 0 {
			ids = append(ids, cat.ID)
		}
	}
	return ids
}

// selectedCleanTotal 返回已勾选分类（扣除临时排除子路径后）的预计可释放空间（KB）。
func (a *app) selectedCleanTotal() float64 {
	rep := a.clean.report.Get()
	if rep == nil {
		return 0
	}
	var total float64
	for _, cat := range rep.Categories {
		sig := a.clean.selected[cat.ID]
		if sig == nil || !sig.Get() {
			continue
		}
		catKB := cat.KB
		for _, entry := range cat.Paths {
			var kids []mole.CleanPathEntry
			if ks := a.clean.pathChildren[entry.Path]; ks != nil {
				kids = ks.Get()
			}
			if len(kids) > 0 {
				var excluded float64
				unchecked := 0
				for _, ch := range kids {
					if cs := a.clean.pathIncluded[ch.Path]; cs != nil && !cs.Get() {
						excluded += ch.SizeKB
						unchecked++
					}
				}
				if unchecked == len(kids) {
					if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Get() {
						catKB -= entry.SizeKB
						continue
					}
				}
				catKB -= excluded
				continue
			}
			if es := a.clean.pathIncluded[entry.Path]; es != nil && !es.Get() {
				catKB -= entry.SizeKB
			}
		}
		if catKB > 0 {
			total += catKB
		}
	}
	return total
}

// hasCleanSelection 返回是否存在勾选的可清理分类（供绑定跟踪使用）。
func (a *app) hasCleanSelection() bool {
	rep := a.clean.report.Get()
	if rep == nil {
		return false
	}
	for _, cat := range rep.Categories {
		if sig := a.clean.selected[cat.ID]; sig != nil && sig.Get() && cat.KB > 0 {
			return true
		}
	}
	return false
}

// cleanSegments 计算分段占用条与图例的数据：前三大分类 + 其他。
func (a *app) cleanSegments() []kit.BarSeg {
	rep := a.clean.report.Get()
	if rep == nil {
		return nil
	}
	var cats []mole.CleanCategory
	for _, cat := range rep.Categories {
		if sig := a.clean.selected[cat.ID]; sig != nil && sig.Get() && cat.KB > 0 {
			cats = append(cats, cat)
		}
	}
	sort.SliceStable(cats, func(i, j int) bool { return cats[i].KB > cats[j].KB })
	preset := kit.AccentPresetByID(a.themeID.Get())
	palette := []s.Color{preset.ChartPrimary, preset.ChartSecondary, preset.ChartTertiary, kit.SegColors[3]}
	var out []kit.BarSeg
	var rest float64
	for _, cat := range cats {
		if len(out) < 3 {
			out = append(out, kit.BarSeg{
				Index:    len(out),
				Label:    cat.Name,
				SizeText: mole.FormatKB(cat.KB),
				Weight:   float32(cat.KB),
				Color:    palette[len(out)],
			})
		} else {
			rest += cat.KB
		}
	}
	if rest > 0 && len(out) < 4 {
		out = append(out, kit.BarSeg{
			Index:    len(out),
			Label:    "其他",
			SizeText: mole.FormatKB(rest),
			Weight:   float32(rest),
			Color:    palette[3],
		})
	}
	return out
}

// startCleanRun 按选中分类执行真实清理（可选提权清理系统级缓存，并注入取消勾选路径的临时排除）。
func (a *app) startCleanRun(c *ui.Context) {
	ids := a.selectedCleanIDs()
	elevated := a.clean.includeSystem.Peek()
	excludes := a.excludedCleanPaths()
	if len(ids) == 0 && !elevated {
		c.Toast("请先选择要清理的分类")
		return
	}
	a.clean.result.Set(nil)
	kit.StartJob(c, a.clean.runJob,
		func(ctx context.Context, log func(string)) (*mole.CleanRunResult, error) {
			filter := func(line string) {
				if strings.Contains(line, "@@MYMOLE_") {
					return
				}
				log(line)
			}
			if elevated {
				return a.mole.CleanRunElevatedWithExcludes(ctx, ids, excludes, filter)
			}
			return a.mole.CleanRunWithExcludes(ctx, ids, excludes, filter)
		},
		func(res *mole.CleanRunResult, err error) {
			if res != nil {
				a.clean.result.Set(res)
			}
			if err != nil {
				a.clean.runJob.Err.Set(err.Error())
				return
			}
			if res != nil {
				c.Toast("清理完成，已释放 " + mole.FormatKB(res.KB))
			}
			a.ensureCleanScan(c, true)
		},
	)
}

// confirmClean 弹出清理确认框。
func (a *app) confirmClean(c *ui.Context) {
	ids := a.selectedCleanIDs()
	elevated := a.clean.includeSystem.Peek()
	if len(ids) == 0 && !elevated {
		c.Toast("请先选择要清理的分类")
		return
	}
	rep := a.clean.report.Peek()
	var total float64
	if rep != nil {
		for _, cat := range rep.Categories {
			if sig := a.clean.selected[cat.ID]; sig != nil && sig.Peek() && cat.KB > 0 {
				total += cat.KB
			}
		}
	}
	var msg string
	if elevated {
		msg = fmt.Sprintf("将使用管理员权限清理 %d 个分类及系统级缓存（预计释放 %s 以上）。系统将弹出密码/触控 ID 授权窗口。", len(ids), mole.FormatKB(total))
	} else {
		msg = fmt.Sprintf("将使用 mole 清理 %d 个分类，预计释放 %s。系统级缓存需要管理员权限，不在此次清理范围内。", len(ids), mole.FormatKB(total))
	}
	if excludes := a.excludedCleanPaths(); len(excludes) > 0 {
		msg += fmt.Sprintf("（本次将跳过你取消勾选的 %d 条路径，不影响永久白名单。）", len(excludes))
	}
	a.ask("清理选中项目？", msg, func() { a.startCleanRun(c) })
}
