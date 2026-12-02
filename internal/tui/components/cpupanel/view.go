package cpupanel

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/tui/components/chart"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

// View renders exactly height rows, padding the short sections with blanks.
func (m Model) View() string {
	if m.height <= 0 {
		return ""
	}

	lines := m.lines
	if len(lines) > m.height {
		lines = lines[:m.height]
	}

	out := make([]string, 0, m.height)
	for index := 0; index < m.height; index++ {
		line := ""
		if index < len(lines) {
			line = lines[index]
		}
		out = append(out, padRendered(line, m.width))
	}

	return strings.Join(out, "\n")
}

func (m Model) titleLine() string {
	left := styles.SectionTitle.Render("CPU")
	room := m.width - lipgloss.Width(left) - 1
	if room <= 0 {
		return padRendered(left, m.width)
	}

	meta := truncate(m.metaText(), room)
	gap := m.width - lipgloss.Width(left) - len([]rune(meta))

	return left + strings.Repeat(" ", max(gap, 1)) + styles.PanelMeta.Render(meta)
}

func (m Model) metaText() string {
	processes := 0
	for _, process := range m.snapshot.Processes {
		if !process.KernelThread {
			processes++
		}
	}

	return fmt.Sprintf("%d núcleos · %d procesos · %d tareas", m.snapshot.CPU.NumCPU(), processes, m.taskCount())
}

func (m Model) taskCount() int {
	if tasks := m.snapshot.CPU.Tasks; tasks > 0 {
		return tasks
	}

	count := 0
	for _, process := range m.snapshot.Processes {
		if !process.KernelThread {
			count++
		}
	}

	return count
}

func (m Model) summaryLine() string {
	percent := "—"
	if m.report.HasPrevious {
		percent = fmt.Sprintf("%.1f%%", m.report.TotalPercent)
	}

	parts := []string{"global " + percent}
	if m.report.HasPrevious {
		parts = append(parts,
			fmt.Sprintf("user %.1f%%", m.report.UserPercent),
			fmt.Sprintf("sys %.1f%%", m.report.SystemPercent),
			fmt.Sprintf("iowait %.1f%%", m.report.IOWaitPercent),
			fmt.Sprintf("idle %.1f%%", m.report.IdlePercent),
		)
	}

	return styles.Text.Render(m.clip(strings.Join(parts, " · ")))
}

func (m Model) loadLine() string {
	parts := []string{
		fmt.Sprintf("load %.2f %.2f %.2f", m.snapshot.CPU.Load1, m.snapshot.CPU.Load5, m.snapshot.CPU.Load15),
		fmt.Sprintf("%d/%d tareas", m.snapshot.CPU.Running, m.taskCount()),
		fmt.Sprintf("%d núcleos", m.snapshot.CPU.NumCPU()),
	}

	return styles.Meta.Render(m.clip(strings.Join(parts, " · ")))
}

func (m Model) legendLine() string {
	return styles.Meta.Render(m.clip("historial · últimos 60 s · 0–100 %"))
}

func (m Model) sectionLine(text string) string {
	return styles.Meta.Render(m.clip(text))
}

func (m Model) coreLines() []string {
	count := len(m.snapshot.CPU.Cores)
	if count == 0 {
		return []string{styles.Meta.Render(m.clip("sin núcleos"))}
	}

	columns := 1
	if m.width >= columnsSplit {
		columns = 2
	}

	rows := (count + columns - 1) / columns
	columnWidth := m.width
	if columns == 2 {
		columnWidth = (m.width - len(columnGap)) / 2
	}

	lines := make([]string, 0, rows)
	for row := 0; row < rows; row++ {
		parts := make([]string, 0, columns)
		for column := 0; column < columns; column++ {
			index := row + column*rows
			if index >= count {
				break
			}
			parts = append(parts, m.coreEntry(index, columnWidth))
		}
		lines = append(lines, strings.Join(parts, columnGap))
	}

	return lines
}

func (m Model) coreEntry(index, width int) string {
	const (
		labelWidth   = 5
		percentWidth = 7
	)

	label := fmt.Sprintf("cpu%-2d", index)
	sparkWidth := max(width-labelWidth-1-percentWidth-1, minSparkWidth)

	values := []float64(nil)
	if index < len(m.cores) {
		values = m.cores[index].Values()
	}

	percent := padLeft("—", percentWidth)
	style := styles.Text

	if m.report.HasPrevious && index < len(m.report.CorePercents) {
		value := m.report.CorePercents[index]
		percent = padLeft(fmt.Sprintf("%.1f%%", value), percentWidth)
		style = percentStyle(value)
	}

	line := styles.Meta.Render(label) + " " +
		styles.ChartAccent.Render(chart.Sparkline(values, sparkWidth, 100)) + " " +
		style.Render(percent)

	return padRendered(line, width)
}

func (m Model) topLines() []string {
	groups := m.topGroups()
	if len(groups) == 0 {
		return []string{styles.Meta.Render(m.clip("sin procesos"))}
	}

	const (
		indexWidth = 3
		cpuWidth   = 7
		rssWidth   = 7
		procWidth  = 4
		gaps       = 3
	)

	labelWidth := max(m.width-indexWidth-cpuWidth-rssWidth-procWidth-gaps, 8)
	lines := make([]string, 0, len(groups))

	for index, group := range groups {
		label := padRight(truncate(textsafe.Sanitize(group.Label), labelWidth), labelWidth)
		cpu := padLeft("—", cpuWidth)
		style := styles.Text

		if m.report.HasPrevious {
			value := m.groupCPU(group)
			cpu = padLeft(fmt.Sprintf("%.1f%%", value), cpuWidth)
			style = percentStyle(value)
		}

		line := styles.Meta.Render(fmt.Sprintf("%2d ", index+1)) +
			styles.Text.Render(label) + " " +
			style.Render(cpu) + " " +
			styles.Text.Render(padLeft(humanBytesCompact(group.TotalRSS), rssWidth)) + " " +
			styles.Meta.Render(padLeft(fmt.Sprintf("%dp", group.ProcessCount), procWidth))

		lines = append(lines, padRendered(line, m.width))
	}

	return lines
}

func percentStyle(value float64) lipgloss.Style {
	switch {
	case value >= 80:
		return styles.ChartWarn
	case value >= 50:
		return styles.ChartAccent
	default:
		return styles.Text
	}
}

func (m Model) clip(text string) string {
	return truncate(text, m.width)
}

func padRendered(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(line) > width {
		line = clipCells(line, width)
	}
	if gap := width - lipgloss.Width(line); gap > 0 {
		return line + strings.Repeat(" ", gap)
	}

	return line
}

func clipCells(text string, width int) string {
	if width <= 0 {
		return ""
	}

	var b strings.Builder
	visible := 0
	inEscape := false

	for _, r := range text {
		if r == 0x1b {
			inEscape = true
			b.WriteRune(r)

			continue
		}
		if inEscape {
			b.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}

			continue
		}
		if visible >= width {
			break
		}

		b.WriteRune(r)
		visible++
	}

	return b.String()
}

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}

	runes := []rune(text)
	if len(runes) <= width {
		return text
	}
	if width <= 1 {
		return string(runes[:width])
	}

	return string(runes[:width-1]) + "…"
}

func padLeft(text string, width int) string {
	if gap := width - len([]rune(text)); gap > 0 {
		return strings.Repeat(" ", gap) + text
	}

	return text
}

func padRight(text string, width int) string {
	if gap := width - len([]rune(text)); gap > 0 {
		return text + strings.Repeat(" ", gap)
	}

	return text
}

func humanBytesCompact(size uint64) string {
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)

	switch {
	case size >= gib:
		return fmt.Sprintf("%.1fG", float64(size)/float64(gib))
	case size >= mib:
		return fmt.Sprintf("%.1fM", float64(size)/float64(mib))
	case size >= kib:
		return fmt.Sprintf("%.0fK", float64(size)/float64(kib))
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func clamp(value, low, high int) int {
	if high < low {
		return low
	}
	if value < low {
		return low
	}
	if value > high {
		return high
	}

	return value
}
