package mempanel

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
)

func sampleSnapshot(taken time.Time) domain.SystemSnapshot {
	processes := []domain.Process{
		{PID: 100, Name: "chrome", Exe: "/opt/chrome/chrome", StartTicks: 10, RSS: 600 << 20, Threads: 42},
		{PID: 200, Name: "node", Exe: "/usr/bin/node", StartTicks: 30, RSS: 200 << 20, Threads: 6},
	}
	groups, _ := domain.BuildProcessGroups(processes)

	return domain.SystemSnapshot{
		TakenAt: taken,
		Memory: domain.MemoryStats{
			Total: 20 << 30, Available: 9 << 30, Cached: 7 << 30,
			Buffers: 1 << 30, SwapTotal: 8 << 30, SwapFree: 6 << 30,
			Dirty: 12 << 20,
		},
		Processes: processes,
		Groups:    groups,
	}
}

func TestHistoryOnlyAdvancesWithANewSnapshot(t *testing.T) {
	m := New()
	m.SetBounds(0, 0, 80, 24)

	first := sampleSnapshot(time.Unix(1, 0))
	m.SetData(first)
	if got := m.used.Len(); got != 1 {
		t.Fatalf("the first memory snapshot must enter the history: %d", got)
	}
	if got := m.swap.Len(); got != 1 {
		t.Errorf("the first swap sample must enter the history: %d", got)
	}

	m.SetData(first)
	if got := m.used.Len(); got != 1 {
		t.Errorf("a repeated snapshot must not duplicate the history: %d", got)
	}
}

func TestViewShape(t *testing.T) {
	m := New()
	m.SetBounds(0, 0, 80, 24)
	m.SetData(sampleSnapshot(time.Unix(1, 0)))

	view := m.View()
	for _, want := range []string{"Memoria", "usada", "composición", "top programas por rss", "swap", "chrome"} {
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

	if !strings.Contains(m.View(), "cargando memoria") {
		t.Errorf("empty view lacks the placeholder:\n%s", m.View())
	}

	m.SetError(domain.ErrUnsupported)
	if !strings.Contains(m.View(), "sistema no soportado") {
		t.Errorf("unsupported view lacks its message:\n%s", m.View())
	}
}
