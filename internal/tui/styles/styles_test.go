package styles

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestCatalog(t *testing.T) {
	t.Parallel()

	names := ThemeNames()
	if len(names) != len(Themes()) || len(names) == 0 {
		t.Fatalf("ThemeNames() = %v", names)
	}
	if names[0] != DefaultTheme().Name {
		t.Errorf("the first theme %q must be the default", names[0])
	}

	for _, theme := range Themes() {
		resolved, ok := ThemeByName(" " + theme.Name + " ")
		if !ok || resolved != theme {
			t.Errorf("ThemeByName(%q) = %+v, %v", theme.Name, resolved, ok)
		}
	}
}

func TestThemeByNameRejectsUnknown(t *testing.T) {
	t.Parallel()

	if _, ok := ThemeByName("nope"); ok {
		t.Error("ThemeByName must reject an unknown name")
	}
}

func TestApplyBuildsTokens(t *testing.T) {
	t.Parallel()

	theme := Themes()[1]
	Apply(theme)

	if CurrentTheme() != theme {
		t.Errorf("CurrentTheme() = %+v, want %+v", CurrentTheme(), theme)
	}
	if got := Border.GetBorderStyle().Top; got == "" {
		t.Error("Border must be framed")
	}
	if plain := CursorPlain.Render("x"); plain == "" {
		t.Error("CursorPlain must render")
	}

	Apply(DefaultTheme())
}

func TestApplyBuildsTheRedesignTokens(t *testing.T) {
	theme, ok := ThemeByName("dracula")
	if !ok {
		t.Fatalf("ThemeByName(%q) not found", "dracula")
	}

	Apply(theme)
	t.Cleanup(func() { Apply(DefaultTheme()) })

	fills := []struct {
		name string
		got  lipgloss.Style
		fg   string
		bg   string
	}{
		{name: "Canvas", got: Canvas, bg: theme.Canvas},
		{name: "Text", got: Text, fg: theme.Foreground},
		{name: "PanelMeta", got: PanelMeta, fg: theme.Muted},
		{name: "FooterMeta", got: FooterMeta, fg: theme.Muted},
		{name: "TitleBar", got: TitleBar, bg: theme.Header},
		{name: "TitleText", got: TitleText, fg: theme.Accent, bg: theme.Header},
		{name: "VersionText", got: VersionText, fg: theme.Muted, bg: theme.Header},
		{name: "TabBar", got: TabBar, bg: theme.Header},
		{name: "TabControl", got: TabControl, fg: theme.Muted, bg: theme.Header},
		{name: "SectionTitle", got: SectionTitle, fg: theme.Accent},
		{name: "Selection", got: Selection, fg: theme.Foreground, bg: theme.Selection},
		{name: "SelectionMarker", got: SelectionMarker, fg: theme.Accent, bg: theme.Selection},
		{name: "StatusBar", got: StatusBar, bg: theme.Header},
		{name: "StatusModule", got: StatusModule, fg: theme.Accent, bg: theme.Header},
		{name: "StatusText", got: StatusText, fg: theme.Muted, bg: theme.Header},
		{name: "HintKey", got: HintKey, fg: theme.Green, bg: theme.Header},
		{name: "Modal", got: Modal, bg: theme.Modal},
		{name: "ModalTitle", got: ModalTitle, fg: theme.Accent, bg: theme.Modal},
		{name: "ModalHint", got: ModalHint, fg: theme.Muted, bg: theme.Modal},
		{name: "Toast", got: Toast, bg: theme.Modal},
		{name: "ToastText", got: ToastText, fg: theme.Foreground, bg: theme.Modal},
		{name: "ToastIcon", got: ToastIcon, fg: theme.Green, bg: theme.Modal},
		{name: "Divider", got: Divider, fg: theme.Divider},
		{name: "DividerFocus", got: DividerFocus, fg: theme.Accent},
		{name: "ChartAccent", got: ChartAccent, fg: theme.Accent},
		{name: "ChartAlt", got: ChartAlt, fg: theme.Green},
		{name: "ChartWarn", got: ChartWarn, fg: theme.Red},
		{name: "ChartBase", got: ChartBase, fg: theme.Muted},
	}

	for _, tc := range fills {
		if tc.fg != "" && tc.got.GetForeground() != lipgloss.Color(tc.fg) {
			t.Errorf("%s foreground = %v, want %s", tc.name, tc.got.GetForeground(), tc.fg)
		}
		if tc.bg != "" && tc.got.GetBackground() != lipgloss.Color(tc.bg) {
			t.Errorf("%s background = %v, want %s", tc.name, tc.got.GetBackground(), tc.bg)
		}
	}

	if Selection.GetReverse() {
		t.Error("Selection must not use reverse video")
	}
	if got := Toast.GetBorderStyle().Top; got == "" {
		t.Error("Toast must be framed")
	}
	if got := BorderFocused.GetBorderStyle().Top; got == "" {
		t.Error("BorderFocused must be framed")
	}
	if got := Border.GetBorderStyle().Top; got != lipgloss.RoundedBorder().Top {
		t.Errorf("Border top = %q, want the rounded border", got)
	}
}
