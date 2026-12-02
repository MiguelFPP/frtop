package processtable

import (
	"context"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
)

type fakeSystem struct {
	snapshot domain.SystemSnapshot
	err      error
}

func (f fakeSystem) SystemSnapshot(context.Context) (domain.SystemSnapshot, error) {
	return f.snapshot, f.err
}

func (f fakeSystem) Threads(context.Context, domain.ProcessRef) ([]domain.ThreadInfo, error) {
	return nil, nil
}

func (f fakeSystem) Memory(context.Context, domain.ProcessRef) (domain.MemoryDetail, error) {
	return domain.MemoryDetail{}, nil
}

type fakeMonitor struct {
	kills []domain.ProcessRef
}

func (f *fakeMonitor) Snapshot(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{}, nil
}

func (f *fakeMonitor) Kill(_ context.Context, target domain.ProcessRef, _ domain.Signal) error {
	f.kills = append(f.kills, target)

	return nil
}

func sampleSystem(taken time.Time, delta uint64) domain.SystemSnapshot {
	processes := []domain.Process{
		{PID: 100, PPID: 1, Name: "chrome", Exe: "/opt/chrome/chrome", StartTicks: 10, CPUTicks: 100 + delta, RSS: 100 << 20, ReadBytes: 1000 + delta*100, WriteBytes: 500 + delta*50, HasIO: true, Threads: 4},
		{PID: 101, PPID: 100, Name: "renderer", Exe: "/opt/chrome/chrome", StartTicks: 20, CPUTicks: 50 + delta/2, RSS: 50 << 20, HasIO: false, Threads: 2},
		{PID: 200, PPID: 1, Name: "node", Exe: "/usr/bin/node", Args: []string{"node", "/opt/app/main.js"}, StartTicks: 30, CPUTicks: 10 + delta/10, RSS: 50 << 20, ReadBytes: 500 + delta*10, HasIO: true, Threads: 1},
		{PID: 300, PPID: 2, Name: "kworker/0:1", KernelThread: true, StartTicks: 40},
	}
	groups, _ := domain.BuildProcessGroups(processes)

	return domain.SystemSnapshot{
		TakenAt: taken,
		CPU: domain.CPUStats{
			Total: domain.CPUTicks{User: 1000 + delta*2, Idle: 1000},
			Cores: []domain.CPUTicks{
				{User: 500 + delta, Idle: 500},
				{User: 500 + delta, Idle: 500},
			},
		},
		Memory:    domain.MemoryStats{Total: 1000, Available: 400},
		Processes: processes,
		Groups:    groups,
	}
}

func newTable(t *testing.T) (Model, *fakeMonitor) {
	t.Helper()

	monitor := &fakeMonitor{}
	system := fakeSystem{snapshot: sampleSystem(time.Unix(1, 0), 0)}
	m := New(Deps{System: system, Monitor: monitor, Keys: keymap.Default()})
	m.SetBounds(0, 0, 80, 20)

	return m, monitor
}

func apply(t *testing.T, m Model, snapshot domain.SystemSnapshot) Model {
	t.Helper()

	m.seq++
	next, _ := m.Update(snapshotMsg{seq: m.seq, snapshot: snapshot})

	return next
}

func TestGroupsAreCollapsedByDefault(t *testing.T) {
	m, _ := newTable(t)
	m = apply(t, m, sampleSystem(time.Unix(1, 0), 0))

	if !m.loaded {
		t.Fatal("loaded = false, want true")
	}
	if len(m.rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2 collapsed groups", len(m.rows))
	}
	if m.rows[0].group.Label != "chrome" || m.rows[1].group.Label != "main.js" {
		t.Errorf("rows = %+v, want chrome and main.js", m.rows)
	}
	for _, row := range m.rows {
		if row.group.Kind == domain.GroupKernel {
			t.Errorf("kernel group leaked into the table: %+v", row.group)
		}
	}
}

func TestExpandShowsTheParentTree(t *testing.T) {
	m, _ := newTable(t)
	m = apply(t, m, sampleSystem(time.Unix(1, 0), 0))

	m.cursor = 0
	m.toggleGroup()

	if len(m.rows) != 4 {
		t.Fatalf("len(rows) = %d, want group plus two children plus node", len(m.rows))
	}
	if m.rows[1].process.PID != 100 || m.rows[2].process.PID != 101 {
		t.Errorf("expanded rows = %+v, want pid 100 and 101 under chrome", m.rows[1:3])
	}

	m.moveCursor(1)
	selection := m.Selection()
	if !selection.OK || !selection.IsProcess || selection.Process.PID != 100 {
		t.Errorf("selection = %+v, want the chrome parent process", selection)
	}
	if selection.Group.Label != "chrome" {
		t.Errorf("selection group = %q, want chrome", selection.Group.Label)
	}
}

func TestSignalOnlyOnProcessRows(t *testing.T) {
	m, monitor := newTable(t)
	m = apply(t, m, sampleSystem(time.Unix(1, 0), 0))

	m.cursor = 0
	if cmd := m.startAction(domain.SignalKill); cmd != nil || m.writing {
		t.Fatal("a group row must not start a signal")
	}
	if !strings.Contains(m.notice, "proceso") {
		t.Errorf("notice = %q, want the process hint", m.notice)
	}

	m.cursor = 0
	m.toggleGroup()
	m.moveCursor(1)
	cmd := m.startAction(domain.SignalTerm)
	if cmd == nil || !m.writing {
		t.Fatal("a process row must start a signal")
	}

	next, _ := m.Update(cmd())
	model := next
	if model.writing {
		t.Error("writing = true after the action result")
	}
	if len(monitor.kills) != 1 || monitor.kills[0].PID != 100 {
		t.Errorf("kills = %+v, want pid 100", monitor.kills)
	}
}

func TestFilterAndSort(t *testing.T) {
	m, _ := newTable(t)
	m = apply(t, m, sampleSystem(time.Unix(1, 0), 0))

	m.setFilter("node")
	if len(m.rows) != 1 || m.rows[0].group.Label != "main.js" {
		t.Fatalf("filtered rows = %+v, want only the node script group", m.rows)
	}

	m.setFilter("")
	m.cycleSort()
	if m.order != sortRSS {
		t.Errorf("order = %v, want rss", m.order)
	}
}

func TestIOReportAndViewShape(t *testing.T) {
	m, _ := newTable(t)
	m = apply(t, m, sampleSystem(time.Unix(1, 0), 0))
	m = apply(t, m, sampleSystem(time.Unix(2, 0), 50))

	if !m.io.HasPrevious {
		t.Fatal("IOReport HasPrevious = false, want true")
	}

	rate := m.io.GroupRates["exe:/opt/chrome/chrome"]
	if rate.Read != 5000 || rate.Write != 2500 {
		t.Errorf("chrome group rate = %+v, want 5000/2500 B/s", rate)
	}

	view := m.View()
	if !strings.Contains(view, "I/O/s") {
		t.Errorf("view lacks the I/O column header:\n%s", view)
	}
	if !strings.Contains(view, "K/s") {
		t.Errorf("view lacks a compact I/O rate:\n%s", view)
	}
}

func TestCPUReportAndViewShape(t *testing.T) {
	m, _ := newTable(t)
	m = apply(t, m, sampleSystem(time.Unix(1, 0), 0))
	m = apply(t, m, sampleSystem(time.Unix(2, 0), 50))

	if !m.report.HasPrevious {
		t.Fatal("HasPrevious = false, want true")
	}
	if m.report.GroupPercents["exe:/opt/chrome/chrome"] <= 0 {
		t.Errorf("chrome CPU = %f, want > 0", m.report.GroupPercents["exe:/opt/chrome/chrome"])
	}

	view := m.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 20 {
		t.Fatalf("View() = %d lines, want 20", len(lines))
	}
	for index, line := range lines {
		if width := lipgloss.Width(line); width > 80 {
			t.Errorf("line %d = %d cells, want <= 80", index, width)
		}
	}
	if !strings.Contains(view, "CPU") || !strings.Contains(view, "RAM") || !strings.Contains(view, "PROGRAMA") {
		t.Errorf("view lacks the system header or the column header:\n%s", view)
	}
}
