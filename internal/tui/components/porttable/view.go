package porttable

import (
	"errors"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

// View composes the panel header, the column header, the filter line when it is
// active, the visible rows and the footer. It returns exactly height lines and
// every line is clipped or padded to width, so the root can tile it.
func (m Model) View() string {
	if m.height <= 0 {
		return ""
	}

	lines := make([]string, 0, m.height)
	lines = append(lines, m.titleLine())
	lines = append(lines, styles.Header.Render(m.cell(gutter+m.header)))

	if m.filterRows() > 0 {
		lines = append(lines, m.filterLine())
	}

	if line, ok := m.stateLine(); ok {
		lines = append(lines, line)
	} else {
		lines = append(lines, m.bodyRows()...)
	}

	lines = append(lines, m.footerLine())

	return strings.Join(m.fit(lines), "\n")
}

// gutter is the blank first two cells of an unselected row; the selected row
// carries the marker and its separation cell instead.
const gutter = "  "

// titleLine is the panel header: the section title on the left and the scope,
// the row count and the order on the right.
func (m Model) titleLine() string {
	if m.width <= 0 {
		return ""
	}

	left := truncate(panelTitle, m.width)
	row := styles.SectionTitle.Render(left)

	room := m.width - runeLen(left) - 1
	if room <= 0 {
		return padRendered(row, m.width)
	}

	meta := truncate(m.metaText(), room)

	return padRendered(row, m.width-runeLen(meta)) + styles.PanelMeta.Render(meta)
}

// metaText is the right side of the panel header: the tab, how many rows it
// shows and the order.
func (m Model) metaText() string {
	return strings.Join([]string{
		scopeLabel(m.scope),
		countLabel(len(m.rows)),
		"orden: " + m.order.String(),
	}, columnSeparator)
}

// scopeLabel names the tab of the table.
func scopeLabel(scope domain.Scope) string {
	switch scope {
	case domain.ScopeListen:
		return "escuchando"
	case domain.ScopeConnected:
		return "conectadas"
	default:
		return "todas"
	}
}

// countLabel names how many rows the table shows.
func countLabel(count int) string {
	switch count {
	case 0:
		return "sin puertos"
	case 1:
		return "1 puerto"
	default:
		return strconv.Itoa(count) + " puertos"
	}
}

// stateLine is the message that replaces the rows while there is nothing to show.
func (m Model) stateLine() (string, bool) {
	switch {
	case len(m.rows) > 0:
		return "", false
	case m.err == nil && !m.loaded:
		return styles.Meta.Render(m.cell("cargando…")), true
	case errors.Is(m.err, domain.ErrUnavailable), errors.Is(m.err, domain.ErrUnsupported):
		return styles.Fail.Render(m.cell(m.unavailableText())), true
	case m.err != nil:
		return styles.Fail.Render(m.cell("error: " + describeError(m.err))), true
	case m.needle != "":
		return styles.Meta.Render(m.cell("sin coincidencias para el filtro")), true
	default:
		return styles.Meta.Render(m.cell("sin puertos en esta pestaña")), true
	}
}

// unavailableText explains an unusable monitor and names the key that retries.
func (m Model) unavailableText() string {
	hint := " · pulsa " + m.keys.Label(keymap.ActionPortsRefresh) + " para reintentar"

	if errors.Is(m.err, domain.ErrUnsupported) {
		return "sistema no soportado" + hint
	}

	return "monitor no disponible · revisa el acceso a los procesos del sistema" + hint
}

// bodyRows renders the visible window of the table, padded to the body height.
func (m Model) bodyRows() []string {
	height := m.bodyHeight()
	lines := make([]string, 0, height)

	end := min(m.offset+height, len(m.rows))
	for index := m.offset; index < end; index++ {
		lines = append(lines, m.rowLine(index))
	}

	blank := m.cell("")
	for len(lines) < height {
		lines = append(lines, blank)
	}

	return lines
}

// rowLine renders one row with its selection gutter: the marker takes the first
// cell and the whole row keeps the selection background, never reverse video.
func (m Model) rowLine(index int) string {
	if m.width <= 0 {
		return ""
	}

	content := max(m.width-gutterWidth, 0)
	text := padRight(truncate(m.rows[index].text, content), content)

	if index == m.cursor {
		return styles.SelectionMarker.Render(selectionMarker) + styles.Selection.Render(" "+text)
	}

	return gutter + text
}

// filterLine renders the input while it is being edited and the active filter
// otherwise; it is the line that cuts one row from the body.
func (m Model) filterLine() string {
	if !m.editing {
		label := filterLabel
		plain := padRight(truncate(label+textsafe.Sanitize(m.filter), m.width), m.width)
		cut := min(runeLen(label), runeLen(plain))

		return styles.Meta.Render(string([]rune(plain)[:cut])) + styles.Text.Render(string([]rune(plain)[cut:]))
	}

	line := m.input.View()
	if lipgloss.Width(line) > m.width {
		return styles.Meta.Render(m.cell(filterPrompt + textsafe.Sanitize(m.filter)))
	}

	return line + strings.Repeat(" ", max(m.width-lipgloss.Width(line), 0))
}

// footerLine renders the state of the panel on the left and the shortcuts on the
// right, right-aligned while both fit.
func (m Model) footerLine() string {
	return styles.FooterMeta.Render(m.cell(m.footerText()))
}

// footerText lists the notice of the last action or the active failure on the
// left and the current shortcuts on the right.
func (m Model) footerText() string {
	left := m.footerStatus()
	if left == "" {
		return m.footerHints(m.width)
	}

	right := m.footerHints(m.width - runeLen(left) - 1)
	if right == "" {
		return left
	}

	gap := m.width - runeLen(left) - runeLen(right)
	if gap < 1 {
		return left
	}

	return left + strings.Repeat(" ", gap) + right
}

// footerStatus is the left side of the footer: the action in flight, its result
// or the active failure.
func (m Model) footerStatus() string {
	parts := make([]string, 0, 2)

	switch {
	case m.writing:
		parts = append(parts, "enviando señal…")
	case m.notice != "":
		parts = append(parts, m.notice)
	}

	switch {
	case m.actionErr != nil:
		parts = append(parts, "error: "+describeError(m.actionErr))
	case m.err != nil && len(m.rows) > 0:
		parts = append(parts, "error: "+describeError(m.err))
	}

	return strings.Join(parts, columnSeparator)
}

// footerHints is the right side of the footer: the compact list of the panel
// keys. Whole hints are dropped from the tail so a word is never cut in half.
func (m Model) footerHints(available int) string {
	parts := make([]string, 0, 7)

	if m.editing {
		parts = append(parts, m.keys.Label(keymap.ActionFilterApply)+"/"+
			m.keys.Label(keymap.ActionFilterCancel)+": cerrar el filtro")
	}

	parts = append(parts,
		"↑↓ mover",
		m.keys.Label(keymap.ActionPortsSort)+" orden",
		m.keys.Label(keymap.ActionPortsFilter)+" filtro",
		m.keys.Label(keymap.ActionPortsKill)+" kill",
		m.keys.Label(keymap.ActionPortsTerm)+" TERM",
		m.keys.Label(keymap.ActionPortsRefresh)+" refrescar",
	)

	if available <= 0 {
		return ""
	}

	joined := strings.Join(parts, columnSeparator)
	for len(parts) > 1 && runeLen(joined) > available {
		parts = parts[:len(parts)-1]
		joined = strings.Join(parts, columnSeparator)
	}

	if runeLen(joined) > available {
		return ""
	}

	return joined
}

// cell clips and pads plain text to the width of the panel.
func (m Model) cell(text string) string {
	return padRight(truncate(text, m.width), m.width)
}

// fit trims or pads the composed lines to the exact height of the panel.
func (m Model) fit(lines []string) []string {
	if len(lines) > m.height {
		return lines[:m.height]
	}

	blank := m.cell("")
	for len(lines) < m.height {
		lines = append(lines, blank)
	}

	return lines
}

// padRendered fills a rendered fragment with spaces up to width cells.
func padRendered(text string, width int) string {
	if gap := width - lipgloss.Width(text); gap > 0 {
		return text + strings.Repeat(" ", gap)
	}

	return text
}
