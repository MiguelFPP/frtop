package processtable

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const columnSeparator = " · "

// View composes the panel header, the CPU and memory lines, the column header,
// the visible rows and the footer.
func (m Model) View() string {
	if m.height <= 0 {
		return ""
	}

	lines := make([]string, 0, m.height)
	lines = append(lines, m.titleLine())
	lines = append(lines, m.cpuLine())
	lines = append(lines, m.memLine())
	lines = append(lines, styles.Header.Render(m.cell(m.headerText())))

	if line, ok := m.stateLine(); ok {
		lines = append(lines, line)
	} else {
		lines = append(lines, m.bodyRows()...)
	}

	if m.filterRows() > 0 {
		lines = append(lines, m.filterLine())
	}

	lines = append(lines, m.footerLine())

	return strings.Join(m.fit(lines), "\n")
}

func (m Model) titleLine() string {
	if m.width <= 0 {
		return ""
	}

	left := truncate("procesos", m.width)
	row := styles.SectionTitle.Render(left)

	room := m.width - len([]rune(left)) - 1
	if room <= 0 {
		return padRendered(row, m.width)
	}

	meta := truncate(m.metaText(), room)

	return padRendered(row, m.width-len([]rune(meta))) + styles.PanelMeta.Render(meta)
}

func (m Model) metaText() string {
	return strings.Join([]string{
		fmt.Sprintf("%d grupos", m.summary.Groups),
		fmt.Sprintf("%d procesos", m.summary.Processes),
		"orden: " + m.order.String(),
	}, columnSeparator)
}

func (m Model) cpuLine() string {
	if m.snapshot.TakenAt.IsZero() {
		return styles.Meta.Render(m.cell("CPU —"))
	}

	total := "—"
	if m.report.HasPrevious {
		total = fmt.Sprintf("%.1f%%", m.report.TotalPercent)
	}

	parts := []string{"CPU " + total}
	if m.report.HasPrevious {
		for index, percent := range m.report.CorePercents {
			if index >= 8 {
				break
			}
			parts = append(parts, fmt.Sprintf("%d:%.0f", index, percent))
		}
	}
	parts = append(parts, fmt.Sprintf("load %.2f %.2f %.2f", m.snapshot.CPU.Load1, m.snapshot.CPU.Load5, m.snapshot.CPU.Load15))

	return styles.Meta.Render(m.cell(strings.Join(parts, "  ")))
}

func (m Model) memLine() string {
	memory := m.snapshot.Memory
	if memory.Total == 0 {
		return styles.Meta.Render(m.cell("RAM —"))
	}

	parts := []string{
		fmt.Sprintf("RAM %.1f%%  %s/%s", memory.UsedPercent(), humanBytesCompact(memory.Used()), humanBytesCompact(memory.Total)),
	}
	if cache := memory.Cache(); cache > 0 {
		parts = append(parts, "cache "+humanBytesCompact(cache))
	}
	if memory.SwapTotal > 0 {
		parts = append(parts, fmt.Sprintf("swap %.1f%%  %s/%s",
			memory.SwapPercent(), humanBytesCompact(memory.SwapUsed()), humanBytesCompact(memory.SwapTotal)))
	}

	return styles.Meta.Render(m.cell(strings.Join(parts, "  ")))
}

func (m Model) headerText() string {
	nameWidth := max(m.width-nameColumnWidth(), emptyNameWidth)

	return padRight(truncate("PROGRAMA / PROCESO", nameWidth), nameWidth) + columnGap +
		padLeft("PRC/PID", prcWidth) + columnGap +
		padLeft("HIL", threadsWidth) + columnGap +
		padLeft("CPU%", cpuWidth) + columnGap +
		padLeft("RAM", ramWidth) + columnGap +
		padLeft("I/O/s", ioWidth)
}

func (m Model) stateLine() (string, bool) {
	switch {
	case len(m.rows) > 0:
		return "", false
	case m.err == nil && !m.loaded:
		return styles.Meta.Render(m.cell("cargando…")), true
	case errors.Is(m.err, domain.ErrUnsupported):
		return styles.Fail.Render(m.cell("sistema no soportado")), true
	case errors.Is(m.err, domain.ErrUnavailable):
		return styles.Fail.Render(m.cell("monitor no disponible · revisa el acceso a /proc · pulsa r para reintentar")), true
	case m.err != nil:
		return styles.Fail.Render(m.cell("error: " + textsafe.Sanitize(m.err.Error()))), true
	case m.needle != "":
		return styles.Meta.Render(m.cell("sin coincidencias para el filtro")), true
	default:
		return styles.Meta.Render(m.cell("sin procesos")), true
	}
}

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

func (m Model) rowLine(index int) string {
	if m.width <= 0 {
		return ""
	}

	content := max(m.width-gutterWidth, 0)
	text := padRight(truncate(m.rows[index].text, content), content)

	if index == m.cursor {
		return styles.SelectionMarker.Render(selectionMark) + styles.Selection.Render(" "+text)
	}

	return gutter + text
}

func (m Model) filterLine() string {
	if !m.editing {
		label := "filtro: "
		plain := padRight(truncate(label+textsafe.Sanitize(m.filter), m.width), m.width)
		cut := min(len([]rune(label)), len([]rune(plain)))

		return styles.Meta.Render(string([]rune(plain)[:cut])) + styles.Text.Render(string([]rune(plain)[cut:]))
	}

	line := m.input.View()
	if lipgloss.Width(line) > m.width {
		return styles.Meta.Render(m.cell(filterPrompt + textsafe.Sanitize(m.filter)))
	}

	return line + strings.Repeat(" ", max(m.width-lipgloss.Width(line), 0))
}

func (m Model) footerLine() string {
	return styles.FooterMeta.Render(m.cell(m.footerText()))
}

func (m Model) footerText() string {
	left := m.footerStatus()
	if left == "" {
		return m.footerHints(m.width)
	}

	right := m.footerHints(m.width - len([]rune(left)) - 1)
	if right == "" {
		return left
	}

	gap := m.width - len([]rune(left)) - len([]rune(right))
	if gap < 1 {
		return left
	}

	return left + strings.Repeat(" ", gap) + right
}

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
		parts = append(parts, "error: "+textsafe.Sanitize(m.actionErr.Error()))
	case m.err != nil && len(m.rows) > 0:
		parts = append(parts, "error: "+textsafe.Sanitize(m.err.Error()))
	}

	return strings.Join(parts, columnSeparator)
}

func (m Model) footerHints(available int) string {
	parts := make([]string, 0, 8)

	if m.editing {
		parts = append(parts, m.keys.Label(keymap.ActionFilterApply)+"/"+
			m.keys.Label(keymap.ActionFilterCancel)+": cerrar")
	}

	parts = append(parts,
		"↑↓ mover",
		m.keys.Label(keymap.ActionProcessesToggle)+" expandir",
		m.keys.Label(keymap.ActionProcessesSort)+" orden",
		m.keys.Label(keymap.ActionProcessesFilter)+" filtro",
		m.keys.Label(keymap.ActionProcessesKill)+" kill",
		m.keys.Label(keymap.ActionProcessesTerm)+" TERM",
		m.keys.Label(keymap.ActionProcessesRefresh)+" refrescar",
	)

	if available <= 0 {
		return ""
	}

	joined := strings.Join(parts, columnSeparator)
	for len(parts) > 1 && len([]rune(joined)) > available {
		parts = parts[:len(parts)-1]
		joined = strings.Join(parts, columnSeparator)
	}

	if len([]rune(joined)) > available {
		return ""
	}

	return joined
}

func (m Model) cell(text string) string {
	return padRight(truncate(text, m.width), m.width)
}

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

func padRendered(text string, width int) string {
	if gap := width - lipgloss.Width(text); gap > 0 {
		return text + strings.Repeat(" ", gap)
	}

	return text
}
