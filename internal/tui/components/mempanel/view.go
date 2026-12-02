package mempanel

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
	left := styles.SectionTitle.Render("Memoria")
	room := m.width - lipgloss.Width(left) - 1
	if room <= 0 {
		return padRendered(left, m.width)
	}

	meta := truncate(m.metaText(), room)
	gap := m.width - lipgloss.Width(left) - len([]rune(meta))

	return left + strings.Repeat(" ", max(gap, 1)) + styles.PanelMeta.Render(meta)
}

func (m Model) metaText() string {
	parts := []string{humanBytesCompact(m.snapshot.Memory.Total) + " total"}
	if m.snapshot.Memory.SwapTotal > 0 {
		parts = append(parts, "swap "+humanBytesCompact(m.snapshot.Memory.SwapTotal))
	}

	return strings.Join(parts, " · ")
}

func (m Model) summaryLine() string {
	memory := m.snapshot.Memory
	line := fmt.Sprintf("usada %.1f%% · %s / %s · disponible %s",
		memory.UsedPercent(),
		humanBytesCompact(memory.Used()),
		humanBytesCompact(memory.Total),
		humanBytesCompact(memory.Available),
	)

	return styles.Text.Render(m.clip(line))
}

func (m Model) cacheLine() string {
	memory := m.snapshot.Memory
	parts := []string{
		"cache " + humanBytesCompact(memory.Cache()),
		"buffers " + humanBytesCompact(memory.Buffers),
		"dirty " + humanBytesCompact(memory.Dirty),
		"writeback " + humanBytesCompact(memory.Writeback),
	}

	return styles.Meta.Render(m.clip(strings.Join(parts, " · ")))
}

func (m Model) swapLine() string {
	memory := m.snapshot.Memory
	line := fmt.Sprintf("swap %.1f%% · %s / %s",
		memory.SwapPercent(),
		humanBytesCompact(memory.SwapUsed()),
		humanBytesCompact(memory.SwapTotal),
	)

	return styles.Meta.Render(m.clip(line))
}

func (m Model) legendLine() string {
	return styles.Meta.Render(m.clip("historial · últimos 60 s · 0–100 %"))
}

func (m Model) sectionLine(text string) string {
	return styles.Meta.Render(m.clip(text))
}

func (m Model) compositionLines() []string {
	memory := m.snapshot.Memory
	used := memory.Used()
	cache := memory.Cache()
	buffers := memory.Buffers
	free := uint64(0)
	if used+cache+buffers < memory.Total {
		free = memory.Total - used - cache - buffers
	}

	bar := chart.Stack([]float64{
		float64(used),
		float64(cache),
		float64(buffers),
		float64(free),
	}, m.width)

	line := styles.ChartAccent.Render(bar.Parts[0]) +
		styles.ChartAlt.Render(bar.Parts[1]) +
		styles.ChartBase.Render(bar.Parts[2]) +
		styles.Text.Render(bar.Parts[3]) +
		styles.ChartBase.Render(bar.Empty)

	legend := styles.ChartAccent.Render("usada "+humanBytesCompact(used)) + " · " +
		styles.ChartAlt.Render("cache "+humanBytesCompact(cache)) + " · " +
		styles.ChartBase.Render("buffers "+humanBytesCompact(buffers)) + " · " +
		styles.Text.Render("libre "+humanBytesCompact(free))

	return []string{padRendered(line, m.width), padRendered(legend, m.width)}
}

func (m Model) topLines() []string {
	groups := m.topGroups()
	if len(groups) == 0 {
		return []string{styles.Meta.Render(m.clip("sin procesos"))}
	}

	const (
		indexWidth = 3
		rssWidth   = 7
		procWidth  = 4
		swapWidth  = 7
		gaps       = 3
	)

	labelWidth := max(m.width-indexWidth-rssWidth-procWidth-swapWidth-gaps, 8)
	lines := make([]string, 0, len(groups))

	for index, group := range groups {
		label := padRight(truncate(textsafe.Sanitize(group.Label), labelWidth), labelWidth)
		line := styles.Meta.Render(fmt.Sprintf("%2d ", index+1)) +
			styles.Text.Render(label) + " " +
			styles.Text.Render(padLeft(humanBytesCompact(group.TotalRSS), rssWidth)) + " " +
			styles.Meta.Render(padLeft(fmt.Sprintf("%dp", group.ProcessCount), procWidth)) + " " +
			styles.Meta.Render(padLeft(humanBytesCompact(group.TotalSwap), swapWidth))

		lines = append(lines, padRendered(line, m.width))
	}

	return lines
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
