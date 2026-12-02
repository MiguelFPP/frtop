package app

import (
	"fmt"
	"image"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
	"github.com/MiguelFPP/frtop/internal/tui/styles"
	"github.com/MiguelFPP/frtop/internal/tui/textsafe"
)

const (
	// dividerGlyph is the one-cell separator between the table and the detail pane.
	dividerGlyph = "│"

	// titleLabel is the centred title of the top bar and moduleLabel the name the
	// status bar shows on the left.
	titleLabel  = "frtop — monitor del sistema"
	moduleLabel = "frtop"

	// tabControls are the right-aligned shortcuts of the tab row; the inspector
	// button is always rendered after them.
	tabControls = "? ayuda  , config  "

	// statusSeparator joins the fields of the status bar.
	statusSeparator = " · "

	// minStatusSummary is the room the summary keeps before the hints give way;
	// it covers the module plus the totals the status bar must always show.
	minStatusSummary = 24

	// toastChrome is the width of the toast border, its padding and its icon.
	toastChrome = 6
)

// resize recomputes the canvas and the panel rectangles; the root owns hit-testing.
func (m *Model) resize() {
	width, height := m.canvas()
	body := bodyHeight(height)
	m.cpu.SetBounds(0, headerRows, width, body)
	m.mem.SetBounds(0, headerRows, width, body)

	tableW := width
	split := m.canSplit()
	if split {
		tableW = m.tableWidthNow(width)
	}

	contentW := tableW
	if split {
		contentW = max(tableW-2, 0)
	}
	m.table.SetBounds(0, headerRows, contentW, body)
	m.processes.SetBounds(0, headerRows, contentW, body)
	m.tableRect = image.Rect(0, headerRows, contentW, headerRows+body)

	if split {
		inspectorW := max(width-tableW-1, 0)
		m.detail.SetBounds(tableW+1, headerRows, inspectorW, body)
		m.processDetail.SetBounds(tableW+1, headerRows, inspectorW, body)
		m.inspectorRect = image.Rect(tableW+1, headerRows, tableW+1+inspectorW, headerRows+body)
	} else {
		// A hidden or cramped pane keeps the geometry of its visible form, so its
		// viewport does not collapse while it is out of sight.
		hiddenW := splitWidth(width, m.splitWidth)
		m.detail.SetBounds(hiddenW, headerRows, max(width-hiddenW, 0), body)
		m.processDetail.SetBounds(hiddenW, headerRows, max(width-hiddenW, 0), body)
		m.inspectorRect = image.Rectangle{}
	}

	m.splitterRect = m.splitterBounds(tableW, body)
	m.collapseRect = m.collapseBounds(width)
	m.markTabs(width)
}

// splitterBounds is the one-cell divider between the table and the detail pane,
// or an empty rectangle when the body is not split.
func (m Model) splitterBounds(tableW, body int) image.Rectangle {
	if !m.canSplit() {
		return image.Rectangle{}
	}

	return image.Rect(tableW-borderSide, headerRows, tableW, headerRows+body)
}

// collapseBounds is the right-aligned inspector button of the tab row, or empty when it does not fit.
func (m Model) collapseBounds(width int) image.Rectangle {
	if m.tab.IsFullWidth() {
		return image.Rectangle{}
	}

	size := lipgloss.Width(m.collapseLabel())
	start := width - size
	if start >= m.tabLabelsWidth()+lipgloss.Width(tabControls) {
		return image.Rect(start, headerRows-1, start+size, headerRows)
	}

	return image.Rectangle{}
}

// collapseLabel is the inspector button: it points right while the pane is shown and left while hidden.
func (m Model) collapseLabel() string {
	if m.inspectorCollapsed {
		return "[<]"
	}

	return "[>]"
}

// tabLabelsWidth is the rendered width of the tab labels and their separators.
func (m Model) tabLabelsWidth() int {
	total := 0
	for tab := Tab(0); tab < tabCount; tab++ {
		total += lipgloss.Width(tabLabels[tab])
		if tab > 0 {
			total += lipgloss.Width(tabSeparator)
		}
	}

	return total
}

// markTabs stores the rectangle of every top tab, on the row between the title and the body.
func (m *Model) markTabs(width int) {
	m.tabRects = [tabCount]image.Rectangle{}

	column := 0
	for tab := Tab(0); tab < tabCount; tab++ {
		size := lipgloss.Width(tabLabels[tab])
		if column+size > width {
			return // the labels a narrow row cannot show are not clickable
		}

		m.tabRects[tab] = image.Rect(column, headerRows-1, column+size, headerRows)
		column += size + lipgloss.Width(tabSeparator)
	}
}

func (m Model) canvas() (int, int) {
	return max(m.width, minWidth), max(m.height, minHeight)
}

func bodyHeight(height int) int {
	return max(height-headerRows-footerRows, 0)
}

// splitWidth reserves the left column for the table: the explicit width when given,
// a percentage otherwise, always capped so the detail pane keeps a minimum.
func splitWidth(total, explicit int) int {
	reserve := explicit
	if reserve == 0 {
		reserve = total * tablePercent / 100
	}

	table := clamp(reserve, minTable, max(total-minInspector-1, minTable))

	return clamp(table, 0, total)
}

// render composes the title bar, the tabs, the body and the status bar.
func (m Model) render() string {
	width, height := m.canvas()

	lines := make([]string, 0, height)
	lines = append(lines, m.titleLine(width))
	lines = append(lines, m.tabsLine(width))
	lines = append(lines, m.body(width, height)...)
	lines = append(lines, m.statusLine(width))

	content := strings.Join(lines, "\n")
	switch {
	case m.help:
		content = m.helpOverlay(content, width, height)
	case m.configOpen:
		content = m.configOverlay(content, width, height)
	default:
		content = m.toastOverlay(content, width, height)
	}

	return content
}

// titleLine renders the full-bleed title bar: the centred name and the version on
// the right, both over the header band.
func (m Model) titleLine(width int) string {
	title := clipCells(titleLabel, width)
	start := max((width-lipgloss.Width(title))/2, 0)
	row := strings.Repeat(" ", start) + styles.TitleText.Render(title)

	version := clipCells(textsafe.Sanitize(strings.TrimSpace(m.version)), width)
	if version != "" {
		at := width - lipgloss.Width(version)
		if at > start+lipgloss.Width(title) {
			row += strings.Repeat(" ", at-start-lipgloss.Width(title)) + styles.VersionText.Render(version)
		}
	}

	return styles.TitleBar.Render(padLine(row, width))
}

// body renders the active view, always exactly bodyHeight rows high and without
// frames. The CPU and memory modules use the whole width; the tables share it
// with their detail pane.
func (m Model) body(width, height int) []string {
	switch {
	case m.tab.IsCPU():
		return fitBox(m.cpu.View(), width, bodyHeight(height))
	case m.tab.IsMemory():
		return fitBox(m.mem.View(), width, bodyHeight(height))
	case m.tab.IsProcesses():
		return m.composeBody(m.processes.View(), m.processDetail.View(), width, height)
	default:
		return m.composeBody(m.table.View(), m.detail.View(), width, height)
	}
}

func (m Model) composeBody(table, detail string, width, height int) []string {
	rows := bodyHeight(height)
	if !m.canSplit() {
		return fitBox(table, width, rows)
	}

	tableW := m.tableWidthNow(width)
	contentW := max(tableW-2, 0)
	inspectorW := max(width-tableW-1, 0)

	tableLines := fitBox(table, contentW, rows)
	inspectorLines := fitBox(detail, inspectorW, rows)

	divider := styles.Divider
	if m.dragging {
		divider = styles.DividerFocus
	}
	cell := divider.Render(dividerGlyph)

	out := make([]string, 0, rows)
	for i := range tableLines {
		out = append(out, tableLines[i]+" "+cell+" "+inspectorLines[i])
	}

	return out
}

// tabsLine renders the numbered labels plus the right-aligned controls.
func (m Model) tabsLine(width int) string {
	row := m.tabLabelsLine()

	if m.tab.IsFullWidth() {
		start := width - lipgloss.Width(tabControls)
		if start >= m.tabLabelsWidth() {
			row = padLine(row, start) + styles.TabControl.Render(tabControls)
		}

		return styles.TabBar.Render(padLine(row, width))
	}

	if rect := m.collapseBounds(width); rect.Dx() > 0 {
		prefix := styles.TabControl.Render(tabControls)
		start := max(rect.Min.X-lipgloss.Width(tabControls), 0)
		row = padLine(row, start) + prefix + styles.TabControl.Render(m.collapseLabel())
	}

	return styles.TabBar.Render(padLine(row, width))
}

// tabLabelsLine renders the labels of every tab with their separators.
func (m Model) tabLabelsLine() string {
	parts := make([]string, 0, tabCount*2-1)

	for tab := Tab(0); tab < tabCount; tab++ {
		if tab > 0 {
			parts = append(parts, styles.TabSeparator.Render(tabSeparator))
		}

		style := styles.Tab
		if tab == m.tab {
			style = styles.TabActive
		}

		parts = append(parts, style.Render(tabLabels[tab]))
	}

	return strings.Join(parts, "")
}

// statusLine shows the module and the totals on the left and the shortcuts on
// the right, over the header band.
func (m Model) statusLine(width int) string {
	right := m.statusHints()
	room := width - lipgloss.Width(right) - 1

	if room < minStatusSummary {
		return styles.StatusBar.Render(padLine(m.statusLeft(width), width))
	}

	row := clipCells(m.statusLeft(room), room)
	gap := width - lipgloss.Width(row) - lipgloss.Width(right)
	row += strings.Repeat(" ", max(gap, 1)) + right

	return styles.StatusBar.Render(padLine(row, width))
}

// statusLeft names the module, a spinner while a read is pending and the totals
// of the last good snapshot. When the row is narrow, whole totals are dropped
// from the tail; the module and the port total never disappear.
func (m Model) statusLeft(room int) string {
	parts := m.statusParts()

	for len(parts) > 1 {
		left := m.statusModule(parts)
		if lipgloss.Width(left) <= room {
			return left
		}

		parts = parts[:len(parts)-1]
	}

	return m.statusModule(parts)
}

// statusParts is the compact summary of the last good snapshot: the port total
// keeps its colon, the rest are counted nouns.
func (m Model) statusParts() []string {
	switch {
	case m.tab.IsCPU():
		summary := m.processes.Summary()
		snapshot := m.processes.Snapshot()
		if snapshot.TakenAt.IsZero() {
			return []string{"cpu —", "load —", "núcleos —"}
		}
		cpu := "cpu —"
		if summary.HasCPU {
			cpu = fmt.Sprintf("cpu %.0f%%", summary.CPUPercent)
		}
		tasks := snapshot.CPU.Tasks
		if tasks == 0 {
			tasks = summary.Processes
		}

		return []string{
			cpu,
			fmt.Sprintf("load %.2f", snapshot.CPU.Load1),
			fmt.Sprintf("%d núcleos", snapshot.CPU.NumCPU()),
			fmt.Sprintf("%d tareas", tasks),
		}
	case m.tab.IsMemory():
		memory := m.processes.Summary().Memory
		if memory.Total == 0 {
			return []string{"ram —", "cache —"}
		}
		parts := []string{
			fmt.Sprintf("ram %.0f%%", memory.UsedPercent()),
			humanBytes(memory.Used()) + "/" + humanBytes(memory.Total),
			"cache " + humanBytes(memory.Cache()),
		}
		if memory.SwapTotal > 0 {
			parts = append(parts, "swap "+humanBytes(memory.SwapUsed()))
		}

		return parts
	case m.tab.IsProcesses():
		summary := m.processes.Summary()
		cpu := "cpu —"
		if summary.HasCPU {
			cpu = fmt.Sprintf("cpu %.0f%%", summary.CPUPercent)
		}

		return []string{
			fmt.Sprintf("procesos: %d", summary.Processes),
			fmt.Sprintf("%d grupos", summary.Groups),
			cpu,
			fmt.Sprintf("ram %.0f%%", summary.Memory.UsedPercent()),
			fmt.Sprintf("%d hilos", summary.Threads),
		}
	}

	counts := m.table.Counts()

	return []string{
		fmt.Sprintf("puertos: %d", counts.Ports),
		fmt.Sprintf("%d listen", counts.Listening),
		fmt.Sprintf("%d conn", counts.Connected),
		fmt.Sprintf("%d procs", counts.Processes),
		"rss " + humanBytes(counts.RSS),
	}
}

// statusModule prepends the module to the summary and the spinner of a read in
// flight.
func (m Model) statusModule(parts []string) string {
	head := styles.StatusModule.Render(moduleLabel) + "  " +
		styles.StatusText.Render(strings.Join(parts, statusSeparator))
	if m.loading() {
		head = m.spinner.View() + " " + head
	}

	return head
}

// statusHints lists the primary shortcut of the focus, the help and the quit
// actions on the right of the status bar.
func (m Model) statusHints() string {
	first := m.hint(keymap.ActionFocusNext, "foco")
	switch {
	case m.tab.IsProcesses():
		first = m.hint(keymap.ActionProcessesToggle, "expandir")
	case m.tab.IsFullWidth():
		first = m.hint(keymap.ActionTabProcesses, "procesos")
	}

	parts := []string{
		first,
		m.hint(keymap.ActionHelp, "ayuda"),
		m.hint(keymap.ActionQuit, "salir"),
	}

	return strings.Join(parts, styles.StatusText.Render(statusSeparator))
}

// hint renders one shortcut: the key carries the hint token and the label the
// muted status token.
func (m Model) hint(action keymap.Action, label string) string {
	return styles.HintKey.Render(m.primaryKey(action)) + " " + styles.StatusText.Render(label)
}

// primaryKey is the first effective key of an action; the status bar shows one
// key per hint, so a fallback never repeats the whole list.
func (m Model) primaryKey(action keymap.Action) string {
	if keys := m.keys.Keys(action); len(keys) > 0 {
		return keys[0]
	}

	return m.keys.Label(action)
}

// toastOverlay draws the toast over the bottom-right corner without changing the
// size of the layout.
func (m Model) toastOverlay(base string, width, height int) string {
	if m.toast == "" || width <= toastChrome || height <= 0 {
		return base
	}

	text := clipCells(m.toast, width-toastChrome)
	if text == "" {
		return base
	}

	box := styles.Toast.Render(styles.ToastIcon.Render("✓ ") + styles.ToastText.Render(text))
	boxLines := strings.Split(box, "\n")
	boxWidth := lipgloss.Width(box)
	if boxWidth > width {
		for i := range boxLines {
			boxLines[i] = clipCells(boxLines[i], width)
		}
		boxWidth = width
	}

	left := max(width-boxWidth-1, 0)
	top := max(height-len(boxLines)-2, 0)

	lines := strings.Split(base, "\n")
	for i, line := range boxLines {
		row := top + i
		if row < 0 || row >= len(lines) {
			continue
		}

		lines[row] = padLine(padLine(lines[row], left)+line, width)
	}

	return strings.Join(lines, "\n")
}

// helpOverlay centers the help box over the layout without changing its size.
func (m Model) helpOverlay(base string, width, height int) string {
	lines := helpLines(m.keys)

	// A long line must not widen the box past the canvas and break the layout.
	limit := max(width-overlayChrome, 1)
	for index, line := range lines {
		lines[index] = clipCells(line, limit)
	}

	box := overlayStyle().Render(strings.Join(lines, "\n"))

	return overlayBox(base, box, width, height)
}

// configOverlay centers the read-only configuration box over the layout.
func (m Model) configOverlay(base string, width, height int) string {
	box := overlayStyle().Render(strings.Join(m.configLines(width), "\n"))

	return overlayBox(base, box, width, height)
}

// overlayStyle frames a modal overlay; while it is open it owns the keyboard, so
// its border carries the focus accent.
func overlayStyle() lipgloss.Style {
	return styles.Help.BorderForeground(styles.DividerFocus.GetForeground())
}

// configLines renders the configuration summary: the file, the theme, the key
// overrides and the restart notice. Long lines are clipped to the canvas.
func (m Model) configLines(width int) []string {
	actions := m.overrideActions()

	lines := make([]string, 0, len(actions)+8)
	lines = append(lines, styles.ModalTitle.Render("configuración"))
	lines = append(lines, "archivo: "+m.configFileLabel())
	lines = append(lines, "tema: "+styles.CurrentTheme().Name)
	lines = append(lines, "agrupación: "+m.groupByLabel())
	lines = append(lines, fmt.Sprintf("overrides: %d", len(actions)))
	lines = append(lines, "ancho de la tabla: "+m.splitLabel())

	if len(actions) == 0 {
		lines = append(lines, styles.ModalHint.Render("sin overrides"))
	} else {
		for _, action := range actions {
			keys := textsafe.Sanitize(strings.Join(m.cfg.Keys[action], " / "))
			lines = append(lines, "  "+textsafe.Sanitize(action)+": "+keys)
		}
	}

	lines = append(lines, "")
	lines = append(lines, styles.ModalHint.Render("edita el archivo y reinicia para aplicar"))
	lines = append(lines, styles.HelpKey.Render(m.keys.Label(keymap.ActionConfig))+" / esc: cerrar")

	// A long path must not widen the box past the canvas and break the layout.
	limit := max(width-overlayChrome, 1)
	for index, line := range lines {
		lines[index] = clipCells(line, limit)
	}

	return lines
}

// splitLabel names the persisted table width and the inspector state.
func (m Model) splitLabel() string {
	width := "auto"
	if m.splitWidth > 0 {
		width = fmt.Sprintf("%d", m.splitWidth)
	}
	if m.inspectorCollapsed {
		width += " · detalle minimizado"
	}

	return width
}

// groupByLabel names the effective grouping strategy.
func (m Model) groupByLabel() string {
	name := strings.TrimSpace(m.cfg.GroupBy)
	if name == "" {
		name = string(domain.DefaultGroupStrategy)
	}

	return textsafe.Sanitize(name)
}

// configFileLabel names the loaded file, or reports the built-in defaults.
func (m Model) configFileLabel() string {
	if strings.TrimSpace(m.cfg.ConfigPath) == "" {
		return "sin archivo (defaults)"
	}

	return textsafe.Sanitize(m.cfg.ConfigPath)
}

// overrideActions returns the actions with at least one override key, sorted.
func (m Model) overrideActions() []string {
	actions := make([]string, 0, len(m.cfg.Keys))
	for action, keys := range m.cfg.Keys {
		if len(keys) > 0 {
			actions = append(actions, action)
		}
	}

	sort.Strings(actions)

	return actions
}

// overlayBox centers an already rendered box over base without resizing base and
// keeps every row at the width it had.
func overlayBox(base, box string, width, height int) string {
	boxLines := strings.Split(box, "\n")
	if height > 0 && len(boxLines) > height {
		boxLines = boxLines[:height]
	}

	boxWidth := 0
	for _, line := range boxLines {
		boxWidth = max(boxWidth, lipgloss.Width(line))
	}

	left := max((width-boxWidth)/2, 0)
	top := max((height-len(boxLines))/2, 0)

	lines := strings.Split(base, "\n")
	for i, line := range boxLines {
		row := top + i
		if row < 0 || row >= len(lines) {
			continue
		}

		line = padLine(line, min(boxWidth, max(width-left, 0)))
		lines[row] = padLine(strings.Repeat(" ", left)+line, width)
	}

	return strings.Join(lines, "\n")
}

// fitBox splits a rendered view into exactly height rows, each padded to width cells.
func fitBox(view string, width, height int) []string {
	lines := strings.Split(view, "\n")
	out := make([]string, 0, max(height, 0))

	for i := 0; i < height; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}

		out = append(out, padLine(line, width))
	}

	return out
}

// padLine clips line to width cells and fills the rest with spaces.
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

// clipCells cuts a styled string to width visible cells, keeping the ANSI intact.
func clipCells(s string, width int) string {
	if width <= 0 {
		return ""
	}

	var b strings.Builder
	visible := 0
	inEscape := false

	for _, r := range s {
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

// humanBytes renders a byte count with the largest unit that fits it.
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
