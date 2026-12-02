// Package processdetail shows the selected group tree or process.
package processdetail

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/ports"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const (
	defaultWidth  = 80
	defaultHeight = 24

	footerRows = 1
	minBody    = 1

	threadTimeout = 3 * time.Second
	maxCmdline    = 6
)

// Data is the selection, the CPU report and the snapshot time the root model
// feeds the pane.
type Data struct {
	Group      domain.ProcessGroup
	Process    domain.Process
	IsProcess  bool
	OK         bool
	Report     domain.CPUReport
	SnapshotAt time.Time
}

type threadsMsg struct {
	seq     int
	threads []domain.ThreadInfo
	err     error
}

// Model is the read-only detail of the selected group or process.
type Model struct {
	keys   keymap.Registry
	system ports.SystemService

	group     domain.ProcessGroup
	process   domain.Process
	isProcess bool
	ok        bool
	report    domain.CPUReport

	viewport viewport.Model
	lines    []string
	cache    string

	threads        []domain.ThreadInfo
	threadsErr     error
	threadReport   domain.ThreadReport
	threadTotal    uint64
	pendingTotal   uint64
	pendingNCPU    int
	threadStarted  bool
	loadingThreads bool
	threadSeq      int
	loadAt         time.Time

	width  int
	height int
}

// New builds an empty pane; a zero registry falls back to the defaults.
func New(keys keymap.Registry, system ports.SystemService) Model {
	if len(keys.All()) == 0 {
		keys = keymap.Default()
	}

	m := Model{
		keys:     keys,
		system:   system,
		viewport: viewport.New(),
	}
	m.viewport.FillHeight = true
	m.viewport.MouseWheelEnabled = true
	m.viewport.SoftWrap = false
	m.SetBounds(0, 0, defaultWidth, defaultHeight)

	return m
}

// SetBounds stores the size the root gave the pane.
func (m *Model) SetBounds(x, y, width, height int) {
	m.width, m.height = max(width, 0), max(height, 0)
	m.viewport.SetWidth(m.width)
	m.viewport.SetHeight(m.bodyHeight())
	m.viewport.SetYOffset(m.viewport.YOffset())
	m.rebuild()
}

// Update applies one message: keys and the wheel move the viewport, and the
// thread read stores its result.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		m.handleKey(msg)

		return m, nil
	case tea.MouseWheelMsg:
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)

		return m, cmd
	case threadsMsg:
		if msg.seq != m.threadSeq {
			return m, nil
		}

		m.loadingThreads = false
		if msg.err != nil {
			m.threadsErr = msg.err
			m.rebuild()

			return m, nil
		}

		m.threadsErr = nil
		m.threadReport = domain.ComputeThreadUsage(m.threads, msg.threads, m.threadTotal, m.pendingTotal, m.pendingNCPU)
		m.threads = msg.threads
		if m.pendingTotal > 0 {
			m.threadTotal = m.pendingTotal
		}
		m.rebuild()

		return m, nil
	}

	return m, nil
}

// SetData updates the selection and the CPU report. It returns a thread read
// when the selected process has a new system snapshot.
func (m *Model) SetData(data Data) tea.Cmd {
	key := selectionKey(data)
	changed := key != m.cache

	m.group = data.Group
	m.process = data.Process
	m.isProcess = data.IsProcess
	m.ok = data.OK
	m.report = data.Report
	m.cache = key

	offset := m.viewport.YOffset()
	if changed {
		offset = 0
		m.threads = nil
		m.threadsErr = nil
		m.threadReport = domain.ThreadReport{}
		m.threadTotal = 0
		m.pendingTotal = 0
		m.pendingNCPU = 0
		m.threadStarted = false
		m.loadingThreads = false
		m.loadAt = time.Time{}
		m.threadSeq++
	}

	m.rebuild()
	m.viewport.SetYOffset(offset)

	if !data.OK || !data.IsProcess || m.system == nil || m.loadingThreads {
		return nil
	}
	if m.threadStarted && (data.SnapshotAt.IsZero() || data.SnapshotAt.Equal(m.loadAt)) {
		return nil
	}

	m.threadStarted = true
	m.loadAt = data.SnapshotAt
	m.pendingTotal = data.Report.CurTotalTicks
	m.pendingNCPU = data.Report.NCpu
	m.threadSeq++
	m.loadingThreads = true
	m.threadsErr = nil

	return loadThreads(m.system, m.threadSeq, data.Process.Ref())
}

func (m *Model) handleKey(msg tea.KeyPressMsg) {
	action, ok := m.keys.Match(keymap.ScopeInspector, msg.String())
	if !ok {
		return
	}

	step := 1
	switch action {
	case keymap.ActionInspectorUp:
		m.viewport.ScrollUp(step)
	case keymap.ActionInspectorDown:
		m.viewport.ScrollDown(step)
	case keymap.ActionInspectorPageUp:
		m.viewport.PageUp()
	case keymap.ActionInspectorPageDown:
		m.viewport.PageDown()
	case keymap.ActionInspectorHome:
		m.viewport.GotoTop()
	case keymap.ActionInspectorEnd:
		m.viewport.GotoBottom()
	}
}

func (m *Model) rebuild() {
	if !m.ok {
		m.lines = []string{styles.Placeholder.Render("selecciona un grupo o un proceso")}
		m.viewport.SetContent(strings.Join(m.lines, "\n"))

		return
	}

	if m.isProcess {
		m.lines = m.processLines()
	} else {
		m.lines = m.groupLines()
	}

	m.viewport.SetContent(strings.Join(m.lines, "\n"))
}

func (m Model) groupLines() []string {
	group := m.group
	lines := make([]string, 0, 16+len(group.Members))

	cpu := "—"
	if m.report.HasPrevious {
		cpu = fmt.Sprintf("%.1f%%", m.report.GroupPercents[group.ID])
	}

	lines = append(lines,
		fmt.Sprintf("%d procesos · %d hilos · tipo %s", group.ProcessCount, group.ThreadCount, group.Kind),
		fmt.Sprintf("cpu %s · rss %s · swap %s", cpu, humanBytesCompact(group.TotalRSS), humanBytesCompact(group.TotalSwap)),
		"",
		styles.MetaPlain.Render("árbol del grupo"),
	)

	for index, root := range group.Roots {
		lines = append(lines, m.treeLines(root, 0, index == len(group.Roots)-1)...)
	}

	return lines
}

func (m Model) treeLines(node domain.GroupNode, depth int, last bool) []string {
	mark := "├"
	if last {
		mark = "└"
	}
	if depth == 0 {
		mark = "●"
	}

	process := node.Process
	cpu := "—"
	if m.report.HasPrevious {
		cpu = fmt.Sprintf("%.0f%%", m.report.ProcessPercents[process.Ref()])
	}

	prefix := strings.Repeat("  ", depth) + mark + " "
	pid := strconv.Itoa(process.PID)
	threads := strconv.Itoa(process.Threads) + "t"
	rss := humanBytesCompact(process.RSS)
	nameWidth := max(m.width-len([]rune(prefix))-len(pid)-len(cpu)-len(rss)-len(threads)-5, 8)
	name := truncate(textsafe.Sanitize(process.Name), nameWidth)

	line := prefix + pid + " " + name + "  " + cpu + " " + rss + " " + threads

	lines := []string{line}
	for index, child := range node.Children {
		lines = append(lines, m.treeLines(child, depth+1, index == len(node.Children)-1)...)
	}

	return lines
}

func (m Model) processLines() []string {
	process := m.process
	cpu := "—"
	if m.report.HasPrevious {
		cpu = fmt.Sprintf("%.1f%%", m.report.ProcessPercents[process.Ref()])
	}

	lines := []string{
		"nombre: " + processLabel(process),
		fmt.Sprintf("pid %d · ppid %d · usuario %s · estado %s",
			process.PID, process.PPID, userLabel(process), process.State.Short()),
		fmt.Sprintf("cpu %s · rss %s · swap %s · hilos %d",
			cpu, humanBytes(process.RSS), humanBytes(process.Swap), process.Threads),
	}

	if !process.StartedAt.IsZero() {
		lines = append(lines, "inicio: "+process.StartedAt.Format("2006-01-02 15:04:05"))
	}
	if process.Exe != "" {
		lines = append(lines, "exe: "+truncate(textsafe.Sanitize(process.Exe), max(m.width-5, 8)))
	}
	if process.Cgroup != "" {
		lines = append(lines, "cgroup: "+truncate(textsafe.Sanitize(process.Cgroup), max(m.width-8, 8)))
	}

	lines = append(lines, "")
	lines = append(lines, m.cmdlineLines(process.Cmdline)...)
	lines = append(lines, "")
	lines = append(lines, styles.MetaPlain.Render(m.threadsTitle()))

	switch {
	case m.loadingThreads && len(m.threads) == 0:
		lines = append(lines, styles.MetaPlain.Render("cargando hilos…"))
	case m.threadsErr != nil:
		lines = append(lines, styles.FailPlain.Render("error: "+textsafe.Sanitize(m.threadsErr.Error())))
	case len(m.threads) == 0:
		lines = append(lines, styles.MetaPlain.Render("sin hilos"))
	default:
		for _, thread := range m.threads {
			name := truncate(textsafe.Sanitize(thread.Name), max(m.width-24, 8))
			cpu := "—"
			if m.threadReport.HasPrevious {
				if percent, ok := m.threadReport.Percents[thread.Ref()]; ok {
					cpu = fmt.Sprintf("%.1f%%", percent)
				}
			}

			lines = append(lines, fmt.Sprintf("tid %d  %s  %s  cpu %s",
				thread.TID, name, thread.State.Short(), cpu))
		}
	}

	return lines
}

func (m Model) threadsTitle() string {
	title := fmt.Sprintf("hilos (%d)", len(m.threads))
	if m.loadingThreads && len(m.threads) > 0 {
		title += " · actualizando…"
	}

	return title
}

func (m Model) cmdlineLines(cmdline string) []string {
	cmdline = textsafe.Sanitize(strings.TrimSpace(cmdline))
	if cmdline == "" {
		return []string{styles.MetaPlain.Render("cmdline: -")}
	}

	width := max(m.width-9, 16)
	words := strings.Fields(cmdline)
	lines := make([]string, 0, maxCmdline)
	current := ""

	for _, word := range words {
		switch {
		case current == "":
			current = word
		case len([]rune(current))+1+len([]rune(word)) <= width:
			current += " " + word
		default:
			lines = append(lines, "cmdline: "+truncate(current, width))
			current = word
			if len(lines) == maxCmdline-1 {
				break
			}
		}
	}
	if len(lines) < maxCmdline && current != "" {
		lines = append(lines, "cmdline: "+truncate(current, width))
	}
	if len(lines) == maxCmdline {
		lines[maxCmdline-1] = truncate(lines[maxCmdline-1], width+9)
	}

	return lines
}

func (m Model) bodyHeight() int {
	return max(m.height-footerRows-1, minBody)
}

func selectionKey(data Data) string {
	if !data.OK {
		return ""
	}
	if !data.IsProcess {
		return "g:" + data.Group.ID
	}

	return "p:" + strconv.Itoa(data.Process.PID) + ":" + strconv.FormatUint(data.Process.StartTicks, 10)
}

func loadThreads(system ports.SystemService, seq int, ref domain.ProcessRef) tea.Cmd {
	if system == nil {
		return nil
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), threadTimeout)
		defer cancel()

		threads, err := system.Threads(ctx, ref)

		return threadsMsg{seq: seq, threads: threads, err: err}
	}
}

func processLabel(process domain.Process) string {
	if name := strings.TrimSpace(textsafe.Sanitize(process.Name)); name != "" {
		return name
	}

	return "pid " + strconv.Itoa(process.PID)
}

func userLabel(process domain.Process) string {
	if user := strings.TrimSpace(textsafe.Sanitize(process.User)); user != "" {
		return user
	}

	return "-"
}

func humanBytes(size uint64) string {
	const (
		kib = 1024
		mib = 1024 * kib
		gib = 1024 * mib
	)

	switch {
	case size >= gib:
		return fmt.Sprintf("%.1f GiB", float64(size)/float64(gib))
	case size >= mib:
		return fmt.Sprintf("%.1f MiB", float64(size)/float64(mib))
	case size >= kib:
		return fmt.Sprintf("%.1f KiB", float64(size)/float64(kib))
	default:
		return fmt.Sprintf("%d B", size)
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
		return fmt.Sprintf("%.0fM", float64(size)/float64(mib))
	case size >= kib:
		return fmt.Sprintf("%.0fK", float64(size)/float64(kib))
	default:
		return fmt.Sprintf("%dB", size)
	}
}
