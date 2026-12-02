package processtable

import (
	"context"
	"image"
	"os"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/ports"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
)

const (
	snapshotTimeout = 3 * time.Second
	actionTimeout   = 5 * time.Second
	wheelStep       = 3
)

type snapshotMsg struct {
	seq      int
	snapshot domain.SystemSnapshot
	err      error
}

type tickMsg struct{}

type actionMsg struct {
	seq    int
	pid    int
	name   string
	signal domain.Signal
	err    error
}

// Init starts the first system read and the always-on ticker.
func (m Model) Init() tea.Cmd {
	return tea.Batch(loadSystem(m.system, m.seq), m.scheduleTick())
}

// Update applies one message; every read and signal goes through a command.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotMsg:
		m.applySnapshot(msg)
	case tickMsg:
		return m, m.onTick()
	case actionMsg:
		return m, m.applyAction(msg)
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	case tea.MouseClickMsg:
		return m, m.handleClick(msg)
	case tea.MouseWheelMsg:
		return m, m.handleWheel(msg)
	case tea.PasteMsg:
		if m.editing {
			return m, m.updateInput(msg)
		}
	}

	return m, nil
}

func (m Model) scheduleTick() tea.Cmd {
	return tea.Tick(m.interval, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m *Model) onTick() tea.Cmd {
	commands := make([]tea.Cmd, 0, 2)
	if !m.loading {
		commands = append(commands, m.startLoad())
	}
	commands = append(commands, m.scheduleTick())

	return tea.Batch(commands...)
}

func (m *Model) startLoad() tea.Cmd {
	m.seq++
	m.loading = true
	m.err = nil

	return loadSystem(m.system, m.seq)
}

func (m *Model) applySnapshot(msg snapshotMsg) {
	if msg.seq != m.seq {
		return
	}

	m.loading = false
	if msg.err != nil {
		m.err = msg.err

		return
	}

	key := m.selectedKey()
	m.prev = m.snapshot
	m.snapshot = msg.snapshot
	m.report = domain.ComputeCPUUsage(m.prev, m.snapshot)
	m.io = domain.ComputeIOUsage(m.prev, m.snapshot)
	m.loaded = true
	m.err = nil

	m.updateSummary()
	m.rebuildRows()
	m.focusByKey(key)
	m.scrollToCursor()
	m.markRows()
	m.syncSelection()
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.editing {
		return m.handleFilterKey(msg)
	}

	action, ok := m.keys.Match(keymap.ScopeProcesses, msg.String())
	if !ok {
		return nil
	}

	switch action {
	case keymap.ActionProcessesUp:
		m.moveCursor(-1)
	case keymap.ActionProcessesDown:
		m.moveCursor(1)
	case keymap.ActionProcessesPageUp:
		m.moveCursor(-m.bodyHeight())
	case keymap.ActionProcessesPageDown:
		m.moveCursor(m.bodyHeight())
	case keymap.ActionProcessesHome:
		m.moveCursor(-len(m.rows))
	case keymap.ActionProcessesEnd:
		m.moveCursor(len(m.rows))
	case keymap.ActionProcessesToggle:
		m.toggleGroup()
	case keymap.ActionProcessesExpand:
		m.expandGroup()
	case keymap.ActionProcessesCollapse:
		m.collapseGroup()
	case keymap.ActionProcessesSort:
		m.cycleSort()
	case keymap.ActionProcessesFilter:
		return m.startFilter()
	case keymap.ActionProcessesClear:
		m.clearFilter()
	case keymap.ActionProcessesKill:
		return m.startAction(domain.SignalKill)
	case keymap.ActionProcessesTerm:
		return m.startAction(domain.SignalTerm)
	case keymap.ActionProcessesRefresh:
		return m.startLoad()
	}

	return nil
}

func (m *Model) handleFilterKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		return m.closeFilter(false)
	case "esc":
		return m.closeFilter(true)
	}

	return m.updateInput(msg)
}

func (m *Model) closeFilter(clear bool) tea.Cmd {
	m.editing = false
	m.input.Blur()

	if clear {
		m.filter, m.needle = "", ""
		m.input.SetValue("")
	}

	m.rebuildRows()

	return nil
}

func (m *Model) updateInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	m.input, cmd = m.input.Update(msg)
	m.setFilter(m.input.Value())

	return cmd
}

func (m *Model) setFilter(filter string) {
	if m.filter == filter {
		return
	}

	key := m.selectedKey()
	m.filter = filter
	m.needle = strings.ToLower(strings.TrimSpace(filter))
	if m.input.Value() != filter {
		m.input.SetValue(filter)
	}

	m.rebuildRows()
	m.focusByKey(key)
	m.scrollToCursor()
	m.markRows()
	m.syncSelection()
}

func (m *Model) startFilter() tea.Cmd {
	m.editing = true
	m.input.SetValue(m.filter)
	m.input.CursorEnd()
	m.input.Focus()

	m.rebuildRows()

	return nil
}

func (m *Model) clearFilter() {
	if m.filter == "" {
		return
	}

	m.setFilter("")
}

func (m *Model) startAction(signal domain.Signal) tea.Cmd {
	if m.writing || !m.selection.OK {
		return nil
	}

	if !m.selection.IsProcess {
		m.notice = "selecciona un proceso del grupo"

		return nil
	}

	process := m.selection.Process
	if process.PID <= 1 || process.PID == os.Getpid() {
		m.notice = "proceso protegido"

		return nil
	}
	if process.StartTicks == 0 {
		m.notice = "identidad del proceso no verificada"

		return nil
	}

	m.actionSeq++
	m.writing = true
	m.notice = ""
	m.actionErr = nil

	name := strings.TrimSpace(process.Name)
	if name == "" {
		name = "pid " + strconv.Itoa(process.PID)
	}

	return actionCmd(m.monitor, m.actionSeq, process.Ref(), name, signal)
}

func (m *Model) applyAction(msg actionMsg) tea.Cmd {
	if msg.seq != m.actionSeq {
		return nil
	}

	m.writing = false
	if msg.err != nil {
		m.actionErr = msg.err

		return nil
	}

	m.actionErr = nil
	m.notice = noticeOf(msg)

	return m.startLoad()
}

func noticeOf(msg actionMsg) string {
	prefix := "kill -9 enviado a "
	if msg.signal == domain.SignalTerm {
		prefix = "SIGTERM enviado a "
	}

	return prefix + msg.name + " (pid " + strconv.Itoa(msg.pid) + ")"
}

func (m *Model) handleClick(msg tea.MouseClickMsg) tea.Cmd {
	if msg.Button != tea.MouseLeft {
		return nil
	}

	row, ok := m.rowAt(image.Pt(msg.X, msg.Y))
	if !ok {
		return nil
	}

	m.cursor = row
	m.scrollToCursor()
	m.markRows()
	m.syncSelection()

	return nil
}

func (m *Model) handleWheel(msg tea.MouseWheelMsg) tea.Cmd {
	switch msg.Button {
	case tea.MouseWheelUp:
		m.offset -= wheelStep
	case tea.MouseWheelDown:
		m.offset += wheelStep
	default:
		return nil
	}

	m.offset = min(max(m.offset, 0), max(len(m.rows)-m.bodyHeight(), 0))
	m.markRows()

	return nil
}

func loadSystem(system ports.SystemService, seq int) tea.Cmd {
	if system == nil {
		return func() tea.Msg {
			return snapshotMsg{seq: seq, err: domain.ErrUnavailable}
		}
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), snapshotTimeout)
		defer cancel()

		snapshot, err := system.SystemSnapshot(ctx)

		return snapshotMsg{seq: seq, snapshot: snapshot, err: err}
	}
}

func actionCmd(monitor ports.MonitorService, seq int, target domain.ProcessRef, name string, signal domain.Signal) tea.Cmd {
	if monitor == nil {
		return func() tea.Msg {
			return actionMsg{seq: seq, pid: target.PID, name: name, signal: signal, err: domain.ErrUnavailable}
		}
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), actionTimeout)
		defer cancel()

		err := monitor.Kill(ctx, target, signal)

		return actionMsg{seq: seq, pid: target.PID, name: name, signal: signal, err: err}
	}
}
