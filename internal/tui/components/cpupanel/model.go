// Package cpupanel renders the dedicated CPU module.
package cpupanel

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

	historySize   = 60
	maxTopGroups  = 8
	graphMinRows  = 3
	graphMaxRows  = 8
	columnsSplit  = 76
	columnGap     = "   "
	minSparkWidth = 8
)

// Model is the CPU module: the current reading, the history ring and the top
// programs by CPU.
type Model struct {
	snapshot domain.SystemSnapshot
	report   domain.CPUReport
	total    chart.History
	cores    []chart.History
	at       time.Time
	err      error

	lines  []string
	width  int
	height int
}

// New builds an empty module; SetData feeds it on every system snapshot.
func New() Model {
	m := Model{total: chart.NewHistory(historySize)}
	m.SetBounds(0, 0, defaultWidth, defaultHeight)

	return m
}

// SetBounds stores the full-width area the root gave the module.
func (m *Model) SetBounds(_, _ int, width, height int) {
	m.width, m.height = max(width, 0), max(height, 0)
	m.build()
}

// SetData stores a snapshot and appends its percentages to the history only
// when the snapshot is new. The first snapshot has no delta and only primes the
// summary.
func (m *Model) SetData(snapshot domain.SystemSnapshot, report domain.CPUReport) {
	if snapshot.TakenAt.IsZero() {
		return
	}

	if snapshot.TakenAt.Equal(m.at) {
		m.snapshot, m.report = snapshot, report

		return
	}

	m.at = snapshot.TakenAt
	m.snapshot, m.report = snapshot, report

	if report.HasPrevious {
		m.total.Push(report.TotalPercent)
		m.ensureCores(len(report.CorePercents))

		for index, percent := range report.CorePercents {
			m.cores[index].Push(percent)
		}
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

func (m *Model) ensureCores(count int) {
	if len(m.cores) == count {
		return
	}

	cores := make([]chart.History, count)
	for index := range cores {
		cores[index] = chart.NewHistory(historySize)
	}

	m.cores = cores
}

func (m *Model) build() {
	if m.width <= 0 || m.height <= 0 {
		m.lines = nil

		return
	}
	if m.snapshot.TakenAt.IsZero() {
		m.lines = []string{m.placeholderLine()}

		return
	}

	lines := make([]string, 0, m.height)
	lines = append(lines, m.titleLine())
	lines = append(lines, m.summaryLine())
	lines = append(lines, m.loadLine())
	lines = append(lines, m.legendLine())

	for _, row := range chart.Area(m.total.Values(), m.width, m.graphHeight(), 100) {
		lines = append(lines, styles.ChartAccent.Render(row))
	}

	lines = append(lines, "")
	lines = append(lines, m.sectionLine("núcleos"))
	lines = append(lines, m.coreLines()...)
	lines = append(lines, "")
	lines = append(lines, m.sectionLine("top programas"))
	lines = append(lines, m.topLines()...)

	m.lines = lines
}

func (m Model) placeholderLine() string {
	switch {
	case m.err == nil:
		return styles.Placeholder.Render("cargando CPU…")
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
	height := (m.height - 11) / 2

	return clamp(height, graphMinRows, graphMaxRows)
}

// topGroups returns the user groups ordered by current CPU, falling back to RSS
// before the first delta is available.
func (m Model) topGroups() []domain.ProcessGroup {
	groups := make([]domain.ProcessGroup, 0, len(m.snapshot.Groups))
	for _, group := range m.snapshot.Groups {
		if group.Kind != domain.GroupKernel {
			groups = append(groups, group)
		}
	}

	sort.SliceStable(groups, func(i, j int) bool {
		left, right := m.groupCPU(groups[i]), m.groupCPU(groups[j])
		if left != right {
			return left > right
		}
		if groups[i].TotalRSS != groups[j].TotalRSS {
			return groups[i].TotalRSS > groups[j].TotalRSS
		}

		return groups[i].Label < groups[j].Label
	})

	if len(groups) > maxTopGroups {
		groups = groups[:maxTopGroups]
	}

	return groups
}

func (m Model) groupCPU(group domain.ProcessGroup) float64 {
	if !m.report.HasPrevious {
		return 0
	}

	return m.report.GroupPercents[group.ID]
}
