package cpupanel

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
)

func sampleSnapshot(taken time.Time, delta uint64) domain.SystemSnapshot {
	processes := []domain.Process{
		{PID: 100, Name: "chrome", Exe: "/opt/chrome/chrome", StartTicks: 10, CPUTicks: 100 + delta, RSS: 600 << 20, Threads: 42},
		{PID: 101, PPID: 100, Name: "renderer", Exe: "/opt/chrome/chrome", StartTicks: 20, CPUTicks: 50 + delta/2, RSS: 300 << 20, Threads: 18},
		{PID: 200, Name: "node", Exe: "/usr/bin/node", StartTicks: 30, CPUTicks: 10 + delta/10, RSS: 200 << 20, Threads: 6},
	}
	groups, _ := domain.BuildProcessGroups(processes)

	return domain.SystemSnapshot{
		TakenAt: taken,
		CPU: domain.CPUStats{
			Total: domain.CPUTicks{User: 2000 + delta*2, Idle: 3000},
			Cores: []domain.CPUTicks{
				{User: 1000 + delta, Idle: 1500},
				{User: 1000 + delta, Idle: 1500},
			},
			Load1: 1.24, Load5: 0.98, Load15: 0.71,
			Running: 3, Tasks: 120,
		},
		Memory:    domain.MemoryStats{Total: 20 << 30, Available: 9 << 30, Cached: 7 << 30, SwapTotal: 8 << 30, SwapFree: 6 << 30},
		Processes: processes,
		Groups:    groups,
	}
}

func TestHistoryOnlyAdvancesWithANewSnapshot(t *testing.T) {
	m := New()
	m.SetBounds(0, 0, 80, 24)

	first := sampleSnapshot(time.Unix(1, 0), 0)
	m.SetData(first, domain.ComputeCPUUsage(domain.SystemSnapshot{}, first))
	if got := m.total.Len(); got != 0 {
		t.Fatalf("the first snapshot must not enter the history: %d", got)
	}

	second := sampleSnapshot(time.Unix(2, 0), 200)
	report := domain.ComputeCPUUsage(first, second)
	m.SetData(second, report)
	if got := m.total.Len(); got != 1 {
		t.Fatalf("the second snapshot must enter the history: %d", got)
	}
	if len(m.cores) != 2 || m.cores[0].Len() != 1 {
		t.Errorf("core histories = %d, want two with one sample", len(m.cores))
	}

	m.SetData(second, report)
	if got := m.total.Len(); got != 1 {
		t.Errorf("a repeated snapshot must not duplicate the history: %d", got)
	}
}

func TestViewShape(t *testing.T) {
	m := New()
	m.SetBounds(0, 0, 80, 24)

	first := sampleSnapshot(time.Unix(1, 0), 0)
	m.SetData(first, domain.ComputeCPUUsage(domain.SystemSnapshot{}, first))
	second := sampleSnapshot(time.Unix(2, 0), 200)
	m.SetData(second, domain.ComputeCPUUsage(first, second))

	view := m.View()
	for _, want := range []string{"CPU", "global", "núcleos", "historial", "top programas", "chrome", "cpu0"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}

	lines := strings.Split(view, "\n")
	if len(lines) != 24 {
		t.Fatalf("View() = %d lines, want 24", len(lines))
	}
	for index, line := range lines {
		if width := lipgloss.Width(line); width > 80 {
			t.Errorf("line %d = %d cells, want <= 80", index, width)
		}
	}
}

func TestEmptyView(t *testing.T) {
	m := New()
	m.SetBounds(0, 0, 40, 10)

	if !strings.Contains(m.View(), "cargando CPU") {
		t.Errorf("empty view lacks the placeholder:\n%s", m.View())
	}

	m.SetError(domain.ErrUnsupported)
	if !strings.Contains(m.View(), "sistema no soportado") {
		t.Errorf("unsupported view lacks its message:\n%s", m.View())
	}
}
