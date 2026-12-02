package processdetail

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const titleText = "detalle"

// View renders exactly height rows: the panel header, the scrollable detail and
// the hints of the pane.
func (m Model) View() string {
	if m.height <= 0 {
		return ""
	}

	lines := make([]string, 0, m.height)
	lines = append(lines, m.titleLine())
	lines = append(lines, fitLines(strings.Split(m.viewport.View(), "\n"), m.bodyHeight())...)
	lines = append(lines, m.footerLine())

	lines = fitLines(lines, m.height)
	for index := range lines {
		lines[index] = padLine(lines[index], m.width)
	}

	return strings.Join(lines, "\n")
}

func (m Model) titleLine() string {
	row := styles.SectionTitle.Render(clipCells(titleText, m.width))

	meta := m.metaLabel()
	gap := m.width - lipgloss.Width(row) - lipgloss.Width(meta)
	if gap < 1 {
		return padLine(row, m.width)
	}

	return row + strings.Repeat(" ", gap) + styles.PanelMeta.Render(meta)
}

func (m Model) metaLabel() string {
	if !m.ok {
		return "sin selección"
	}
	if m.isProcess {
		return fmt.Sprintf("pid %d", m.process.PID)
	}

	return "grupo · " + truncate(textsafe.Sanitize(m.group.Label), max(m.width/2, 8))
}

func (m Model) footerLine() string {
	left := "↑↓ mover" + " · " + "pgup/pgdn página"
	right := m.footerPercent()

	if right == "" {
		return styles.FooterMeta.Render(padLine(left, m.width))
	}

	if lipgloss.Width(left)+1+lipgloss.Width(right) <= m.width {
		gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)

		return styles.FooterMeta.Render(padLine(left+strings.Repeat(" ", gap)+right, m.width))
	}

	return styles.FooterMeta.Render(padLine(left, m.width))
}

func (m Model) footerPercent() string {
	if !m.ok {
		return ""
	}

	return fmt.Sprintf("%.0f%%", m.viewport.ScrollPercent()*100)
}

func fitLines(lines []string, height int) []string {
	if height <= 0 {
		return nil
	}

	out := make([]string, 0, height)
	for index := 0; index < height; index++ {
		line := ""
		if index < len(lines) {
			line = lines[index]
		}
		out = append(out, line)
	}

	return out
}

func padLine(line string, width int) string {
	if width <= 0 {
		return ""
	}

	line = clipCells(line, width)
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
