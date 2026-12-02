// Package styles holds the theme catalog and shared style tokens.
package styles

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Theme is one selectable palette of the monitor.
type Theme struct {
	Name        string
	Description string
	Canvas      string
	Header      string
	Selection   string
	Divider     string
	Modal       string
	Foreground  string
	Muted       string
	Accent      string
	Green       string
	Red         string
}

// catalog is the ordered list of themes; the first one is the default.
var catalog = []Theme{
	{
		Name:        "tokyonight-night",
		Description: "Tokyo Night",
		Canvas:      "#0f111a",
		Header:      "#161926",
		Selection:   "#1e2538",
		Divider:     "#1f2335",
		Modal:       "#1a1e2e",
		Foreground:  "#d8dee9",
		Muted:       "#565f89",
		Accent:      "#7aa2f7",
		Green:       "#9ece6a",
		Red:         "#f7768e",
	},
	{
		Name:        "catppuccin-mocha",
		Description: "Catppuccin Mocha",
		Canvas:      "#1e1e2e",
		Header:      "#181825",
		Selection:   "#313244",
		Divider:     "#45475a",
		Modal:       "#181825",
		Foreground:  "#cdd6f4",
		Muted:       "#a6adc8",
		Accent:      "#89b4fa",
		Green:       "#a6e3a1",
		Red:         "#f38ba8",
	},
	{
		Name:        "dracula",
		Description: "Dracula",
		Canvas:      "#282a36",
		Header:      "#21222c",
		Selection:   "#44475a",
		Divider:     "#44475a",
		Modal:       "#21222c",
		Foreground:  "#f8f8f2",
		Muted:       "#6272a4",
		Accent:      "#bd93f9",
		Green:       "#50fa7b",
		Red:         "#ff5555",
	},
	{
		Name:        "gruvbox-dark",
		Description: "Gruvbox Dark",
		Canvas:      "#1d2021",
		Header:      "#282828",
		Selection:   "#3c3836",
		Divider:     "#504945",
		Modal:       "#282828",
		Foreground:  "#ebdbb2",
		Muted:       "#928374",
		Accent:      "#83a598",
		Green:       "#b8bb26",
		Red:         "#fb4934",
	},
}

// Themes returns a copy of the catalog in selection order.
func Themes() []Theme {
	out := make([]Theme, len(catalog))
	copy(out, catalog)

	return out
}

// DefaultTheme returns Tokyo Night, the palette the TUI ships with.
func DefaultTheme() Theme {
	return catalog[0]
}

// ThemeByName resolves a theme by its exact name, ignoring surrounding space.
func ThemeByName(name string) (Theme, bool) {
	want := strings.TrimSpace(name)
	for _, theme := range catalog {
		if theme.Name == want {
			return theme, true
		}
	}

	return Theme{}, false
}

// ThemeNames lists the catalog names in order.
func ThemeNames() []string {
	names := make([]string, 0, len(catalog))
	for _, theme := range catalog {
		names = append(names, theme.Name)
	}

	return names
}

// current is the palette the tokens were last built from.
var current Theme

// PlainCells keeps tabs untouched, so rendered rows match the parsed text.
func PlainCells(style lipgloss.Style) lipgloss.Style {
	return style.TabWidth(lipgloss.NoTabConversion)
}

// Border frames an overlay or an unfocused panel.
var Border = lipgloss.NewStyle()

// BorderFocused frames the panel that owns the keyboard.
var BorderFocused = lipgloss.NewStyle()

// Help is the keymap and configuration overlay: the neutral frame, the modal
// background and padding.
var Help = lipgloss.NewStyle()

// Tokens of text that never carries tabs: the layout chrome and the state lines.
var (
	Title        = lipgloss.NewStyle()
	Tab          = lipgloss.NewStyle()
	TabActive    = lipgloss.NewStyle()
	TabSeparator = lipgloss.NewStyle()
	Status       = lipgloss.NewStyle()
	HelpTitle    = lipgloss.NewStyle()
	HelpKey      = lipgloss.NewStyle()
	Placeholder  = lipgloss.NewStyle()
	Spinner      = lipgloss.NewStyle()
	Cursor       = lipgloss.NewStyle()
	Meta         = lipgloss.NewStyle()
	Fail         = lipgloss.NewStyle()
	Good         = lipgloss.NewStyle()
)

// The Plain tokens keep the tabs of the rows they render: endpoints, states and ports.
var (
	TitlePlain     = lipgloss.NewStyle()
	TabPlain       = lipgloss.NewStyle()
	TabActivePlain = lipgloss.NewStyle()
	CursorPlain    = lipgloss.NewStyle()
	MetaPlain      = lipgloss.NewStyle()
	Header         = lipgloss.NewStyle()
	FailPlain      = lipgloss.NewStyle()
	GoodPlain      = lipgloss.NewStyle()
)

// Tokens of the flat chrome: the canvas, the header bands, the one-cell divider
// and the modal overlays.
var (
	Canvas          = lipgloss.NewStyle()
	Text            = lipgloss.NewStyle()
	PanelMeta       = lipgloss.NewStyle()
	FooterMeta      = lipgloss.NewStyle()
	TitleBar        = lipgloss.NewStyle()
	TitleText       = lipgloss.NewStyle()
	VersionText     = lipgloss.NewStyle()
	TabBar          = lipgloss.NewStyle()
	TabControl      = lipgloss.NewStyle()
	SectionTitle    = lipgloss.NewStyle()
	Selection       = lipgloss.NewStyle()
	SelectionMarker = lipgloss.NewStyle()
	StatusBar       = lipgloss.NewStyle()
	StatusModule    = lipgloss.NewStyle()
	StatusText      = lipgloss.NewStyle()
	HintKey         = lipgloss.NewStyle()
	Modal           = lipgloss.NewStyle()
	ModalTitle      = lipgloss.NewStyle()
	ModalHint       = lipgloss.NewStyle()
	Toast           = lipgloss.NewStyle()
	ToastText       = lipgloss.NewStyle()
	ToastIcon       = lipgloss.NewStyle()
	Divider         = lipgloss.NewStyle()
	DividerFocus    = lipgloss.NewStyle()
)

// Chart tokens paint the CPU and memory modules.
var (
	ChartAccent = lipgloss.NewStyle()
	ChartAlt    = lipgloss.NewStyle()
	ChartWarn   = lipgloss.NewStyle()
	ChartBase   = lipgloss.NewStyle()
)

// Apply rebuilds every token from theme and makes it the active palette.
func Apply(theme Theme) {
	current = theme

	canvasColor := lipgloss.Color(theme.Canvas)
	headerColor := lipgloss.Color(theme.Header)
	selectionColor := lipgloss.Color(theme.Selection)
	dividerColor := lipgloss.Color(theme.Divider)
	modalColor := lipgloss.Color(theme.Modal)
	foregroundColor := lipgloss.Color(theme.Foreground)
	mutedColor := lipgloss.Color(theme.Muted)
	accentColor := lipgloss.Color(theme.Accent)
	greenColor := lipgloss.Color(theme.Green)
	redColor := lipgloss.Color(theme.Red)

	Border = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(dividerColor)
	BorderFocused = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accentColor)
	Help = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(dividerColor).
		Background(modalColor).
		Foreground(foregroundColor).
		Padding(1, 2)

	Title = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	Tab = lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor)
	TabActive = lipgloss.NewStyle().Bold(true).Foreground(accentColor).Background(selectionColor)
	TabSeparator = lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor)
	Status = lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor)
	HelpTitle = lipgloss.NewStyle().Bold(true).Foreground(accentColor).Background(modalColor)
	HelpKey = lipgloss.NewStyle().Foreground(greenColor).Background(modalColor)
	Placeholder = lipgloss.NewStyle().Foreground(mutedColor)
	Spinner = lipgloss.NewStyle().Foreground(accentColor)
	Cursor = lipgloss.NewStyle().Foreground(foregroundColor).Background(selectionColor)
	Meta = lipgloss.NewStyle().Foreground(mutedColor)
	Fail = lipgloss.NewStyle().Foreground(redColor)
	Good = lipgloss.NewStyle().Foreground(greenColor)

	TitlePlain = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(accentColor))
	TabPlain = PlainCells(lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor))
	TabActivePlain = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(accentColor).Background(selectionColor))
	CursorPlain = PlainCells(lipgloss.NewStyle().Foreground(foregroundColor).Background(selectionColor))
	MetaPlain = PlainCells(lipgloss.NewStyle().Foreground(mutedColor))
	Header = PlainCells(lipgloss.NewStyle().Foreground(mutedColor))
	FailPlain = PlainCells(lipgloss.NewStyle().Foreground(redColor))
	GoodPlain = PlainCells(lipgloss.NewStyle().Foreground(greenColor))

	Canvas = lipgloss.NewStyle().Background(canvasColor).Foreground(foregroundColor)
	Text = lipgloss.NewStyle().Foreground(foregroundColor)
	PanelMeta = lipgloss.NewStyle().Foreground(mutedColor)
	FooterMeta = lipgloss.NewStyle().Foreground(mutedColor)
	TitleBar = lipgloss.NewStyle().Background(headerColor).Foreground(foregroundColor)
	TitleText = lipgloss.NewStyle().Bold(true).Foreground(accentColor).Background(headerColor)
	VersionText = lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor)
	TabBar = lipgloss.NewStyle().Background(headerColor).Foreground(foregroundColor)
	TabControl = lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor)
	SectionTitle = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	Selection = lipgloss.NewStyle().Foreground(foregroundColor).Background(selectionColor)
	SelectionMarker = lipgloss.NewStyle().Foreground(accentColor).Background(selectionColor)
	StatusBar = lipgloss.NewStyle().Background(headerColor).Foreground(foregroundColor)
	StatusModule = lipgloss.NewStyle().Bold(true).Foreground(accentColor).Background(headerColor)
	StatusText = lipgloss.NewStyle().Foreground(mutedColor).Background(headerColor)
	HintKey = lipgloss.NewStyle().Foreground(greenColor).Background(headerColor)
	Modal = lipgloss.NewStyle().Background(modalColor).Foreground(foregroundColor)
	ModalTitle = lipgloss.NewStyle().Bold(true).Foreground(accentColor).Background(modalColor)
	ModalHint = lipgloss.NewStyle().Foreground(mutedColor).Background(modalColor)
	Toast = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(greenColor).
		Background(modalColor).
		Foreground(foregroundColor).
		Padding(0, 1)
	ToastText = lipgloss.NewStyle().Foreground(foregroundColor).Background(modalColor)
	ToastIcon = lipgloss.NewStyle().Bold(true).Foreground(greenColor).Background(modalColor)
	Divider = lipgloss.NewStyle().Foreground(dividerColor)
	DividerFocus = lipgloss.NewStyle().Foreground(accentColor)

	ChartAccent = lipgloss.NewStyle().Foreground(accentColor)
	ChartAlt = lipgloss.NewStyle().Foreground(greenColor)
	ChartWarn = lipgloss.NewStyle().Foreground(redColor)
	ChartBase = lipgloss.NewStyle().Foreground(mutedColor)
}

// CurrentTheme returns the palette the tokens were last built from.
func CurrentTheme() Theme {
	return current
}

// init paints the tokens with the default palette, so the package renders on load.
func init() {
	Apply(DefaultTheme())
}
