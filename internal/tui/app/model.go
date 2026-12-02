// Package app holds the root Bubble Tea model of the TUI.
package app

import (
	"image"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/config"
	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/ports"
	"github.com/MiguelFPP/frtop/internal/tui/components/cpupanel"
	"github.com/MiguelFPP/frtop/internal/tui/components/inspector"
	"github.com/MiguelFPP/frtop/internal/tui/components/mempanel"
	"github.com/MiguelFPP/frtop/internal/tui/components/porttable"
	"github.com/MiguelFPP/frtop/internal/tui/components/processdetail"
	"github.com/MiguelFPP/frtop/internal/tui/components/processtable"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const (
	defaultWidth  = 80
	defaultHeight = 24

	minWidth  = 40
	minHeight = 10

	headerRows = 2
	footerRows = 1

	minTable      = 40
	tablePercent  = 62
	minInspector  = 24
	splitStep     = 2
	toastTTL      = 3 * time.Second
	toastPrefix   = "aviso: "
	tabSeparator  = "│"
	resetStyle    = "\x1b[m"
	borderSide    = 1
	helpPadding   = 2
	overlayChrome = 2 * (borderSide + helpPadding)
)

// Tab is one top-level section of the TUI; each one filters the same table.
type Tab uint8

const (
	ProcessesTab Tab = iota
	CPUTab
	MemoryTab
	ListenTab
	ConnectedTab
	AllTab

	tabCount = 6
)

// tabLabels are the rendered labels, shared by the tab row and its hit-testing.
var tabLabels = [tabCount]string{
	ProcessesTab: " 1 Procesos ",
	CPUTab:       " 2 CPU ",
	MemoryTab:    " 3 RAM ",
	ListenTab:    " 4 Listen ",
	ConnectedTab: " 5 Conn ",
	AllTab:       " 6 Todas ",
}

func (t Tab) String() string {
	if t >= tabCount {
		return strings.TrimSpace(tabLabels[ListenTab])
	}

	return strings.TrimSpace(tabLabels[t])
}

// IsProcesses reports whether the tab shows the process table.
func (t Tab) IsProcesses() bool {
	return t == ProcessesTab
}

// IsCPU reports whether the tab shows the dedicated CPU module.
func (t Tab) IsCPU() bool {
	return t == CPUTab
}

// IsMemory reports whether the tab shows the dedicated memory module.
func (t Tab) IsMemory() bool {
	return t == MemoryTab
}

// IsSystem reports whether the tab is one of the dedicated system modules.
func (t Tab) IsSystem() bool {
	return t.IsCPU() || t.IsMemory()
}

// IsPorts reports whether the tab shows the socket table.
func (t Tab) IsPorts() bool {
	return t == ListenTab || t == ConnectedTab || t == AllTab
}

// IsFullWidth reports whether the tab uses the whole body, without a split.
func (t Tab) IsFullWidth() bool {
	return t.IsSystem()
}

// Scope is the filter the tab applies to the socket table.
func (t Tab) Scope() domain.Scope {
	switch t {
	case ConnectedTab:
		return domain.ScopeConnected
	case AllTab:
		return domain.ScopeAll
	default:
		return domain.ScopeListen
	}
}

// Focus is the panel that receives the keyboard.
type Focus uint8

const (
	FocusTable Focus = iota
	FocusInspector
)

// Deps are the collaborators injected by the composition root. Keys carries the
// user keymap; an empty registry falls back to the built-in defaults.
type Deps struct {
	Config  config.Config
	Monitor ports.MonitorService
	System  ports.SystemService
	Keys    keymap.Registry
	Version string

	// SaveSplit persists the table width and the collapsed inspector; nil means
	// the layout is not persisted.
	SaveSplit func(width int, collapsed bool) error
}

// Model is the root model: it owns the tabs, the layout, the focus and the toasts.
type Model struct {
	cfg           config.Config
	keys          keymap.Registry
	version       string
	table         porttable.Model
	detail        inspector.Model
	processes     processtable.Model
	processDetail processdetail.Model
	cpu           cpupanel.Model
	mem           mempanel.Model

	tab   Tab
	focus Focus

	width  int
	height int

	tabRects      [tabCount]image.Rectangle
	tableRect     image.Rectangle
	inspectorRect image.Rectangle
	splitterRect  image.Rectangle
	collapseRect  image.Rectangle

	splitWidth         int
	inspectorCollapsed bool
	dragging           bool
	dragDirty          bool
	saveSplit          func(int, bool) error

	help       bool
	configOpen bool

	spinner  spinner.Model
	spinning bool

	toast    string
	toastSeq int
	lastErr  error
}

// toastExpiredMsg clears the toast unless a newer one has taken its place.
type toastExpiredMsg struct {
	seq int
}

// layoutSavedMsg carries the result of persisting the split layout.
type layoutSavedMsg struct {
	err error
}

// New builds the root model for the given dependencies.
func New(deps Deps) Model {
	keys := deps.Keys
	if len(keys.All()) == 0 {
		keys = keymap.Default()
	}

	m := Model{
		cfg:                deps.Config,
		keys:               keys,
		version:            deps.Version,
		table:              porttable.New(porttable.Deps{Monitor: deps.Monitor, Keys: keys}),
		detail:             inspector.New(keys),
		processes:          processtable.New(processtable.Deps{System: deps.System, Monitor: deps.Monitor, Keys: keys}),
		processDetail:      processdetail.New(keys, deps.System),
		cpu:                cpupanel.New(),
		mem:                mempanel.New(),
		tab:                ProcessesTab,
		focus:              FocusTable,
		width:              defaultWidth,
		height:             defaultHeight,
		splitWidth:         deps.Config.SplitWidth,
		inspectorCollapsed: deps.Config.SplitCollapsed,
		saveSplit:          deps.SaveSplit,
		spinner:            spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(styles.Spinner)),
		spinning:           true,
	}
	m.table.SetScope(m.tab.Scope())
	m.resize()

	return m
}

// Init starts both pollers and the spinner.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.table.Init(), m.processes.Init(), m.spinner.Tick)
}

// Update routes one message: keys and mouse to the focused panel, the rest by fan-out.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := make([]tea.Cmd, 0, 4)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
	case tea.KeyPressMsg:
		cmd, stop := m.handleKey(msg)
		if stop {
			return m, cmd
		}

		cmds = append(cmds, cmd)
	case tea.MouseClickMsg:
		cmds = append(cmds, m.handleClick(msg))
	case tea.MouseMotionMsg:
		cmds = append(cmds, m.handleMotion(msg))
	case tea.MouseReleaseMsg:
		cmds = append(cmds, m.handleRelease(msg))
	case tea.MouseWheelMsg:
		cmds = append(cmds, m.handleWheel(msg))
	case spinner.TickMsg:
		var tick tea.Cmd
		m.spinner, tick = m.spinner.Update(msg)
		m.spinning = false
		if m.loading() {
			m.spinning = true
			cmds = append(cmds, tick)
		}
	case toastExpiredMsg:
		if msg.seq == m.toastSeq {
			m.toast = ""
		}
	case layoutSavedMsg:
		if msg.err != nil {
			cmds = append(cmds, m.notify(msg.err.Error()))
		}
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		cmds = append(cmds, cmd)
		m.processes, cmd = m.processes.Update(msg)
		cmds = append(cmds, cmd)
		m.cpu.SetData(m.processes.Snapshot(), m.processes.CPUReport())
		m.cpu.SetError(m.processes.Err())
		m.mem.SetData(m.processes.Snapshot())
		m.mem.SetError(m.processes.Err())
		m.detail, cmd = m.detail.Update(msg)
		cmds = append(cmds, cmd)
		m.processDetail, cmd = m.processDetail.Update(msg)
		cmds = append(cmds, cmd)
	}

	cmds = append(cmds, m.syncSelection())
	cmds = append(cmds, m.afterUpdate())

	return m, tea.Batch(cmds...)
}

// View renders the layout; the alternate screen and the mouse are set here.
func (m Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	theme := styles.CurrentTheme()
	view.BackgroundColor = lipgloss.Color(theme.Canvas)
	view.ForegroundColor = lipgloss.Color(theme.Foreground)

	return view
}

// Tab returns the active tab.
func (m Model) Tab() Tab {
	return m.tab
}

// Focus returns the panel that owns the keyboard.
func (m Model) Focus() Focus {
	return m.focus
}

// HelpVisible reports whether the help overlay is open.
func (m Model) HelpVisible() bool {
	return m.help
}

// ConfigVisible reports whether the read-only configuration overlay is open.
func (m Model) ConfigVisible() bool {
	return m.configOpen
}

// InspectorCollapsed reports whether the detail pane is hidden.
func (m Model) InspectorCollapsed() bool {
	return m.inspectorCollapsed
}

// SplitWidth returns the explicit table width; zero means automatic.
func (m Model) SplitWidth() int {
	return m.splitWidth
}

// syncSelection feeds the detail pane of the active view.
func (m *Model) syncSelection() tea.Cmd {
	if m.tab.IsProcesses() {
		selection := m.processes.Selection()

		return m.processDetail.SetData(processdetail.Data{
			Group:      selection.Group,
			Process:    selection.Process,
			IsProcess:  selection.IsProcess,
			OK:         selection.OK,
			Report:     m.processes.CPUReport(),
			IO:         m.processes.IOReport(),
			SnapshotAt: m.processes.Snapshot().TakenAt,
		})
	}
	if !m.tab.IsPorts() {
		return nil
	}

	socket, process, siblings, ok := m.table.Selection()
	m.detail.SetSelection(socket, process, siblings, ok)

	return nil
}

// handleKey applies the root keymap; stop means the returned command quits the program.
func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	key := msg.String()

	// The help overlay only answers to quit, to its own toggle and to esc.
	if m.help {
		action, ok := m.keys.Match(keymap.ScopeRoot, key)
		switch {
		case ok && action == keymap.ActionQuit:
			return m.quit()
		case ok && action == keymap.ActionHelp, key == "esc":
			m.help = false
		}

		return nil, false
	}

	// The configuration overlay only answers to quit, to its own toggle and to esc.
	if m.configOpen {
		action, ok := m.keys.Match(keymap.ScopeRoot, key)
		switch {
		case ok && action == keymap.ActionQuit:
			return m.quit()
		case ok && action == keymap.ActionConfig, key == "esc":
			m.configOpen = false
		}

		return nil, false
	}

	// The filter input owns every key but ctrl+c, which never leaves the UI stuck.
	if m.capturesInput() {
		if key != "ctrl+c" {
			return m.forwardKey(msg), false
		}

		return m.quit()
	}

	action, ok := m.keys.Match(keymap.ScopeRoot, key)
	if !ok {
		return m.forwardKey(msg), false
	}

	switch action {
	case keymap.ActionQuit:
		return m.quit()
	case keymap.ActionHelp:
		m.help = true

		return nil, false
	case keymap.ActionConfig:
		m.configOpen = true

		return nil, false
	case keymap.ActionTabProcesses:
		return m.setTab(ProcessesTab), false
	case keymap.ActionTabCPU:
		return m.setTab(CPUTab), false
	case keymap.ActionTabMemory:
		return m.setTab(MemoryTab), false
	case keymap.ActionTabListen:
		return m.setTab(ListenTab), false
	case keymap.ActionTabConnected:
		return m.setTab(ConnectedTab), false
	case keymap.ActionTabAll:
		return m.setTab(AllTab), false
	case keymap.ActionToggleInspector:
		if m.tab.IsFullWidth() {
			return nil, false
		}

		return m.toggleInspector(), false
	case keymap.ActionSplitShrink:
		if m.tab.IsFullWidth() {
			return nil, false
		}

		return m.resizeSplit(-splitStep), false
	case keymap.ActionSplitGrow:
		if m.tab.IsFullWidth() {
			return nil, false
		}

		return m.resizeSplit(splitStep), false
	case keymap.ActionFocusNext, keymap.ActionFocusPrev:
		if m.tab.IsFullWidth() {
			return nil, false
		}

		m.toggleFocus()

		return nil, false
	}

	return m.forwardKey(msg), false
}

// forwardKey sends a key to the panel that owns the focus.
func (m *Model) forwardKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.tab.IsFullWidth() {
		return nil
	}

	if m.focus == FocusInspector && !m.inspectorCollapsed {
		if m.tab.IsProcesses() {
			next, cmd := m.processDetail.Update(msg)
			m.processDetail = next

			return cmd
		}

		next, cmd := m.detail.Update(msg)
		m.detail = next

		return cmd
	}

	if m.tab.IsProcesses() {
		next, cmd := m.processes.Update(msg)
		m.processes = next

		return cmd
	}

	next, cmd := m.table.Update(msg)
	m.table = next

	return cmd
}

// capturesInput reports whether the active view's filter owns the keyboard.
func (m Model) capturesInput() bool {
	if m.tab.IsProcesses() {
		return m.processes.CapturesInput()
	}
	if m.tab.IsFullWidth() {
		return false
	}

	return m.table.CapturesInput()
}

// handleClick routes a click to the tabs, the inspector button, the splitter or a row.
func (m *Model) handleClick(msg tea.MouseClickMsg) tea.Cmd {
	if m.help || m.configOpen {
		return nil
	}

	splitter := m.onSplitter(msg.X, msg.Y)
	if !splitter {
		m.cancelDrag() // a click away from the handle never keeps a drag alive
	}

	if tab, ok := m.tabAt(msg.X, msg.Y); ok {
		return m.setTab(tab) // an active tab is a no-op: it never steals the focus
	}

	if m.onCollapse(msg.X, msg.Y) {
		return m.toggleInspector() // the button mirrors the toggle key and never moves the selection
	}

	if m.tab.IsFullWidth() {
		return nil // the system modules have no selectable rows
	}

	if splitter {
		m.dragging, m.dragDirty = true, false

		return nil // resizing never moves the keyboard
	}

	panel, ok := m.panelAt(msg.X, msg.Y)
	if !ok {
		return nil
	}
	m.focus = panel

	if panel == FocusTable {
		if m.tab.IsProcesses() {
			next, cmd := m.processes.Update(msg)
			m.processes = next

			return cmd
		}

		next, cmd := m.table.Update(msg)
		m.table = next

		return cmd
	}

	if m.tab.IsProcesses() {
		next, cmd := m.processDetail.Update(msg)
		m.processDetail = next

		return cmd
	}

	return nil
}

// handleMotion resizes the table while the shared border is dragged.
func (m *Model) handleMotion(msg tea.MouseMotionMsg) tea.Cmd {
	if !m.dragging {
		return nil
	}

	if m.inspectorCollapsed {
		m.cancelDrag()

		return nil
	}

	width, _ := m.canvas()
	next := clamp(msg.X+1, minTable, max(width-minInspector-1, minTable))
	if next == m.tableWidthNow(width) {
		return nil
	}

	m.splitWidth = next
	m.dragDirty = true
	m.resize()

	return nil
}

// handleRelease ends the table drag and persists the new width once.
func (m *Model) handleRelease(msg tea.MouseReleaseMsg) tea.Cmd {
	if !m.dragging {
		return nil
	}

	m.dragging = false
	if !m.dragDirty {
		return nil
	}

	m.dragDirty = false
	save := m.saveSplit
	if save == nil {
		return nil
	}

	width, collapsed := m.splitWidth, m.inspectorCollapsed

	return func() tea.Msg { return layoutSavedMsg{err: save(width, collapsed)} }
}

// cancelDrag drops a drag without persisting anything.
func (m *Model) cancelDrag() {
	m.dragging, m.dragDirty = false, false
}

// onSplitter reports whether the point falls on the draggable border.
func (m Model) onSplitter(x, y int) bool {
	return m.canSplit() && image.Pt(x, y).In(m.splitterRect)
}

// onCollapse reports whether the point falls on the inspector button.
func (m Model) onCollapse(x, y int) bool {
	return image.Pt(x, y).In(m.collapseRect)
}

// handleWheel sends the wheel to the panel under the cursor, not to the focused one.
func (m *Model) handleWheel(msg tea.MouseWheelMsg) tea.Cmd {
	if m.help || m.configOpen || m.tab.IsFullWidth() {
		return nil
	}

	panel, ok := m.panelAt(msg.X, msg.Y)
	if !ok {
		return nil
	}
	m.focus = panel

	if panel == FocusInspector {
		if m.tab.IsProcesses() {
			next, cmd := m.processDetail.Update(msg)
			m.processDetail = next

			return cmd
		}

		next, cmd := m.detail.Update(msg)
		m.detail = next

		return cmd
	}

	if m.tab.IsProcesses() {
		next, cmd := m.processes.Update(msg)
		m.processes = next

		return cmd
	}

	next, cmd := m.table.Update(msg)
	m.table = next

	return cmd
}

// tabAt maps terminal coordinates to the top tab that owns them.
func (m Model) tabAt(x, y int) (Tab, bool) {
	point := image.Pt(x, y)

	for tab := Tab(0); tab < tabCount; tab++ {
		if m.tabRects[tab].Dx() > 0 && point.In(m.tabRects[tab]) {
			return tab, true
		}
	}

	return m.tab, false
}

// panelAt maps terminal coordinates to the panel that owns them.
func (m Model) panelAt(x, y int) (Focus, bool) {
	point := image.Pt(x, y)

	if point.In(m.tableRect) {
		return FocusTable, true
	}
	if !m.inspectorCollapsed && point.In(m.inspectorRect) {
		return FocusInspector, true
	}

	return m.focus, false
}

// setTab switches the active filter and hands the focus to the table.
func (m *Model) setTab(tab Tab) tea.Cmd {
	if tab == m.tab {
		return nil
	}

	m.tab = tab
	if tab.IsPorts() {
		m.table.SetScope(tab.Scope())
	}
	m.focus = FocusTable
	m.resize()

	return nil
}

// toggleFocus alternates between the table and the detail pane.
func (m *Model) toggleFocus() {
	if m.inspectorCollapsed || m.focus == FocusInspector {
		m.focus = FocusTable

		return
	}

	m.focus = FocusInspector
}

// toggleInspector hides or shows the detail pane, leaving the keyboard in the table either way.
func (m *Model) toggleInspector() tea.Cmd {
	m.inspectorCollapsed = !m.inspectorCollapsed
	if m.inspectorCollapsed {
		m.cancelDrag() // the handle disappears together with the pane
	}
	m.focus = FocusTable
	m.resize()

	save := m.saveSplit
	if save == nil {
		return nil
	}

	width, collapsed := m.splitWidth, m.inspectorCollapsed

	return func() tea.Msg { return layoutSavedMsg{err: save(width, collapsed)} }
}

// resizeSplit moves the shared border by delta cells, clamped like the drag, and persists it once.
func (m *Model) resizeSplit(delta int) tea.Cmd {
	if m.inspectorCollapsed {
		return nil // a hidden pane has no border to move
	}

	width, _ := m.canvas()
	current := m.tableWidthNow(width)
	next := clamp(current+delta, minTable, max(width-minInspector-1, minTable))
	if next == current {
		return nil
	}

	m.splitWidth = next
	m.resize()

	save := m.saveSplit
	if save == nil {
		return nil
	}

	persisted, collapsed := m.splitWidth, m.inspectorCollapsed

	return func() tea.Msg { return layoutSavedMsg{err: save(persisted, collapsed)} }
}

// canSplit reports whether the layout shows the draggable divider and leaves the
// inspector its minimum content width.
func (m Model) canSplit() bool {
	if m.inspectorCollapsed || m.tab.IsFullWidth() {
		return false
	}

	width, _ := m.canvas()
	tableW := m.tableWidthNow(width)

	return tableW > 0 && tableW < width && width-tableW-1 >= minInspector
}

// tableWidthNow returns the outer width of the table, or the full width while the pane is collapsed.
func (m Model) tableWidthNow(width int) int {
	if m.inspectorCollapsed || m.tab.IsFullWidth() {
		return width
	}

	return splitWidth(width, m.splitWidth)
}

// quit leaves the program.
func (m *Model) quit() (tea.Cmd, bool) {
	return tea.Quit, true
}

// notify shows a toast that does not come from a panel error.
func (m *Model) notify(text string) tea.Cmd {
	m.toast = toastPrefix + textsafe.Sanitize(text)
	m.toastSeq++
	seq := m.toastSeq

	return tea.Tick(toastTTL, func(time.Time) tea.Msg { return toastExpiredMsg{seq: seq} })
}

// afterUpdate reconciles the toast and keeps exactly one spinner tick in flight.
func (m *Model) afterUpdate() tea.Cmd {
	cmds := make([]tea.Cmd, 0, 2)

	if cmd := m.syncToast(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if m.loading() && !m.spinning {
		m.spinning = true
		cmds = append(cmds, m.spinner.Tick)
	}

	return tea.Batch(cmds...)
}

// syncToast shows a toast when the first error changes, and schedules its expiry.
func (m *Model) syncToast() tea.Cmd {
	err := m.currentError()
	if sameError(err, m.lastErr) {
		return nil
	}

	m.lastErr = err
	if err == nil {
		return nil
	}

	m.toast = toastPrefix + textsafe.Sanitize(err.Error())
	m.toastSeq++
	seq := m.toastSeq

	return tea.Tick(toastTTL, func(time.Time) tea.Msg { return toastExpiredMsg{seq: seq} })
}

// currentError returns the first active error of the active view.
func (m Model) currentError() error {
	if m.tab.IsProcesses() || m.tab.IsFullWidth() {
		return m.processes.Err()
	}

	return m.table.Err()
}

// loading reports whether the active view is still reading.
func (m Model) loading() bool {
	if m.tab.IsProcesses() || m.tab.IsFullWidth() {
		return m.processes.Loading()
	}

	return m.table.Loading()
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

func (m Model) focusLabel() string {
	if m.focus == FocusInspector {
		return "detalle"
	}

	return "tabla"
}
