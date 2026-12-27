package ui

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/platform"
)

// 动效令牌：统一克制的原生 macOS 过渡节奏与物理弹簧。
type subTabMatchKey string

var (
	TransitionColors = ui.Animate(&ui.Transition{
		Colors:    true,
		Animation: ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.EaseOut},
	})
	TransitionPress = ui.Animate(&ui.Transition{
		Colors:    true,
		Pose:      true,
		Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut},
	})
	PressFeedback    = s.Of(s.Pressed(s.Scale(0.985)), TransitionPress)
	TransitionRotate = ui.Animate(&ui.Transition{
		Pose:      true,
		Colors:    true,
		Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
	})
	TransitionReveal = ui.Animate(&ui.Transition{
		Opacity:      true,
		Pose:         true,
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 120 * time.Millisecond,
	})
	TransitionPageEnter = ui.Animate(&ui.Transition{
		Opacity:   true,
		Pose:      true,
		Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
	})
	TransitionDialog = ui.Animate(&ui.Transition{
		Opacity:      true,
		Pose:         true,
		Animation:    ui.Snappy,
		ExitDuration: 120 * time.Millisecond,
	})
	NumericRoll = ui.ContentTransition{
		Numeric:   true,
		Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut},
	}
)

// SkeletonPulse 返回柔和呼吸的骨架屏透明度动画（纯绘制层驱动，不触发重排）。
func SkeletonPulse() *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 1.0},
		{At: 750 * time.Millisecond, Value: 0.45, Ease: ui.EaseInOut},
	}, ui.KeyframeOptions{
		Repeat:    ui.RepeatForever,
		Alternate: true,
		NonMotion: true,
	})
}

// AccentPreset 描述一套可切换的主题强调色预设。
type AccentPreset struct {
	ID             string
	Name           string
	Swatch         s.Color
	LightAccent    s.Color
	LightHover     s.Color
	LightPressed   s.Color
	LightSelection s.Color
	DarkAccent     s.Color
	DarkHover      s.Color
	DarkPressed    s.Color
	DarkText       s.Color
	DarkSelection  s.Color
	ChartPrimary   s.Color
	ChartSecondary s.Color
	ChartTertiary  s.Color
}

// AccentPresets 是内置的 4 套主题强调色预设。
var AccentPresets = []AccentPreset{
	{
		ID:             "blue",
		Name:           "科技蓝",
		Swatch:         s.LightDark(s.Hex("#24569A"), s.Hex("#6494CF")),
		LightAccent:    s.Hex("#24569A"),
		LightHover:     s.Hex("#1D4985"),
		LightPressed:   s.Hex("#173B6C"),
		LightSelection: s.Hex("#DFE9F6"),
		DarkAccent:     s.Hex("#6494CF"),
		DarkHover:      s.Hex("#79A5D9"),
		DarkPressed:    s.Hex("#5584BC"),
		DarkText:       s.Hex("#071321"),
		DarkSelection:  s.Hex("#20344D"),
		ChartPrimary:   s.LightDark(s.Hex("#24569A"), s.Hex("#6494CF")),
		ChartSecondary: s.LightDark(s.Hex("#5B7896"), s.Hex("#7FA0C4")),
		ChartTertiary:  s.LightDark(s.Hex("#7C8EA6"), s.Hex("#97AAC2")),
	},
	{
		ID:             "graphite",
		Name:           "极简黑白",
		Swatch:         s.LightDark(s.Hex("#18181B"), s.Hex("#E4E4E7")),
		LightAccent:    s.Hex("#18181B"),
		LightHover:     s.Hex("#27272A"),
		LightPressed:   s.Hex("#09090B"),
		LightSelection: s.Hex("#E4E4E7"),
		DarkAccent:     s.Hex("#F4F4F5"),
		DarkHover:      s.Hex("#FFFFFF"),
		DarkPressed:    s.Hex("#D4D4D8"),
		DarkText:       s.Hex("#18181B"),
		DarkSelection:  s.Hex("#27272A"),
		ChartPrimary:   s.LightDark(s.Hex("#3F3F46"), s.Hex("#A1A1AA")),
		ChartSecondary: s.LightDark(s.Hex("#71717A"), s.Hex("#A1A1AA")),
		ChartTertiary:  s.LightDark(s.Hex("#A1A1AA"), s.Hex("#71717A")),
	},
	{
		ID:             "cyan",
		Name:           "青瓷青",
		Swatch:         s.LightDark(s.Hex("#0B6B76"), s.Hex("#2DA4B4")),
		LightAccent:    s.Hex("#0B6B76"),
		LightHover:     s.Hex("#085862"),
		LightPressed:   s.Hex("#06474F"),
		LightSelection: s.Hex("#CBE7EB"),
		DarkAccent:     s.Hex("#2DA4B4"),
		DarkHover:      s.Hex("#48B8C7"),
		DarkPressed:    s.Hex("#218C9B"),
		DarkText:       s.Hex("#071618"),
		DarkSelection:  s.Hex("#122B30"),
		ChartPrimary:   s.LightDark(s.Hex("#0B6B76"), s.Hex("#2DA4B4")),
		ChartSecondary: s.LightDark(s.Hex("#2F697B"), s.Hex("#5493A6")),
		ChartTertiary:  s.LightDark(s.Hex("#508078"), s.Hex("#70A69D")),
	},
	{
		ID:             "amber",
		Name:           "暖陶橘",
		Swatch:         s.LightDark(s.Hex("#C2572A"), s.Hex("#E8845A")),
		LightAccent:    s.Hex("#C2572A"),
		LightHover:     s.Hex("#A84820"),
		LightPressed:   s.Hex("#8E3B18"),
		LightSelection: s.Hex("#FDE8DC"),
		DarkAccent:     s.Hex("#E8845A"),
		DarkHover:      s.Hex("#F29C76"),
		DarkPressed:    s.Hex("#D46F45"),
		DarkText:       s.Hex("#1E100A"),
		DarkSelection:  s.Hex("#3B241A"),
		ChartPrimary:   s.LightDark(s.Hex("#C2572A"), s.Hex("#E8845A")),
		ChartSecondary: s.LightDark(s.Hex("#B88E4A"), s.Hex("#D9B26C")),
		ChartTertiary:  s.LightDark(s.Hex("#9E7B66"), s.Hex("#BE9C86")),
	},
}

// AccentPresetByID 按 ID 查找主题强调色预设（兼容旧 ID "violet" -> "cyan"）。
func AccentPresetByID(id string) AccentPreset {
	if id == "violet" {
		id = "cyan"
	}
	for _, p := range AccentPresets {
		if p.ID == id {
			return p
		}
	}
	return AccentPresets[0]
}

// ThemePairFor 根据强调色预设生成匹配的浅色/深色主题。
func ThemePairFor(id string) (*ui.Theme, *ui.Theme) {
	p := AccentPresetByID(id)
	light := *ui.LightTheme()
	light.Background = s.Hex("#F5F7FA")
	light.Surface = s.Hex("#FFFFFF")
	light.SurfaceHover = s.Hex("#F8FAFC")
	light.SurfacePressed = s.Hex("#EFF3F8")
	light.Border = s.Hex("#D8E0EA")
	light.Text = s.Hex("#111827")
	light.TextMuted = s.Hex("#526075")
	light.Accent = p.LightAccent
	light.AccentHover = p.LightHover
	light.AccentPressed = p.LightPressed
	light.AccentText = s.Hex("#FFFFFF")
	light.Selection = p.LightSelection

	dark := *ui.DarkTheme()
	dark.Background = s.Hex("#10151E")
	dark.Surface = s.Hex("#1A202A")
	dark.SurfaceHover = s.Hex("#222A37")
	dark.SurfacePressed = s.Hex("#151A22")
	dark.Border = s.Hex("#2B3444")
	dark.Text = s.Hex("#F3F6FA")
	dark.TextMuted = s.Hex("#95A2B8")
	dark.Accent = p.DarkAccent
	dark.AccentHover = p.DarkHover
	dark.AccentPressed = p.DarkPressed
	dark.AccentText = p.DarkText
	dark.Selection = p.DarkSelection
	return &light, &dark
}

func themeConfigPath() string {
	return filepath.Join(platform.AppSupportDir(), "theme.txt")
}

// LoadSavedTheme 读取上次保存的主题 ID。
func LoadSavedTheme() string {
	data, err := os.ReadFile(themeConfigPath())
	if err != nil {
		return AccentPresets[0].ID
	}
	return AccentPresetByID(strings.TrimSpace(string(data))).ID
}

// SaveTheme 持久化保存主题 ID。
func SaveTheme(id string) {
	p := AccentPresetByID(id)
	dir := platform.AppSupportDir()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(themeConfigPath(), []byte(p.ID), 0o644)
}

// LoadAppearance 读取外观模式（独立于强调色保存，兼容已有的 theme.txt）。
func LoadAppearance() mygo.ThemeSource {
	data, _ := os.ReadFile(filepath.Join(platform.AppSupportDir(), "appearance.txt"))
	switch source := mygo.ThemeSource(strings.TrimSpace(string(data))); source {
	case mygo.ThemeLight, mygo.ThemeDark:
		return source
	default:
		return mygo.ThemeSystem
	}
}

// SaveAppearance 保存外观模式偏好。
func SaveAppearance(source mygo.ThemeSource) error {
	dir := platform.AppSupportDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "appearance.txt"), []byte(source), 0o644)
}

// 界面配色随应用当前外观自动选择。
var (
	ColCanvas         = s.LightDark(s.Hex("#F5F7FA"), s.Hex("#10151E"))
	SideDark          = s.Hex("#141A24")
	ColSideBg         = s.LightDark(s.Hex("#F0F3F8"), SideDark)
	ColBorder         = s.LightDark(s.Hex("#DFE4EC"), s.Hex("#232936"))
	ColCardBg         = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1C2533"))
	ColRowHover       = s.LightDark(s.Hex("#F1F4F9"), s.Hex("#1D232E"))
	ColSelected       = s.LightDark(s.Hex("#E6ECF4"), s.Hex("#242B38"))
	ColText           = s.LightDark(s.Hex("#111827"), s.Hex("#F3F6FA"))
	ColMuted          = s.LightDark(s.Hex("#526075"), s.Hex("#95A2B8"))
	ColFaint          = s.LightDark(s.Hex("#8794A7"), s.Hex("#647084"))
	ColTrack          = s.LightDark(s.Hex("#E5E9F0"), s.Hex("#252C38"))
	ColSkel           = s.LightDark(s.Hex("#E4E8F0"), s.Hex("#222834"))
	ColSkelSoft       = s.LightDark(s.Hex("#EEF1F7"), s.Hex("#1A202A"))
	ColLine           = s.LightDark(s.Hex("#E7ECF2"), s.Hex("#222834"))
	ColChipBg         = s.LightDark(s.Hex("#E8EDF5"), s.Hex("#232A37"))
	ColIcon           = s.LightDark(s.Hex("#5A677B"), s.Hex("#95A2B8"))
	ColBrand          = s.Palette.Accent
	ColBrandSoft      = s.LightDark(s.Hex("#E6ECF4"), s.Hex("#242B38"))
	ColBtnBg          = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1C222D"))
	ColBtnHover       = s.LightDark(s.Hex("#F8FAFC"), s.Hex("#242B38"))
	ColBtnPress       = s.LightDark(s.Hex("#EFF3F8"), s.Hex("#171C25"))
	ColBtnBorder      = s.LightDark(s.Hex("#D6DEE9"), s.Hex("#2E3747"))
	ColBtnBorderHover = s.LightDark(s.Hex("#C2CDDC"), s.Hex("#3B465A"))
	ColGood           = s.LightDark(s.Hex("#167A54"), s.Hex("#5CC49A"))
	ColWarn           = s.LightDark(s.Hex("#B36B16"), s.Hex("#E5B15A"))
	ColBad            = s.LightDark(s.Hex("#B9382F"), s.Hex("#E87C73"))
)

// Tnum 等宽数字，防止实时刷新时数字宽度抖动，提升列对齐精致度。
var Tnum = s.FontFeatures("tnum")

// 双层微影与按钮轻浮阴影。
var (
	CardShadow = s.Shadow(
		s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(15, 23, 42, 0.045)},
		s.BoxShadow{Y: 4, Blur: 12, Spread: -4, Color: s.RGBA(15, 23, 42, 0.05)},
	)
	BtnShadow     = s.Shadow(s.BoxShadow{Y: 1, Blur: 1.5, Color: s.RGBA(15, 23, 42, 0.05)})
	PrimaryShadow = s.Shadow(s.BoxShadow{Y: 1, Blur: 2.5, Color: s.RGBA(15, 23, 42, 0.14)})
)

// 图表与分块配色。
var (
	ColChartCPU = s.LightDark(s.Hex("#2F7D63"), s.Hex("#6FB89B"))
	ColChartMem = s.LightDark(s.Hex("#5B7896"), s.Hex("#7FA0C4"))
	ColChartNet = s.LightDark(s.Hex("#B88E4A"), s.Hex("#D9B26C"))
	ColTileText = s.LightDark(s.Hex("#1E293B"), s.Hex("#F1F5F9"))
)

// SegColors 是清理分段占用条的四阶低饱和冷矿色。
var SegColors = []s.Color{
	s.LightDark(s.Hex("#2F7A6D"), s.Hex("#5FB4A4")),
	s.LightDark(s.Hex("#53759B"), s.Hex("#789EC7")),
	s.LightDark(s.Hex("#7B8FA6"), s.Hex("#9BB0C7")),
	s.LightDark(s.Hex("#CBD5E1"), s.Hex("#475569")),
}

// TreemapColors 是磁盘分析矩形树的 8 阶清透冷矿色板。
var TreemapColors = []s.Color{
	s.LightDark(s.Hex("#C7DDE2"), s.Hex("#233D45")),
	s.LightDark(s.Hex("#CBD7EA"), s.Hex("#25364C")),
	s.LightDark(s.Hex("#CBE0D9"), s.Hex("#243E37")),
	s.LightDark(s.Hex("#D8D9EC"), s.Hex("#32344D")),
	s.LightDark(s.Hex("#D3DCE6"), s.Hex("#2B3542")),
	s.LightDark(s.Hex("#CCE3E3"), s.Hex("#234041")),
	s.LightDark(s.Hex("#DBE2EC"), s.Hex("#313B49")),
	s.LightDark(s.Hex("#D4E1DC"), s.Hex("#2A3D37")),
}

var (
	RootRow = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Direction(s.Horizontal), s.Align(s.Stretch),
	)

	SideCol = s.Of(
		s.Width(214), s.Height(s.Fill),
		s.Padding(0, 10, 12, 10), s.Gap(2),
	)
	SideTitle = s.Of(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(ColText), s.LetterSpacing(-0.4))
	NavGroup  = s.Of(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(ColFaint), s.Padding(10, 10, 4, 10), s.LetterSpacing(0.3))
	NavRow    = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9),
		s.Height(38), s.Padding(0, 10), s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(ColRowHover)),
		TransitionColors,
	)
	NavRowActive = s.Of(s.Background(ColSelected))
	NavLabel     = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(ColMuted))
	NavLabelOn   = s.Of(s.TextColor(ColBrand))
	NavIcon      = s.Of(s.Width(17), s.Height(17), s.TextColor(ColMuted))
	NavIconOn    = s.Of(s.TextColor(ColBrand))

	PageCol    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(ColCanvas))
	PageHeader = s.Of(s.Padding(22, 32, 12, 32), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12))
	PageScroll = s.Of(s.Grow(1), s.Width(s.Fill))
	PageInner  = s.Of(s.Width(s.Fill), s.Padding(4, 32, 26, 32), s.Gap(16))
	PageTitle  = s.Of(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(ColText), s.LetterSpacing(-0.4))
	PageSub    = s.Of(s.FontSize(12.5), s.TextColor(ColMuted))

	BigNumber  = s.Of(s.FontSize(36), s.FontWeight(s.Bold), s.TextColor(ColText), s.LetterSpacing(-0.9), Tnum)
	BigCaption = s.Of(s.FontSize(12), s.TextColor(ColMuted))

	Card     = s.Of(s.Padding(18, 20), s.Gap(12), s.Radius(14), s.Background(ColCardBg), s.BorderWidth(1), s.BorderColor(ColLine), CardShadow)
	GroupBox = s.Of(s.Radius(14), s.Background(ColCardBg), s.BorderWidth(1), s.BorderColor(ColLine), CardShadow, s.Overflow(s.Clip))
	CardTtl  = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(ColMuted))
	CardVal  = s.Of(s.FontSize(21), s.FontWeight(s.Bold), s.TextColor(ColText), s.LetterSpacing(-0.4), Tnum)
	CardHead = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))

	CatRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Padding(10, 12), s.Radius(6),
		s.Hover(s.Background(ColRowHover)),
		TransitionColors,
	)
	CatName  = s.Of(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(ColText))
	CatSize  = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(ColText), Tnum)
	CatSub   = s.Of(s.FontSize(12), s.TextColor(ColMuted))
	MutedTxt = s.Of(s.FontSize(12.5), s.TextColor(ColMuted))
	SmallTxt = s.Of(s.FontSize(11.5), s.TextColor(ColFaint))

	FootRow = s.Of(
		s.Width(s.Fill), s.Padding(12, 32, 16, 32), s.Gap(12),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(ColCanvas),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(ColLine),
	)

	HeroButtonStyle = s.Of(s.Width(196), s.Height(44), s.Radius(22), s.Justify(s.Center))
	PrimaryStyle    = s.Of(
		s.Radius(7), s.Padding(7, 15), s.Gap(6),
		s.FontSize(13), s.FontWeight(s.Medium),
		PrimaryShadow, PressFeedback,
	)
	GhostStyle = s.Of(
		s.Radius(7), s.Padding(6.5, 13), s.Gap(6),
		s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(ColText),
		s.Background(ColBtnBg), s.BorderWidth(1), s.BorderColor(ColBtnBorder),
		BtnShadow,
		s.Hover(s.Background(ColBtnHover), s.BorderColor(ColBtnBorderHover)),
		s.Pressed(s.Background(ColBtnPress)),
		PressFeedback,
	)
	SmallBtnStyle = s.Of(
		s.Radius(6), s.Padding(5, 10), s.Gap(5),
		s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(ColText),
		s.Background(ColBtnBg), s.BorderWidth(1), s.BorderColor(ColBtnBorder),
		BtnShadow,
		s.Hover(s.Background(ColBtnHover), s.BorderColor(ColBtnBorderHover)),
		s.Pressed(s.Background(ColBtnPress)),
		PressFeedback,
	)
	SubtleBtnStyle = s.Of(
		s.Radius(6), s.Padding(5, 10),
		s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(ColMuted),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(ColRowHover), s.TextColor(ColText)),
		s.Pressed(s.Background(ColSelected)),
		PressFeedback,
	)

	LogBox  = s.Of(s.Width(s.Fill), s.MaxHeight(180), s.Padding(10, 12), s.Radius(8), s.Background(ColCardBg), s.BorderWidth(1), s.BorderColor(ColLine))
	LogText = s.Of(s.FontSize(11.5), s.LineHeight(1.55), s.TextColor(ColMuted))

	BarRow = s.Of(s.Direction(s.Horizontal), s.Gap(2), s.Width(s.Fill), s.Height(7))

	// 清理进行中的步骤卡片
	StepCardStyle = s.Of(s.Padding(12, 16), s.Gap(8), s.Radius(8), s.Background(ColCardBg), s.BorderWidth(1), s.BorderColor(ColLine))

	// 极简下划线子页签栏
	SubTabBarStyle = s.Of(
		s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.End), s.Gap(20),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(ColLine),
	)
	SubTabItemStyle = s.Of(
		s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(8),
		s.Padding(6, 2, 0, 2),
		s.Cursor(s.CursorPointer),
		TransitionColors,
	)
	SubTabItemActive = s.Of()
	SubTabLabel      = s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(ColMuted), s.NoWrap(true))
	SubTabLabelOn    = s.Of(s.TextColor(ColText))
	SubTabIcon       = s.Of(s.Width(13), s.Height(13), s.TextColor(ColMuted))
	SubTabIconOn     = s.Of(s.TextColor(ColBrand))

	WarnBannerCard = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Padding(10, 14), s.Radius(8),
		s.Background(ColCardBg), s.BorderWidth(1), s.BorderColor(ColLine),
	)
	FDABannerCard = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Padding(11, 16), s.Radius(12),
		s.Background(ColCardBg), s.BorderWidth(1), s.BorderColor(ColLine),
	)
	FDABannerCloseBtn = s.Of(
		s.Radius(8), s.Padding(6, 10),
		s.FontSize(12), s.TextColor(ColMuted),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(ColRowHover), s.TextColor(ColText)),
		s.Pressed(s.Background(ColSelected)),
		PressFeedback,
	)
	FDABannerActionBtn = s.Of(
		s.Radius(16), s.Padding(6, 14),
		s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(ColText),
		s.Background(ColChipBg), s.BorderWidth(0),
		s.Hover(s.Background(ColSelected)),
		s.Pressed(s.Background(ColSelected)),
		PressFeedback,
	)

	// 扁平快捷切换项（无默认灰底圆角块）
	ChipBtn = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
		s.Padding(4, 8), s.Radius(5),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(ColRowHover)),
		TransitionColors,
	)
	ChipBtnActive = s.Of(
		s.Background(ColChipBg),
	)
)

// PageShell 生成统一的页面骨架：标题区 + 可滚动内容 + 可选底栏。
func PageShell(icon *ui.SVG, title, sub string, headerRight func(), body func(), footer func()) {
	ui.Column().Style(PageCol).Children(func() {
		ui.Row().Style(PageHeader).DragWindow().Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(PageTitle)
				ui.Text(sub).Style(PageSub)
			})
			if headerRight != nil {
				headerRight()
			}
		})
		ui.ScrollView().Style(PageScroll).Children(func() {
			ui.Column().Style(PageInner).Children(body)
		})
		if footer != nil {
			footer()
		}
	})
}

// CardTitle 渲染分区标题行（直接线性图标 + 标题 + 可选右侧文字）。
func CardTitle(icon *ui.SVG, title string, right func()) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(ColMuted))
		}
		ui.Text(title).Style(CardTtl)
		ui.Spacer()
		if right != nil {
			right()
		}
	})
}

// SectionHeading 渲染无边框区块的小节标题行。
func SectionHeading(title string, right string) {
	ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(ColMuted))
		ui.Spacer()
		if right != "" {
			ui.Text(right).Style(SmallTxt)
		}
	})
}

// VDivider 渲染 1px 竖向分割线。
func VDivider() {
	ui.Box().Style(s.Width(1), s.Background(ColLine), s.AlignSelf(s.Stretch))
}

// Pill 渲染右侧轻量纯文本指标。
func Pill[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(ColMuted),
	)
}

// IconButton 创建带前置图标的按钮（主按钮或精致次按钮），label 可为静态文本或绑定函数。
func IconButton[V ui.StringValue](icon *ui.SVG, label V, primary bool) ui.Element {
	var el ui.Element
	if primary {
		el = ui.PrimaryButton("")
	} else {
		el = ui.Button("")
	}
	el.Label(label)
	if primary {
		el.Style(PrimaryStyle)
	} else {
		el.Style(GhostStyle)
	}
	return el.Children(func() {
		if primary {
			ui.Icon(icon).Style(s.Width(14), s.Height(14))
		} else {
			ui.Icon(icon).Style(s.Width(13.5), s.Height(13.5), s.TextColor(ColIcon))
		}
		ui.Text(label).Style(s.FontWeight(s.Medium), s.NoWrap(true))
	})
}

// SmallIconButton 创建紧凑型白底轻边框带图标按钮（用于工具栏与行内操作）。
func SmallIconButton[V ui.StringValue](icon *ui.SVG, label V) ui.Element {
	el := ui.Button("")
	el.Label(label)
	el.Style(SmallBtnStyle)
	return el.Children(func() {
		ui.Icon(icon).Style(s.Width(12.5), s.Height(12.5), s.TextColor(ColIcon))
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
	})
}

// StepCard 渲染带脉冲扫频环与不确定进度条的执行中卡片。
func StepCard(icon *ui.SVG, title string, step func(lines []string) (string, string), j *Job) {
	ui.Column().Style(StepCardStyle).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
			ScanSweepRing(22)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(ColText))
				ui.Dynamic(func() {
					name, detail := step(j.Logs.Get())
					if name == "" {
						name = "准备中…"
					}
					ui.Text(name).Style(s.FontSize(12.5), s.TextColor(ColText), s.SingleLine(true))
					if detail != "" {
						ui.Text(detail).Style(s.FontSize(11.5), s.TextColor(ColMuted), s.SingleLine(true))
					}
				})
			})
		})
		ui.ProgressBar(-1.0).Style(s.Height(4), s.Radius(2), s.Background(ColTrack)).Label(title)
	})
}

// ProgressLine 在任务运行时显示一条细的不确定进度条。
func ProgressLine(j *Job) {
	ui.Show(j.Running, func() {
		ui.ProgressBar(-1.0).Style(s.Width(s.Fill), s.Height(3), s.Radius(1.5), s.Background(ColTrack)).Label("进度")
	})
}

// BarSeg 是占用条中的一段。
type BarSeg struct {
	Index    int
	Label    string
	SizeText string
	Weight   float32
	Color    s.Color
}

// CompositionBar 绘制分段占用条（最多四段：前三大类 + 其他）及其紧凑图例。
func CompositionBar(segs *ui.Memo[[]BarSeg]) {
	ui.Dynamic(func() {
		DrawComposition(segs.Get())
	})
}

// DrawComposition 直接绘制给定的分段条与图例。
func DrawComposition(list []BarSeg) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(BarRow).Children(func() {
			if len(list) == 0 {
				ui.Box().Style(s.Grow(1), s.Height(8), s.Radius(3), s.Background(ColTrack))
				return
			}
			for _, seg := range list {
				ui.Box().Style(s.Grow(seg.Weight), s.Height(8), s.Radius(3), s.MinWidth(0), s.Background(seg.Color))
			}
		})
		hasLegend := false
		for _, seg := range list {
			if seg.Label != "" {
				hasLegend = true
				break
			}
		}
		if hasLegend {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(16), s.Wrap(true)).Children(func() {
				for _, seg := range list {
					if seg.Label == "" {
						continue
					}
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
						ui.Box().Style(s.Width(7), s.Height(7), s.Radius(2), s.Background(seg.Color))
						ui.Text(seg.Label).Style(s.FontSize(11.5), s.TextColor(ColMuted))
						if seg.SizeText != "" {
							ui.Text(seg.SizeText).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(ColText), Tnum)
						}
					})
				}
			})
		}
	})
}

// Skeleton 渲染一条轻量占位条，用于加载状态（w <= 0 时撑满父容器宽度）。
func Skeleton(w, h float32) ui.Element {
	return skeletonBox(w, h, ColSkel)
}

// SkeletonSoft 渲染更柔和的次级占位条（副标题、进度条轨道等）。
func SkeletonSoft(w, h float32) ui.Element {
	return skeletonBox(w, h, ColSkelSoft)
}

func skeletonBox(w, h float32, bg s.Color) ui.Element {
	r := h / 2
	if r > 4 {
		r = 4
	}
	el := ui.Box()
	if w <= 0 {
		el.Style(s.Width(s.Fill), s.Height(h), s.Radius(r), s.Background(bg), ui.LiveOpacity(SkeletonPulse()))
	} else {
		el.Style(s.Width(w), s.Height(h), s.Radius(r), s.Background(bg), ui.LiveOpacity(SkeletonPulse()))
	}
	return el
}

// SkeletonRound 渲染圆形占位符。
func SkeletonRound(size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.Background(ColSkel), s.NoShrink(true), ui.LiveOpacity(SkeletonPulse()))
}

// SkeletonIcon 渲染圆角方形图标/复选框占位符。
func SkeletonIcon(size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(6), s.Background(ColSkelSoft), s.NoShrink(true), ui.LiveOpacity(SkeletonPulse()))
}

// SkeletonRing 绘制与 HealthRing 几何一致的细圆环骨架占位。
func SkeletonRing(size float32) ui.Element {
	stroke := size * 0.085
	if stroke < 3.5 {
		stroke = 3.5
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), ui.LiveOpacity(SkeletonPulse())).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := (min(r.W, r.H) - stroke) / 2
		var track ui.Path
		track.Circle(cx, cy, rad)
		p.StrokePath(&track, stroke, ColSkel)
	}).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(3)).Children(func() {
			SkeletonSoft(size*0.36, size*0.22)
			if size >= 64 {
				SkeletonSoft(size*0.42, 8)
			}
		})
	})
}

// EmptyState 渲染空状态（直接线性图标 + 文案）。
func EmptyState(icon *ui.SVG, text string) {
	ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(32, 0), s.Grow(1)).Children(func() {
		ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(ColFaint))
		ui.Text(text).Style(MutedTxt)
	})
}

// LoadingIndicator 返回与应用强调色一致的环形加载指示器。
func LoadingIndicator(size float32) ui.Element {
	return loading.Ring(loading.Options{Size: size, Color: ColBrand})
}

// LoadingPanel 渲染统一的加载占位卡片：环形指示器 + 标题 + 说明文字；
// 传入 err 时在失败后切换为错误提示，并可提供重试操作。
func LoadingPanel(title, subtitle string, err func() string, retry func()) {
	ui.Column().Style(
		GroupBox, s.Width(s.Fill), s.MinHeight(212),
		s.Align(s.Center), s.Justify(s.Center),
		s.Padding(30, 24), s.Gap(11),
	).Children(func() {
		ui.Dynamic(func() {
			if err != nil {
				if msg := err(); msg != "" {
					ui.Icon(IcoAlert).Style(s.Width(22), s.Height(22), s.TextColor(ColBad))
					ui.Text("读取失败").Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(ColText))
					ui.Text(msg).Style(s.FontSize(12.5), s.TextColor(ColMuted), s.TextAlign(s.Center), s.MaxWidth(460))
					if retry != nil {
						ui.Box().Style(s.Height(2))
						SmallIconButton(IcoRefresh, "重试").OnClick(retry)
					}
					return
				}
			}
			LoadingIndicator(30)
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(ColText))
			if subtitle != "" {
				ui.Text(subtitle).Style(s.FontSize(12.5), s.TextColor(ColMuted), s.TextAlign(s.Center), s.MaxWidth(480))
			}
		})
	})
}

// LoadingRow 渲染一行紧凑的加载提示（小号环形指示器 + 文案），用于对话框等窄小区域。
func LoadingRow(text func() string) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(8, 0)).Children(func() {
		LoadingIndicator(15)
		ui.Text(text).Style(MutedTxt)
	})
}

// LogPanel 以等宽小字显示任务日志的最后若干行。
func LogPanel(j *Job) {
	ui.Column().Style(LogBox).Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				for _, line := range TailLines(j.Logs.Get(), 60) {
					ui.Text(line).Style(LogText)
				}
			})
		})
	})
}

// LogSection 渲染可折叠的任务日志：默认收起，点击展开。
func LogSection(open *ui.Signal[bool], j *Job) {
	ui.Show(func() bool { return len(j.Logs.Get()) > 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
				s.Cursor(s.CursorPointer), s.Radius(6), s.AlignSelf(s.Start),
				s.Padding(2, 4),
			).OnClick(func() { open.Update(func(v bool) bool { return !v }) }).Children(func() {
				ui.Icon(IcoTerminal).Style(s.Width(13), s.Height(13), s.TextColor(ColMuted))
				ui.Text(func() string {
					if open.Get() {
						return "收起日志"
					}
					return "查看日志"
				}).Style(MutedTxt)
				ui.Icon(IcoChevronR).Style(
					s.Width(13), s.Height(13), s.TextColor(ColMuted),
					s.When(open.Get, s.Rotate(90)), TransitionRotate,
				)
			})
			ui.Show(open, func() {
				ui.Box().Style(s.Width(s.Fill), TransitionReveal, s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-4))).Children(func() {
					LogPanel(j)
				})
			})
		})
	})
}

// TailLines 返回切片的最后 n 项。
func TailLines(lines []string, n int) []string {
	if len(lines) <= n {
		return lines
	}
	return lines[len(lines)-n:]
}

// LastLogLine 返回最后一条非空日志（裁短用于状态提示）。
func LastLogLine(lines []string) string {
	for i := len(lines) - 1; i >= 0; i-- {
		str := strings.TrimSpace(lines[i])
		str = strings.TrimSpace(strings.TrimLeft(str, "➤→✓•◎↳ "))
		if str != "" {
			r := []rune(str)
			if len(r) > 48 {
				return string(r[:48]) + "…"
			}
			return str
		}
	}
	return ""
}

// StatusLine 显示后台任务的当前状态（运行中 / 错误）。
func StatusLine(j *Job, runningText string) {
	ui.Show(func() bool { return j.Running.Get() }, func() {
		LoadingRow(func() string { return runningText })
	}, func() {
		ui.Show(func() bool { return j.Err.Get() != "" }, func() {
			ui.Text(j.Err).Style(s.FontSize(12.5), s.TextColor(ColBad))
		})
	})
}

// InfoStat 显示一个“标签 + 数值”的统计项，value 可为静态文本或绑定函数。
func InfoStat[V ui.StringValue](label string, value V) {
	ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Text(label).Style(SmallTxt)
		ui.Text(value).Style(s.FontSize(14.5), s.FontWeight(s.Medium), s.TextColor(ColText))
	})
}

// MetricStripCell 渲染汇总条中的一个静态指标格（带语义色细进度条）。
func MetricStripCell(label string, icon *ui.SVG, value, sub string, ratio float64) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(120), s.Padding(14, 16), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(ColMuted))
			}
			ui.Text(label).Style(CardTtl)
		})
		ui.Text(value).Style(CardVal)
		if ratio >= 0 {
			MetricBar(ratio, UsageColor(ratio*100))
		}
		if sub != "" {
			ui.Text(sub).Style(SmallTxt, s.SingleLine(true))
		}
	})
}

// MetricStripCellLive 渲染汇总条中的一个动态绑定指标格（带语义色细进度条）。
func MetricStripCellLive(label string, icon *ui.SVG, value, sub func() string, ratio func() float64) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(120), s.Padding(14, 16), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(ColMuted))
			}
			ui.Text(label).Style(CardTtl)
		})
		ui.Text(value).Style(CardVal).ContentTransition(NumericRoll)
		if ratio != nil {
			MetricBarLive(ratio, func() s.Color { return UsageColor(ratio() * 100) })
		}
		ui.Text(sub).Style(SmallTxt, s.SingleLine(true))
	})
}

// UsageColor 跟随当前主题色，仅在极高占用（>=92%）时切换告警红。
func UsageColor(pct float64) s.Color {
	if pct >= 92 {
		return ColBad
	}
	return ColBrand
}

// HealthColor 跟随当前主题色，仅在极低分（<40）时切换告警红。
func HealthColor(v float64) s.Color {
	if v < 40 {
		return ColBad
	}
	return ColBrand
}

// SubTabItem 描述页面内下划线子页签的一项。
type SubTabItem struct {
	ID    string
	Label string
	Icon  *ui.SVG
}

// SubTabBar 渲染极简底部下划线 Tab 栏（切换时主题色指示线弹簧滑移）。
func SubTabBar(matchID string, tabs []SubTabItem, active *ui.Signal[string]) {
	ui.Row().Style(SubTabBarStyle).Children(func() {
		for _, t := range tabs {
			t := t
			isActive := func() bool { return active.Get() == t.ID }
			ui.Column().Style(SubTabItemStyle).
				OnClick(func() { active.Set(t.ID) }).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
					if t.Icon != nil {
						ui.Icon(t.Icon).Style(SubTabIcon, s.When(isActive, SubTabIconOn))
					}
					ui.Text(t.Label).Style(SubTabLabel, s.When(isActive, SubTabLabelOn))
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(2)).Children(func() {
					ui.Show(isActive, func() {
						ui.Box().Style(
							s.Width(s.Fill), s.Height(2), s.Radius(1), s.Background(ColBrand),
							ui.Animate(&ui.Transition{Match: subTabMatchKey(matchID), Animation: ui.Snappy}),
						)
					})
				})
			})
		}
	})
}

// FDABanner 渲染未授予完全磁盘访问权限时的单行提示条（关闭 / 打开系统设置）。
func FDABanner(dismissed *ui.Signal[bool], onOpen func()) {
	ui.Show(func() bool { return !dismissed.Get() }, func() {
		ui.Row().Style(FDABannerCard).Children(func() {
			ui.Text("开启磁盘访问权限，让 Mole 清理得更彻底，释放更多空间。").Style(
				s.FontSize(12.5), s.TextColor(ColText), s.Grow(1), s.MinWidth(0),
			)
			ui.Button("关闭").Style(FDABannerCloseBtn).OnClick(func() {
				dismissed.Set(true)
			})
			ui.Button("打开系统设置").Style(FDABannerActionBtn).OnClick(onOpen)
		})
	})
}

// CompactIconBtn 渲染带 Tooltip 的小型图标操作按钮。
func CompactIconBtn(icon *ui.SVG, tip string, onClick func()) ui.Element {
	return ui.Box().Style(
		s.Width(24), s.Height(24), s.Radius(5),
		s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(ColChipBg)),
		PressFeedback,
	).Tooltip(tip).Label(tip).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(ColMuted))
	})
}
