package processdetail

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
	threads   []domain.ThreadInfo
	memory    domain.MemoryDetail
	err       error
	memoryErr error
}

func (f fakeSystem) SystemSnapshot(context.Context) (domain.SystemSnapshot, error) {
	return domain.SystemSnapshot{}, nil
}

func (f fakeSystem) Threads(context.Context, domain.ProcessRef) ([]domain.ThreadInfo, error) {
	return f.threads, f.err
}

func (f fakeSystem) Memory(context.Context, domain.ProcessRef) (domain.MemoryDetail, error) {
	return f.memory, f.memoryErr
}

// sequenceSystem serves one thread sample per call, so a test can build a delta.
type sequenceSystem struct {
	samples [][]domain.ThreadInfo
	calls   int
}

func (s *sequenceSystem) SystemSnapshot(context.Context) (domain.SystemSnapshot, error) {
	return domain.SystemSnapshot{}, nil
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
	return domain.MemoryDetail{}, nil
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

func TestThreadCPUPercent(t *testing.T) {
	group, processes := sampleGroup()
	system := &sequenceSystem{samples: [][]domain.ThreadInfo{
		{{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 100}},
		{{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 200}},
	}}

	m := New(keymap.Default(), system)
	m.SetBounds(0, 0, 60, 20)

	cmd := m.SetData(Data{
		Group: group, Process: processes[0], IsProcess: true, OK: true,
		SnapshotAt: time.Unix(1, 0),
		Report:     domain.CPUReport{CurTotalTicks: 1000, NCpu: 2},
	})
	if cmd == nil {
		t.Fatal("the first snapshot must read the threads")
	}
	next, _ := m.Update(cmd())
	m = next

	if !strings.Contains(m.View(), "cpu —") {
		t.Errorf("the first thread sample has no delta:\n%s", m.View())
	}

	cmd = m.SetData(Data{
		Group: group, Process: processes[0], IsProcess: true, OK: true,
		SnapshotAt: time.Unix(2, 0),
		Report:     domain.CPUReport{CurTotalTicks: 1300, NCpu: 2},
	})
	if cmd == nil {
		t.Fatal("a new snapshot must read the threads again")
	}
	next, _ = m.Update(cmd())
	m = next

	if !strings.Contains(m.View(), "cpu 66.7%") {
		t.Errorf("the thread percentage is missing:\n%s", m.View())
	}
}

func TestProcessMemoryAndIO(t *testing.T) {
	group, processes := sampleGroup()
	processes[0].HasIO = true
	processes[0].ReadBytes = 2 << 20
	processes[0].WriteBytes = 1 << 20

	system := fakeSystem{
		threads: []domain.ThreadInfo{{TID: 100, Name: "chrome", State: domain.ProcessRunning, StartTicks: 10, CPUTicks: 100}},
		memory: domain.MemoryDetail{
			PSS:          700 << 10,
			SharedClean:  100 << 10,
			SharedDirty:  20 << 10,
			PrivateClean: 500 << 10,
			PrivateDirty: 80 << 10,
			Swap:         32 << 10,
		},
	}

	m := New(keymap.Default(), system)
	m.SetBounds(0, 0, 80, 24)

	cmd := m.SetData(Data{
		Group: group, Process: processes[0], IsProcess: true, OK: true,
		SnapshotAt: time.Unix(1, 0),
		IO: domain.IOReport{
			HasPrevious: true,
			ProcessRates: map[domain.ProcessRef]domain.IORate{
				processes[0].Ref(): {Read: 1 << 20, Write: 512 << 10},
			},
		},
	})
	if cmd == nil {
		t.Fatal("SetData() did not return the detail command")
	}

	next, _ := m.Update(cmd())
	m = next

	view := m.View()
	for _, want := range []string{"pss 700K", "privada 580K", "compartida 120K", "swap 32K", "lec 1.0 MiB/s", "esc 512 KiB/s", "total 2M/1M"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}
}

func TestProcessMemoryDenied(t *testing.T) {
	group, processes := sampleGroup()

	system := fakeSystem{memoryErr: domain.ErrPermissionDenied}
	m := New(keymap.Default(), system)
	m.SetBounds(0, 0, 80, 24)

	cmd := m.SetData(Data{Group: group, Process: processes[0], IsProcess: true, OK: true})
	if cmd == nil {
		t.Fatal("SetData() did not return the detail command")
	}

	next, _ := m.Update(cmd())
	m = next

	if !strings.Contains(m.View(), "sin permisos para leer smaps_rollup") {
		t.Errorf("view lacks the permission hint:\n%s", m.View())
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
