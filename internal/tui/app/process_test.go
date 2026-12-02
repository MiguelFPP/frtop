package app

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
)

type staticSystem struct {
	snapshot domain.SystemSnapshot
	threads  []domain.ThreadInfo
}

func (s *staticSystem) SystemSnapshot(context.Context) (domain.SystemSnapshot, error) {
	return s.snapshot, nil
}

func (s *staticSystem) Threads(context.Context, domain.ProcessRef) ([]domain.ThreadInfo, error) {
	return s.threads, nil
}

func (s *staticSystem) Memory(context.Context, domain.ProcessRef) (domain.MemoryDetail, error) {
	return domain.MemoryDetail{PSS: 100 << 20}, nil
}

func processSnapshot(taken time.Time, delta uint64) domain.SystemSnapshot {
	processes := []domain.Process{
		{PID: 100, PPID: 1, Name: "chrome", User: "oda", Exe: "/opt/chrome/chrome", StartTicks: 10, CPUTicks: 100 + delta, RSS: 600 << 20, ReadBytes: 1000 + delta*100, WriteBytes: 500 + delta*50, HasIO: true, Threads: 42, Cmdline: "chrome --type=browser"},
		{PID: 101, PPID: 100, Name: "renderer", User: "oda", Exe: "/opt/chrome/chrome", StartTicks: 20, CPUTicks: 50 + delta/2, RSS: 320 << 20, Threads: 18},
		{PID: 102, PPID: 100, Name: "gpu-process", User: "oda", Exe: "/opt/chrome/chrome", StartTicks: 21, CPUTicks: 10 + delta/4, RSS: 90 << 20, Threads: 9},
		{PID: 200, PPID: 1, Name: "node", User: "oda", Exe: "/usr/bin/node", Args: []string{"node", "/opt/app/main.js"}, StartTicks: 30, CPUTicks: 10 + delta/10, RSS: 210 << 20, ReadBytes: 500 + delta*10, HasIO: true, Threads: 6, Cmdline: "node /opt/app/main.js"},
		{PID: 300, PPID: 2, Name: "kworker/0:1", KernelThread: true, StartTicks: 40},
	}
	groups, _ := domain.BuildProcessGroups(processes)

	return domain.SystemSnapshot{
		TakenAt: taken,
		CPU: domain.CPUStats{
			Total: domain.CPUTicks{User: 2000 + delta*2, Idle: 3000},
			Cores: []domain.CPUTicks{
				{User: 1000 + delta, Idle: 1500}, {User: 1000 + delta, Idle: 1500},
			},
			Load1: 1.24, Load5: 0.98, Load15: 0.71,
		},
		Memory:    domain.MemoryStats{Total: 20 << 30, Available: 9 << 30, Cached: 7 << 30, SwapTotal: 8 << 30, SwapFree: 6 << 30},
		Processes: processes,
		Groups:    groups,
	}
}

func loadSystemOnce(t *testing.T, m Model) Model {
	t.Helper()

	batch, ok := m.processes.Init()().(tea.BatchMsg)
	if !ok || len(batch) == 0 {
		t.Fatal("processes.Init() did not return the load batch")
	}

	return applyMsg(t, m, batch[0]())
}

type sequenceSystem struct {
	snapshot domain.SystemSnapshot
	samples  [][]domain.ThreadInfo
	calls    int
}

func (s *sequenceSystem) SystemSnapshot(context.Context) (domain.SystemSnapshot, error) {
	return s.snapshot, nil
}

func (s *sequenceSystem) Threads(context.Context, domain.ProcessRef) ([]domain.ThreadInfo, error) {
	if len(s.samples) == 0 {
		return nil, nil
	}

	index := min(s.calls, len(s.samples)-1)
	s.calls++

	return s.samples[index], nil
}

func (s *sequenceSystem) Memory(context.Context, domain.ProcessRef) (domain.MemoryDetail, error) {
	return domain.MemoryDetail{PSS: 100 << 20}, nil
}

func feed(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()

	next, cmd := m.Update(msg)
	model, ok := next.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want app.Model", next)
	}

	return drain(t, model, cmd)
}

func loadSystemStep(t *testing.T, m Model) Model {
	t.Helper()

	batch, ok := m.processes.Init()().(tea.BatchMsg)
	if !ok || len(batch) == 0 {
		t.Fatal("processes.Init() did not return the load batch")
	}

	return feed(t, m, batch[0]())
}

func TestThreadCPUPercentIntegration(t *testing.T) {
	t.Parallel()

	system := &sequenceSystem{
		snapshot: processSnapshot(time.Unix(1, 0), 0),
		samples: [][]domain.ThreadInfo{
			{{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 100}},
			{{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 300}},
		},
	}

	deps := testDeps()
	deps.System = system
	deps.Monitor = staticMonitor{snapshot: twoPorts()}

	m := New(deps)
	m = loadSystemStep(t, m)

	system.snapshot = processSnapshot(time.Unix(2, 0), 200)
	m = loadSystemStep(t, m)

	m = update(t, m, key(tea.KeyEnter))
	m, cmd := press(t, m, typed('j'))
	m = drain(t, m, cmd)

	if !strings.Contains(m.View().Content, "hilos (1)") {
		t.Fatalf("the first thread sample is missing:\n%s", m.View().Content)
	}

	system.snapshot = processSnapshot(time.Unix(3, 0), 400)
	m = loadSystemStep(t, m)

	view := m.View().Content
	if !strings.Contains(view, "cpu 100.0%") {
		t.Errorf("the per-thread percentage is missing:\n%s", view)
	}
}

func TestSystemModulesIntegration(t *testing.T) {
	t.Parallel()

	system := &staticSystem{snapshot: processSnapshot(time.Unix(1, 0), 0)}
	deps := testDeps()
	deps.System = system
	deps.Monitor = staticMonitor{snapshot: twoPorts()}

	m := New(deps)
	m = loadSystemOnce(t, m)

	system.snapshot = processSnapshot(time.Unix(2, 0), 200)
	m = loadSystemOnce(t, m)
	m = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	m = update(t, m, typed('2'))
	cpuView := m.View().Content
	for _, want := range []string{"CPU", "global", "núcleos", "historial", "top programas", "chrome", "? ayuda", ", config"} {
		if !strings.Contains(cpuView, want) {
			t.Errorf("CPU view lacks %q:\n%s", want, cpuView)
		}
	}
	checkRenderWidth(t, cpuView, 30, 100)

	m = update(t, m, typed('3'))
	memView := m.View().Content
	for _, want := range []string{"Memoria", "usada", "composición", "swap", "top programas por rss", "chrome"} {
		if !strings.Contains(memView, want) {
			t.Errorf("memory view lacks %q:\n%s", want, memView)
		}
	}
	checkRenderWidth(t, memView, 30, 100)

	m = update(t, m, typed('1'))
	if m.Tab() != ProcessesTab {
		t.Errorf("Tab() = %v after 1, want processes", m.Tab())
	}
}

func checkRenderWidth(t *testing.T, content string, height, width int) {
	t.Helper()

	lines := strings.Split(content, "\n")
	if len(lines) != height {
		t.Fatalf("render = %d lines, want %d", len(lines), height)
	}
	for index, line := range lines {
		if got := lipgloss.Width(line); got > width {
			t.Errorf("line %d = %d cells, want <= %d", index, got, width)
		}
	}
}

func TestProcessViewIntegration(t *testing.T) {
	t.Parallel()

	system := &staticSystem{
		snapshot: processSnapshot(time.Unix(1, 0), 0),
		threads: []domain.ThreadInfo{
			{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 120},
			{TID: 101, Name: "renderer", State: domain.ProcessSleeping, StartTicks: 11, CPUTicks: 80},
		},
	}

	deps := testDeps()
	deps.System = system
	deps.Monitor = staticMonitor{snapshot: twoPorts()}

	m := New(deps)
	m = loadSystemOnce(t, m)

	system.snapshot = processSnapshot(time.Unix(2, 0), 200)
	m = loadSystemOnce(t, m)

	m = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 32})

	view := m.View().Content
	for _, want := range []string{
		"1 Procesos", "CPU", "RAM", "PROGRAMA", "chrome", "main.js",
		"árbol del grupo", "3 procesos", "procesos: 4", "2 grupos",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}

	lines := strings.Split(view, "\n")
	if len(lines) != 32 {
		t.Fatalf("render = %d lines, want 32", len(lines))
	}
	for index, line := range lines {
		if width := lipgloss.Width(line); width > 110 {
			t.Errorf("line %d = %d cells, want <= 110", index, width)
		}
	}

	m = update(t, m, key(tea.KeyEnter))
	m, cmd := press(t, m, typed('j'))
	m = drain(t, m, cmd)

	view = m.View().Content
	for _, want := range []string{"nombre: chrome", "pid 100", "hilos (2)", "tid 100"} {
		if !strings.Contains(view, want) {
			t.Errorf("process detail lacks %q:\n%s", want, view)
		}
	}
}
