package domain

import (
	"testing"
	"time"
)

func TestComputeIOUsage(t *testing.T) {
	prevProcesses := []Process{
		{PID: 100, PPID: 1, Name: "app", Exe: "/usr/bin/app", StartTicks: 10, ReadBytes: 1000, WriteBytes: 500, HasIO: true},
		{PID: 101, PPID: 100, Name: "app", Exe: "/usr/bin/app", StartTicks: 20, ReadBytes: 200, WriteBytes: 100, HasIO: true},
		{PID: 200, PPID: 1, Name: "quiet", Exe: "/usr/bin/quiet", StartTicks: 30, HasIO: false},
	}
	prevGroups, _ := BuildProcessGroups(prevProcesses)

	curProcesses := []Process{
		{PID: 100, PPID: 1, Name: "app", Exe: "/usr/bin/app", StartTicks: 10, ReadBytes: 5000, WriteBytes: 2500, HasIO: true},
		{PID: 101, PPID: 100, Name: "app", Exe: "/usr/bin/app", StartTicks: 20, ReadBytes: 200, WriteBytes: 700, HasIO: true},
		{PID: 200, PPID: 1, Name: "quiet", Exe: "/usr/bin/quiet", StartTicks: 30, ReadBytes: 999, HasIO: true},
		{PID: 300, PPID: 1, Name: "new", Exe: "/usr/bin/new", StartTicks: 40, ReadBytes: 999, HasIO: true},
	}
	curGroups, _ := BuildProcessGroups(curProcesses)

	report := ComputeIOUsage(
		SystemSnapshot{TakenAt: time.Unix(100, 0), Processes: prevProcesses, Groups: prevGroups},
		SystemSnapshot{TakenAt: time.Unix(102, 0), Processes: curProcesses, Groups: curGroups},
	)

	if !report.HasPrevious {
		t.Fatal("HasPrevious = false, want true")
	}

	app := report.ProcessRates[ProcessRef{PID: 100, StartTicks: 10}]
	if app.Read != 2000 || app.Write != 1000 {
		t.Errorf("pid 100 rate = %+v, want 2000/1000 B/s", app)
	}
	child := report.ProcessRates[ProcessRef{PID: 101, StartTicks: 20}]
	if child.Read != 0 || child.Write != 300 {
		t.Errorf("pid 101 rate = %+v, want 0/300 B/s", child)
	}
	if rate := report.ProcessRates[ProcessRef{PID: 200, StartTicks: 30}]; rate != (IORate{}) {
		t.Errorf("a process without a previous readable sample must stay at zero: %+v", rate)
	}
	if rate := report.ProcessRates[ProcessRef{PID: 300, StartTicks: 40}]; rate != (IORate{}) {
		t.Errorf("a new process must have no rate: %+v", rate)
	}

	group := report.GroupRates["exe:/usr/bin/app"]
	if group.Read != 2000 || group.Write != 1300 {
		t.Errorf("app group rate = %+v, want 2000/1300 B/s", group)
	}
}

func TestComputeIOUsageWithoutWindow(t *testing.T) {
	snapshot := SystemSnapshot{
		Processes: []Process{{PID: 1, StartTicks: 1, HasIO: true, ReadBytes: 10}},
	}

	report := ComputeIOUsage(SystemSnapshot{}, snapshot)
	if report.HasPrevious {
		t.Error("HasPrevious = true without a previous snapshot")
	}
	if len(report.ProcessRates) != 1 || report.ProcessRates[ProcessRef{PID: 1, StartTicks: 1}] != (IORate{}) {
		t.Errorf("the process must be present with a zero rate: %+v", report.ProcessRates)
	}

	report = ComputeIOUsage(
		SystemSnapshot{TakenAt: time.Unix(10, 0)},
		SystemSnapshot{TakenAt: time.Unix(9, 0)},
	)
	if report.HasPrevious {
		t.Error("HasPrevious = true with a non-positive window")
	}
}
