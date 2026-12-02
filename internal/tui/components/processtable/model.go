// Package processtable shows the system processes grouped by program.
package processtable

import (
	"fmt"
	"image"
	"sort"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/ports"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const (
	defaultWidth  = 80
	defaultHeight = 24

	defaultInterval = time.Second

	filterPrompt      = "filtrar: "
	filterPlaceholder = "programa, pid, usuario, cmdline"
	filterCharLimit   = 64

	gutter         = "  "
	gutterWidth    = 2
	selectionMark  = "▏"
	columnGap      = " "
	prcWidth       = 6
	threadsWidth   = 4
	cpuWidth       = 6
	ramWidth       = 8
	ioWidth        = 8
	fixedRows      = 5 // title, cpu, ram, column header, footer
	emptyNameWidth = 8
)

// Deps are the collaborators injected by the root model.
type Deps struct {
	System   ports.SystemService
	Monitor  ports.MonitorService
	Keys     keymap.Registry
	Interval time.Duration
}

// Selection is the row the root model feeds to the detail pane.
type Selection struct {
	Group     domain.ProcessGroup
	Process   domain.Process
	IsProcess bool
	OK        bool
}

// Summary holds the totals the status bar shows.
type Summary struct {
	Groups     int
	Processes  int
	Threads    int
	RSS        uint64
	CPUPercent float64
	HasCPU     bool
	Memory     domain.MemoryStats
}

type sortMode uint8

const (
	sortCPU sortMode = iota
	sortRSS
	sortName
	sortCount

	sortModes = 4
)

func (s sortMode) String() string {
	switch s {
	case sortRSS:
		return "rss"
	case sortName:
		return "nombre"
	case sortCount:
		return "procesos"
	default:
		return "cpu"
	}
}

func (s sortMode) next() sortMode {
	return (s + 1) % sortModes
}

type row struct {
	key       string
	group     domain.ProcessGroup
	process   domain.Process
	isProcess bool
	expanded  bool
	depth     int
	text      string
}

// Model is the process table; every read and signal leaves through a command.
type Model struct {
	system  ports.SystemService
	monitor ports.MonitorService
	keys    keymap.Registry

	interval time.Duration
	prev     domain.SystemSnapshot
	snapshot domain.SystemSnapshot
	report   domain.CPUReport
	io       domain.IOReport
	loaded   bool
	loading  bool
	seq      int
	err      error

	rows     []row
	expanded map[string]bool
	cursor   int
	offset   int
	order    sortMode

	filter  string
	needle  string
	input   textinput.Model
	editing bool

	selection Selection
	summary   Summary

	writing   bool
	actionSeq int
	actionErr error
	notice    string

	width   int
	height  int
	bounds  image.Rectangle
	rowRect []image.Rectangle
}

// New builds the table for the given dependencies.
func New(deps Deps) Model {
	keys := deps.Keys
	if len(keys.All()) == 0 {
		keys = keymap.Default()
	}

	interval := deps.Interval
	if interval <= 0 {
		interval = defaultInterval
	}

	input := textinput.New()
	input.Prompt = filterPrompt
	input.Placeholder = filterPlaceholder
	input.CharLimit = filterCharLimit
	input.SetVirtualCursor(true)

	inputStyles := input.Styles()
	inputStyles.Cursor.Blink = false
	inputStyles.Cursor.Color = styles.DividerFocus.GetForeground()
	inputStyles.Focused.Prompt = styles.Meta
	inputStyles.Focused.Text = styles.Text
	inputStyles.Focused.Placeholder = styles.Placeholder
	inputStyles.Blurred.Prompt = styles.Meta
	inputStyles.Blurred.Text = styles.Text
	inputStyles.Blurred.Placeholder = styles.Placeholder
	input.SetStyles(inputStyles)

	m := Model{
		system:   deps.System,
		monitor:  deps.Monitor,
		keys:     keys,
		interval: interval,
		expanded: make(map[string]bool, 16),
		input:    input,
	}
	m.SetBounds(0, 0, defaultWidth, defaultHeight)

	return m
}

// Loading reports whether a snapshot or a signal is still in flight.
func (m Model) Loading() bool {
	return m.loading || m.writing || (!m.loaded && m.err == nil)
}

// Err returns the failure of the last signal, or the one of the last load.
func (m Model) Err() error {
	if m.actionErr != nil {
		return m.actionErr
	}

	return m.err
}

// CapturesInput reports that the filter input owns the keyboard.
func (m Model) CapturesInput() bool {
	return m.editing
}

// Selection returns the selected row.
func (m Model) Selection() Selection {
	return m.selection
}

// Summary returns the totals of the last good snapshot.
func (m Model) Summary() Summary {
	return m.summary
}

// CPUReport returns the percentages derived from the last two snapshots.
func (m Model) CPUReport() domain.CPUReport {
	return m.report
}

// IOReport returns the I/O rates derived from the last two snapshots.
func (m Model) IOReport() domain.IOReport {
	return m.io
}

// Snapshot returns the last good system snapshot.
func (m Model) Snapshot() domain.SystemSnapshot {
	return m.snapshot
}

// SetBounds places the table in the terminal and recomputes the visible window.
func (m *Model) SetBounds(x, y, width, height int) {
	width, height = max(width, 0), max(height, 0)
	resized := width != m.width || height != m.height

	m.width, m.height = width, height
	m.bounds = image.Rect(x, y, x+width, y+height)
	m.input.SetWidth(max(width-len(filterPrompt)-1, 1))

	if resized {
		m.rebuildRows()
	}

	m.scrollToCursor()
	m.markRows()
}

// rebuildRows filters, sorts and flattens the groups into visible rows.
func (m *Model) rebuildRows() {
	key := m.selectedKey()

	groups := m.filteredGroups()
	m.sortGroups(groups)

	rows := make([]row, 0, len(groups)*2)
	for _, group := range groups {
		expanded := m.expanded[group.ID]
		rows = append(rows, m.groupRow(group, expanded))

		if !expanded {
			continue
		}

		for index, node := range group.Roots {
			rows = m.appendTreeNode(rows, group, node, 1, index == len(group.Roots)-1)
		}
	}

	m.rows = rows
	m.focusByKey(key)
	m.scrollToCursor()
	m.markRows()
	m.syncSelection()
}

func (m Model) filteredGroups() []domain.ProcessGroup {
	groups := make([]domain.ProcessGroup, 0, len(m.snapshot.Groups))

	for _, group := range m.snapshot.Groups {
		if group.Kind == domain.GroupKernel {
			continue
		}
		if m.needle == "" || m.matchGroup(group) {
			groups = append(groups, group)
		}
	}

	return groups
}

func (m Model) matchGroup(group domain.ProcessGroup) bool {
	if strings.Contains(strings.ToLower(group.Label), m.needle) {
		return true
	}
	if strings.Contains(strings.ToLower(group.ID), m.needle) {
		return true
	}

	for _, process := range group.Members {
		if m.matchProcess(process) {
			return true
		}
	}

	return false
}

func (m Model) matchProcess(process domain.Process) bool {
	fields := []string{
		process.Name,
		process.Cmdline,
		process.Exe,
		process.User,
		strconv.Itoa(process.PID),
	}

	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), m.needle) {
			return true
		}
	}

	return false
}

func (m Model) sortGroups(groups []domain.ProcessGroup) {
	sort.SliceStable(groups, func(i, j int) bool {
		left, right := groups[i], groups[j]

		switch m.order {
		case sortRSS:
			if left.TotalRSS != right.TotalRSS {
				return left.TotalRSS > right.TotalRSS
			}
		case sortName:
			if left.Label != right.Label {
				return left.Label < right.Label
			}
		case sortCount:
			if left.ProcessCount != right.ProcessCount {
				return left.ProcessCount > right.ProcessCount
			}
		default:
			if cpu := m.groupCPU(left) - m.groupCPU(right); cpu != 0 {
				return cpu > 0
			}
		}

		if left.TotalRSS != right.TotalRSS {
			return left.TotalRSS > right.TotalRSS
		}

		return left.Label < right.Label
	})
}

func (m Model) groupCPU(group domain.ProcessGroup) float64 {
	if !m.report.HasPrevious {
		return 0
	}

	return m.report.GroupPercents[group.ID]
}

func (m Model) processCPU(process domain.Process) float64 {
	if !m.report.HasPrevious {
		return 0
	}

	return m.report.ProcessPercents[process.Ref()]
}

func (m Model) groupRow(group domain.ProcessGroup, expanded bool) row {
	mark := "▸"
	if expanded {
		mark = "▾"
	}

	name := mark + " " + textsafe.Sanitize(group.Label)
	cpu := "—"
	if m.report.HasPrevious {
		cpu = formatPercent(m.groupCPU(group))
	}

	return row{
		key:      "g:" + group.ID,
		group:    group,
		expanded: expanded,
		text:     m.columns(name, fmt.Sprintf("%dp", group.ProcessCount), group.ThreadCount, cpu, group.TotalRSS, m.groupIOCell(group)),
	}
}

func (m Model) appendTreeNode(rows []row, group domain.ProcessGroup, node domain.GroupNode, depth int, last bool) []row {
	mark := "├"
	if last {
		mark = "└"
	}

	name := strings.Repeat("  ", depth-1) + mark + " " + textsafe.Sanitize(node.Process.Name)
	cpu := "—"
	if m.report.HasPrevious {
		cpu = formatPercent(m.processCPU(node.Process))
	}

	rows = append(rows, row{
		key:       "p:" + strconv.Itoa(node.Process.PID) + ":" + strconv.FormatUint(node.Process.StartTicks, 10),
		group:     group,
		process:   node.Process,
		isProcess: true,
		depth:     depth,
		text:      m.columns(name, strconv.Itoa(node.Process.PID), node.Process.Threads, cpu, node.Process.RSS, m.processIOCell(node.Process)),
	})

	for index, child := range node.Children {
		rows = m.appendTreeNode(rows, group, child, depth+1, index == len(node.Children)-1)
	}

	return rows
}

func (m Model) columns(name, prc string, threads int, cpu string, rss uint64, io string) string {
	nameWidth := max(m.width-nameColumnWidth(), emptyNameWidth)

	return padRight(truncate(name, nameWidth), nameWidth) + columnGap +
		padLeft(truncate(prc, prcWidth), prcWidth) + columnGap +
		padLeft(strconv.Itoa(threads), threadsWidth) + columnGap +
		padLeft(truncate(cpu, cpuWidth), cpuWidth) + columnGap +
		padLeft(humanBytesCompact(rss), ramWidth) + columnGap +
		padLeft(truncate(io, ioWidth), ioWidth)
}

func nameColumnWidth() int {
	return gutterWidth + prcWidth + threadsWidth + cpuWidth + ramWidth + ioWidth + 5*len(columnGap)
}

func (m Model) selectedKey() string {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return ""
	}

	return m.rows[m.cursor].key
}

func (m *Model) focusByKey(key string) {
	if key == "" {
		m.cursor = clamp(m.cursor, 0, max(len(m.rows)-1, 0))

		return
	}

	for index, item := range m.rows {
		if item.key == key {
			m.cursor = index

			return
		}
	}

	m.cursor = clamp(m.cursor, 0, max(len(m.rows)-1, 0))
}

func (m *Model) syncSelection() {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		m.selection = Selection{}

		return
	}

	item := m.rows[m.cursor]
	m.selection = Selection{
		Group:     item.group,
		Process:   item.process,
		IsProcess: item.isProcess,
		OK:        true,
	}
}

func (m *Model) moveCursor(delta int) {
	if len(m.rows) == 0 {
		return
	}

	m.cursor = clamp(m.cursor+delta, 0, len(m.rows)-1)
	m.scrollToCursor()
	m.markRows()
	m.syncSelection()
}

func (m *Model) scrollToCursor() {
	height := m.bodyHeight()
	if height <= 0 {
		m.offset = 0

		return
	}

	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+height {
		m.offset = m.cursor - height + 1
	}

	m.offset = clamp(m.offset, 0, max(len(m.rows)-height, 0))
}

func (m Model) bodyHeight() int {
	return max(m.height-fixedRows-m.filterRows(), 1)
}

func (m Model) filterRows() int {
	if m.editing || m.filter != "" {
		return 1
	}

	return 0
}

func (m *Model) markRows() {
	m.rowRect = m.rowRect[:0]

	top := m.bounds.Min.Y + fixedRows - 1
	for index := 0; index < m.bodyHeight(); index++ {
		m.rowRect = append(m.rowRect, image.Rect(
			m.bounds.Min.X, top+index, m.bounds.Min.X+m.width, top+index+1,
		))
	}
}

func (m Model) rowAt(point image.Point) (int, bool) {
	for index, rect := range m.rowRect {
		if point.In(rect) {
			row := m.offset + index
			if row < len(m.rows) {
				return row, true
			}
		}
	}

	return 0, false
}

func (m *Model) updateSummary() {
	summary := Summary{
		Memory: m.snapshot.Memory,
		HasCPU: m.report.HasPrevious,
	}

	for _, group := range m.snapshot.Groups {
		if group.Kind != domain.GroupKernel {
			summary.Groups++
		}
	}

	for _, process := range m.snapshot.Processes {
		if process.KernelThread {
			continue
		}

		summary.Processes++
		summary.Threads += process.Threads
		summary.RSS += process.RSS
	}

	if m.report.HasPrevious {
		summary.CPUPercent = m.report.TotalPercent
	}

	m.summary = summary
}

func (m *Model) cycleSort() {
	key := m.selectedKey()
	m.order = m.order.next()
	m.rebuildRows()
	m.focusByKey(key)
	m.scrollToCursor()
	m.markRows()
	m.syncSelection()
}

func (m *Model) toggleGroup() {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return
	}

	item := m.rows[m.cursor]
	if item.isProcess {
		return
	}

	m.expanded[item.group.ID] = !m.expanded[item.group.ID]
	m.rebuildRows()
}

func (m *Model) expandGroup() {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return
	}

	item := m.rows[m.cursor]
	if item.isProcess || item.expanded {
		return
	}

	m.expanded[item.group.ID] = true
	m.rebuildRows()
}

func (m *Model) collapseGroup() {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return
	}

	item := m.rows[m.cursor]
	if item.isProcess {
		m.expanded[item.group.ID] = false
		m.rebuildRows()
		m.focusByKey("g:" + item.group.ID)
		m.scrollToCursor()
		m.markRows()
		m.syncSelection()

		return
	}

	if !item.expanded {
		return
	}

	m.expanded[item.group.ID] = false
	m.rebuildRows()
}

func (m Model) groupIOCell(group domain.ProcessGroup) string {
	if !m.io.HasPrevious {
		return "—"
	}

	readable := false
	for _, process := range group.Members {
		if process.HasIO {
			readable = true

			break
		}
	}
	if !readable {
		return "—"
	}

	rate := m.io.GroupRates[group.ID]

	return humanRateCompact(rate.Read + rate.Write)
}

func (m Model) processIOCell(process domain.Process) string {
	if !m.io.HasPrevious || !process.HasIO {
		return "—"
	}

	rate := m.io.ProcessRates[process.Ref()]

	return humanRateCompact(rate.Read + rate.Write)
}

func formatPercent(value float64) string {
	return fmt.Sprintf("%.1f%%", value)
}

func humanRateCompact(bytes float64) string {
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)

	switch {
	case bytes >= gib:
		return fmt.Sprintf("%.1fG/s", bytes/gib)
	case bytes >= mib:
		return fmt.Sprintf("%.1fM/s", bytes/mib)
	case bytes >= kib:
		return fmt.Sprintf("%.0fK/s", bytes/kib)
	default:
		return fmt.Sprintf("%.0fB/s", bytes)
	}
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

func padRight(text string, width int) string {
	if gap := width - len([]rune(text)); gap > 0 {
		return text + strings.Repeat(" ", gap)
	}

	return text
}

func padLeft(text string, width int) string {
	if gap := width - len([]rune(text)); gap > 0 {
		return strings.Repeat(" ", gap) + text
	}

	return text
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
