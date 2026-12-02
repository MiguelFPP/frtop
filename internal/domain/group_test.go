package domain

import (
	"strconv"
	"testing"
)

func TestBuildProcessGroups(t *testing.T) {
	processes := []Process{
		{PID: 100, PPID: 1, Name: "chrome", Exe: "/opt/chrome/chrome", StartTicks: 10, RSS: 100, Swap: 10, Threads: 4},
		{PID: 101, PPID: 100, Name: "chrome", Exe: "/opt/chrome/chrome", StartTicks: 20, RSS: 50, Swap: 10, Threads: 2},
		{PID: 200, PPID: 1, Name: "node", Exe: "/usr/bin/node", Args: []string{"node", "/opt/app/main.js"}, StartTicks: 30},
		{PID: 201, PPID: 1, Name: "node", Exe: "/usr/bin/node", Args: []string{"node", "/opt/app/worker.js"}, StartTicks: 31},
		{PID: 300, PPID: 2, Name: "kworker/0:1", KernelThread: true, StartTicks: 40},
		{PID: 400, PPID: 1, Name: "cupsd", Cmdline: "/usr/sbin/cupsd -f", StartTicks: 50},
		{PID: 500, PPID: 1, Name: "mystery", StartTicks: 60},
	}

	groups, truncated := BuildProcessGroups(processes)
	if truncated {
		t.Error("truncated = true, want false")
	}

	byID := make(map[string]ProcessGroup, len(groups))
	for _, group := range groups {
		byID[group.ID] = group
	}

	chrome, ok := byID["exe:/opt/chrome/chrome"]
	if !ok {
		t.Fatalf("missing chrome group: %v", keysOf(byID))
	}
	if chrome.Label != "chrome" || chrome.Kind != GroupExe {
		t.Errorf("chrome = %+v, want label chrome and kind exe", chrome)
	}
	if chrome.ProcessCount != 2 || chrome.TotalRSS != 150 || chrome.TotalSwap != 20 || chrome.ThreadCount != 6 || chrome.MaxRSS != 100 {
		t.Errorf("chrome totals = %+v, want 2 processes, 150 rss, 20 swap, 6 threads, max 100", chrome)
	}
	if len(chrome.Roots) != 1 || chrome.Roots[0].Process.PID != 100 {
		t.Fatalf("chrome roots = %+v, want pid 100", chrome.Roots)
	}
	if len(chrome.Roots[0].Children) != 1 || chrome.Roots[0].Children[0].Process.PID != 101 {
		t.Errorf("chrome tree = %+v, want pid 101 as child of 100", chrome.Roots[0])
	}

	for _, id := range []string{"script:/usr/bin/node:/opt/app/main.js", "script:/usr/bin/node:/opt/app/worker.js"} {
		group, ok := byID[id]
		if !ok {
			t.Errorf("missing interpreter group %q: %v", id, keysOf(byID))
			continue
		}
		if group.Kind != GroupScript {
			t.Errorf("%q kind = %q, want script", id, group.Kind)
		}
	}

	if group, ok := byID["kernel:kworker/0:1"]; !ok || group.Kind != GroupKernel {
		t.Errorf("kernel group = %+v (ok=%v), want kind kernel", group, ok)
	}
	if group, ok := byID["path:/usr/sbin/cupsd"]; !ok || group.Label != "cupsd" {
		t.Errorf("cupsd group = %+v (ok=%v), want path fallback with label cupsd", group, ok)
	}
	if group, ok := byID["name:mystery"]; !ok || group.Label != "mystery" {
		t.Errorf("mystery group = %+v (ok=%v), want name fallback", group, ok)
	}
}

func TestBuildProcessGroupsEmpty(t *testing.T) {
	groups, truncated := BuildProcessGroups(nil)
	if groups != nil || truncated {
		t.Errorf("BuildProcessGroups(nil) = %v, %v; want nil, false", groups, truncated)
	}
}

func TestInterpreterScript(t *testing.T) {
	tests := []struct {
		exe  string
		args []string
		want string
		ok   bool
	}{
		{"/usr/bin/node", []string{"node", "/opt/app/main.js"}, "/opt/app/main.js", true},
		{"/usr/bin/python3.12", []string{"python3.12", "script.py"}, "script.py", true},
		{"/usr/bin/python3", []string{"python3", "-m", "http.server"}, "", false},
		{"/usr/bin/python3", []string{"python3", "-c", "print(1)"}, "", false},
		{"/usr/bin/java", []string{"java", "-jar", "/opt/app/app.jar"}, "/opt/app/app.jar", true},
		{"/usr/bin/bash", []string{"bash", "-x", "/opt/scripts/build.sh"}, "/opt/scripts/build.sh", true},
		{"/usr/bin/bash", []string{"bash"}, "", false},
		{"/usr/bin/node", []string{"node", "--inspect", "app.js"}, "app.js", true},
		{"/usr/bin/node", []string{"node", "--version"}, "", false},
	}

	for _, test := range tests {
		got, ok := interpreterScript(test.exe, test.args)
		if got != test.want || ok != test.ok {
			t.Errorf("interpreterScript(%q, %v) = %q, %v; want %q, %v", test.exe, test.args, got, ok, test.want, test.ok)
		}
	}
}

func TestBuildProcessGroupsTruncates(t *testing.T) {
	processes := make([]Process, 0, MaxGroups+3)
	for index := 0; index <= MaxGroups+2; index++ {
		processes = append(processes, Process{
			PID:        index + 1,
			PPID:       1,
			Name:       "proc",
			Exe:        "/bin/proc" + strconv.Itoa(index),
			RSS:        uint64(index),
			StartTicks: uint64(index),
		})
	}

	groups, truncated := BuildProcessGroups(processes)
	if !truncated {
		t.Error("truncated = false, want true")
	}
	if len(groups) != MaxGroups {
		t.Errorf("len(groups) = %d, want %d", len(groups), MaxGroups)
	}
}

func keysOf(groups map[string]ProcessGroup) []string {
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}

	return keys
}
