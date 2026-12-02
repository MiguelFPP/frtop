package processdetail

import (
	"context"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/tui/keymap"
)

type fakeSystem struct {
	threads []domain.ThreadInfo
	err     error
}

func (f fakeSystem) SystemSnapshot(context.Context) (domain.SystemSnapshot, error) {
	return domain.SystemSnapshot{}, nil
}

func (f fakeSystem) Threads(context.Context, domain.ProcessRef) ([]domain.ThreadInfo, error) {
	return f.threads, f.err
}

func sampleGroup() (domain.ProcessGroup, []domain.Process) {
	processes := []domain.Process{
		{PID: 100, PPID: 1, Name: "chrome", Exe: "/opt/chrome/chrome", StartTicks: 10, RSS: 1 << 20, Threads: 4, Cmdline: "chrome --type=browser"},
		{PID: 101, PPID: 100, Name: "renderer", Exe: "/opt/chrome/chrome", StartTicks: 20, RSS: 512 << 10, Threads: 2},
	}
	groups, _ := domain.BuildProcessGroups(processes)

	return groups[0], processes
}

func TestGroupTree(t *testing.T) {
	group, _ := sampleGroup()

	m := New(keymap.Default(), nil)
	m.SetBounds(0, 0, 60, 20)
	m.SetData(Data{Group: group, OK: true})

	view := m.View()
	for _, want := range []string{"árbol del grupo", "chrome", "101", "●"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}

	lines := strings.Split(view, "\n")
	if len(lines) != 20 {
		t.Fatalf("View() = %d lines, want 20", len(lines))
	}
	for index, line := range lines {
		if width := lipgloss.Width(line); width > 60 {
			t.Errorf("line %d = %d cells, want <= 60", index, width)
		}
	}
}

func TestProcessThreads(t *testing.T) {
	group, processes := sampleGroup()
	system := fakeSystem{threads: []domain.ThreadInfo{
		{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 100},
		{TID: 101, Name: "renderer", State: domain.ProcessSleeping, StartTicks: 20, CPUTicks: 50},
	}}

	m := New(keymap.Default(), system)
	m.SetBounds(0, 0, 60, 20)

	cmd := m.SetData(Data{Group: group, Process: processes[0], IsProcess: true, OK: true})
	if cmd == nil {
		t.Fatal("SetData() did not return the thread command")
	}

	next, _ := m.Update(cmd())
	m = next

	view := m.View()
	for _, want := range []string{"hilos (2)", "tid 100", "chrome", "tid 101", "renderer"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}
}

func TestPlaceholderWithoutSelection(t *testing.T) {
	m := New(keymap.Default(), nil)
	m.SetBounds(0, 0, 40, 10)
	m.SetData(Data{})

	if !strings.Contains(m.View(), "selecciona un grupo o un proceso") {
		t.Errorf("view lacks the placeholder:\n%s", m.View())
	}
}
