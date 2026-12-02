// Package mempanel renders the dedicated memory module.
package mempanel

import (
	"errors"
	"sort"
	"time"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/tui/components/chart"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const (
	defaultWidth  = 80
	defaultHeight = 24

	historySize  = 60
	maxTopGroups = 8
	graphMinRows = 3
	graphMaxRows = 8
)

// Model is the memory module: the current reading, the used/swap history and
// the top programs by RSS.
type Model struct {
	snapshot domain.SystemSnapshot
	used     chart.History
	swap     chart.History
	at       time.Time
	err      error

	lines  []string
	width  int
	height int
}

// New builds an empty module; SetData feeds it on every system snapshot.
func New() Model {
	m := Model{
		used: chart.NewHistory(historySize),
		swap: chart.NewHistory(historySize),
	}
	m.SetBounds(0, 0, defaultWidth, defaultHeight)

	return m
}

// SetBounds stores the full-width area the root gave the module.
func (m *Model) SetBounds(_, _ int, width, height int) {
	m.width, m.height = max(width, 0), max(height, 0)
	m.build()
}

// SetData stores a snapshot and appends it to the history only when it is new.
func (m *Model) SetData(snapshot domain.SystemSnapshot) {
	if snapshot.TakenAt.IsZero() {
		return
	}
	if snapshot.TakenAt.Equal(m.at) {
		m.snapshot = snapshot

		return
	}

	m.at = snapshot.TakenAt
	m.snapshot = snapshot

	memory := snapshot.Memory
	if memory.Total > 0 {
		m.used.Push(memory.UsedPercent())
	}
	if memory.SwapTotal > 0 {
		m.swap.Push(memory.SwapPercent())
	}

	m.build()
}

// SetError stores the last system read error, shown only while there is no
// snapshot to display.
func (m *Model) SetError(err error) {
	if sameError(m.err, err) {
		return
	}

	m.err = err
	m.build()
}

func (m *Model) build() {
	if m.width <= 0 || m.height <= 0 {
		m.lines = nil

		return
	}
	if m.snapshot.Memory.Total == 0 {
		m.lines = []string{m.placeholderLine()}

		return
	}

	lines := make([]string, 0, m.height)
	lines = append(lines, m.titleLine())
	lines = append(lines, m.summaryLine())
	lines = append(lines, m.cacheLine())
	if m.snapshot.Memory.SwapTotal > 0 {
		lines = append(lines, m.swapLine())
	}

	lines = append(lines, m.legendLine())
	for _, row := range chart.Area(m.used.Values(), m.width, m.graphHeight(), 100) {
		lines = append(lines, styles.ChartAlt.Render(row))
	}

	lines = append(lines, "")
	lines = append(lines, m.sectionLine("composición"))
	lines = append(lines, m.compositionLines()...)
	lines = append(lines, "")
	lines = append(lines, m.sectionLine("top programas por rss"))
	lines = append(lines, m.topLines()...)

	m.lines = lines
}

func (m Model) placeholderLine() string {
	switch {
	case m.err == nil:
		return styles.Placeholder.Render("cargando memoria…")
	case errors.Is(m.err, domain.ErrUnsupported):
		return styles.Fail.Render("sistema no soportado")
	case errors.Is(m.err, domain.ErrUnavailable):
		return styles.Fail.Render("monitor no disponible · revisa el acceso a /proc")
	default:
		return styles.Fail.Render("error: " + textsafe.Sanitize(m.err.Error()))
	}
}

func sameError(a, b error) bool {
	switch {
	case a == nil && b == nil:
		return true
	case a == nil || b == nil:
		return false
	default:
		return a.Error() == b.Error()
	}
}

func (m Model) graphHeight() int {
	height := (m.height - 14) / 2

	return clamp(height, graphMinRows, graphMaxRows)
}

func (m Model) topGroups() []domain.ProcessGroup {
	groups := make([]domain.ProcessGroup, 0, len(m.snapshot.Groups))
	for _, group := range m.snapshot.Groups {
		if group.Kind != domain.GroupKernel {
			groups = append(groups, group)
		}
	}

	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].TotalRSS != groups[j].TotalRSS {
			return groups[i].TotalRSS > groups[j].TotalRSS
		}
		if groups[i].TotalSwap != groups[j].TotalSwap {
			return groups[i].TotalSwap > groups[j].TotalSwap
		}

		return groups[i].Label < groups[j].Label
	})

	if len(groups) > maxTopGroups {
		groups = groups[:maxTopGroups]
	}

	return groups
}
