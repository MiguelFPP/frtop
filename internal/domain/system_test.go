package domain

import (
	"math"
	"testing"
	"time"
)

func TestProcessState(t *testing.T) {
	tests := []struct {
		code  byte
		want  ProcessState
		short string
	}{
		{'R', ProcessRunning, "R"},
		{'S', ProcessSleeping, "S"},
		{'D', ProcessDiskSleep, "D"},
		{'Z', ProcessZombie, "Z"},
		{'T', ProcessStopped, "T"},
		{'t', ProcessTracing, "t"},
		{'X', ProcessDead, "X"},
		{'I', ProcessIdle, "I"},
		{'P', ProcessParked, "P"},
		{'?', ProcessUnknown, "?"},
	}

	for _, test := range tests {
		if got := ProcessStateOf(test.code); got != test.want {
			t.Errorf("ProcessStateOf(%q) = %q, want %q", test.code, got, test.want)
		}
		if got := test.want.Short(); got != test.short {
			t.Errorf("%q.Short() = %q, want %q", test.want, got, test.short)
		}
	}
}

func TestCPUTicks(t *testing.T) {
	ticks := CPUTicks{User: 10, Nice: 1, System: 5, Idle: 100, IOWait: 20, IRQ: 2, SoftIRQ: 3, Steal: 4}

	if got, want := ticks.Total(), uint64(145); got != want {
		t.Errorf("Total() = %d, want %d", got, want)
	}
	if got, want := ticks.Busy(), uint64(25); got != want {
		t.Errorf("Busy() = %d, want %d", got, want)
	}

	delta := CPUTicks{User: 15, Idle: 90}.Delta(CPUTicks{User: 10, Idle: 100})
	if delta.User != 5 || delta.Idle != 0 {
		t.Errorf("Delta() = %+v, want user 5 and idle 0", delta)
	}
}

func TestMemoryStats(t *testing.T) {
	memory := MemoryStats{
		Total:        1000,
		Available:    400,
		Cached:       300,
		SReclaimable: 20,
		Shmem:        10,
		SwapTotal:    500,
		SwapFree:     300,
	}

	if got, want := memory.Used(), uint64(600); got != want {
		t.Errorf("Used() = %d, want %d", got, want)
	}
	if got, want := memory.Cache(), uint64(310); got != want {
		t.Errorf("Cache() = %d, want %d", got, want)
	}
	if got, want := memory.SwapUsed(), uint64(200); got != want {
		t.Errorf("SwapUsed() = %d, want %d", got, want)
	}
	if got := memory.UsedPercent(); math.Abs(got-60) > 0.001 {
		t.Errorf("UsedPercent() = %f, want 60", got)
	}
	if got := memory.SwapPercent(); math.Abs(got-40) > 0.001 {
		t.Errorf("SwapPercent() = %f, want 40", got)
	}

	empty := MemoryStats{Total: 0, Available: 5, SwapTotal: 0, SwapFree: 5}
	if empty.Used() != 0 || empty.SwapUsed() != 0 || empty.UsedPercent() != 0 {
		t.Errorf("MemoryStats zero = %+v, want zeros", empty)
	}
}

func TestComputeCPUUsage(t *testing.T) {
	now := time.Now()
	prev := SystemSnapshot{
		TakenAt: now.Add(-time.Second),
		CPU: CPUStats{
			Total: CPUTicks{User: 100, Idle: 100},
			Cores: []CPUTicks{{User: 50, Idle: 50}, {User: 50, Idle: 50}},
		},
		Processes: []Process{
			{PID: 1, StartTicks: 10, Name: "a", CPUTicks: 100},
			{PID: 2, StartTicks: 20, Name: "b", CPUTicks: 50},
		},
	}
	cur := SystemSnapshot{
		TakenAt: now,
		CPU: CPUStats{
			Total: CPUTicks{User: 300, Idle: 200},
			Cores: []CPUTicks{{User: 150, Idle: 100}, {User: 150, Idle: 100}},
		},
		Processes: []Process{
			{PID: 1, StartTicks: 10, Name: "a", CPUTicks: 300},
			{PID: 2, StartTicks: 20, Name: "b", CPUTicks: 50},
		},
	}
	cur.Groups, _ = BuildProcessGroups(cur.Processes)

	report := ComputeCPUUsage(prev, cur)
	if !report.HasPrevious {
		t.Fatal("HasPrevious = false, want true")
	}
	if math.Abs(report.TotalPercent-66.6667) > 0.01 {
		t.Errorf("TotalPercent = %f, want 66.6667", report.TotalPercent)
	}
	if got, want := report.NCpu, 2; got != want {
		t.Errorf("NCpu = %d, want %d", got, want)
	}
	if got, want := report.PrevTotalTicks, uint64(200); got != want {
		t.Errorf("PrevTotalTicks = %d, want %d", got, want)
	}
	if got, want := report.CurTotalTicks, uint64(500); got != want {
		t.Errorf("CurTotalTicks = %d, want %d", got, want)
	}
	if math.Abs(report.UserPercent-66.6667) > 0.01 || math.Abs(report.IdlePercent-33.3333) > 0.01 {
		t.Errorf("breakdown = user %.4f idle %.4f, want 66.6667/33.3333", report.UserPercent, report.IdlePercent)
	}
	if sum := report.UserPercent + report.SystemPercent + report.IOWaitPercent + report.IdlePercent; math.Abs(sum-100) > 0.01 {
		t.Errorf("breakdown sums to %f, want 100", sum)
	}
	if len(report.CorePercents) != 2 || math.Abs(report.CorePercents[0]-66.6667) > 0.01 {
		t.Errorf("CorePercents = %v, want two cores around 66.6667", report.CorePercents)
	}
	if got := report.ProcessPercents[ProcessRef{PID: 1, StartTicks: 10}]; math.Abs(got-133.3333) > 0.01 {
		t.Errorf("process 1 percent = %f, want 133.3333", got)
	}
	if got := report.ProcessPercents[ProcessRef{PID: 2, StartTicks: 20}]; got != 0 {
		t.Errorf("process 2 percent = %f, want 0", got)
	}
	if got := report.GroupPercents["name:a"]; math.Abs(got-133.3333) > 0.01 {
		t.Errorf("group a percent = %f, want 133.3333", got)
	}
}

func TestComputeCPUUsageWithoutPrevious(t *testing.T) {
	cur := SystemSnapshot{
		CPU:       CPUStats{Total: CPUTicks{User: 100, Idle: 100}},
		Processes: []Process{{PID: 1, Name: "a"}},
	}
	cur.Groups, _ = BuildProcessGroups(cur.Processes)

	report := ComputeCPUUsage(SystemSnapshot{}, cur)
	if report.HasPrevious {
		t.Error("HasPrevious = true, want false")
	}
	if report.NCpu != 1 || report.CurTotalTicks != 200 || report.PrevTotalTicks != 0 {
		t.Errorf("totals = ncpu %d prev %d cur %d, want 1/0/200",
			report.NCpu, report.PrevTotalTicks, report.CurTotalTicks)
	}
	if len(report.ProcessPercents) != 1 || report.ProcessPercents[ProcessRef{PID: 1}] != 0 {
		t.Errorf("ProcessPercents = %v, want a zero entry", report.ProcessPercents)
	}
	if len(report.GroupPercents) != 1 || report.GroupPercents["name:a"] != 0 {
		t.Errorf("GroupPercents = %v, want a zero entry", report.GroupPercents)
	}
}

func TestComputeThreadUsage(t *testing.T) {
	prev := []ThreadInfo{{TID: 10, StartTicks: 5, CPUTicks: 100}, {TID: 11, StartTicks: 6, CPUTicks: 50}}
	cur := []ThreadInfo{{TID: 10, StartTicks: 5, CPUTicks: 200}, {TID: 11, StartTicks: 6, CPUTicks: 50}}

	report := ComputeThreadUsage(prev, cur, 1000, 1300, 2)
	if !report.HasPrevious {
		t.Fatal("HasPrevious = false, want true")
	}
	if got := report.Percents[ThreadRef{TID: 10, StartTicks: 5}]; math.Abs(got-66.6667) > 0.01 {
		t.Errorf("thread 10 percent = %f, want 66.6667", got)
	}
	if got := report.Percents[ThreadRef{TID: 11, StartTicks: 6}]; got != 0 {
		t.Errorf("thread 11 percent = %f, want 0", got)
	}

	if empty := ComputeThreadUsage(nil, cur, 0, 1300, 2); empty.HasPrevious {
		t.Error("empty previous: HasPrevious = true, want false")
	}
}
