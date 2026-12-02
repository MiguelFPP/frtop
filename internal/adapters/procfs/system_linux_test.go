//go:build linux

package procfs

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/MiguelFPP/frtop/internal/domain"
)

func systemStatFile(pid int, comm string, state byte, ppid int, utime, stime uint64, threads int, startTicks, rssPages uint64) string {
	fields := make([]string, 22)
	for index := range fields {
		fields[index] = "0"
	}

	fields[0] = string(state)
	fields[1] = strconv.Itoa(ppid)
	fields[11] = strconv.FormatUint(utime, 10)
	fields[12] = strconv.FormatUint(stime, 10)
	fields[17] = strconv.Itoa(threads)
	fields[19] = strconv.FormatUint(startTicks, 10)
	fields[21] = strconv.FormatUint(rssPages, 10)

	return fmt.Sprintf("%d (%s) %s\n", pid, comm, strings.Join(fields, " "))
}

func systemStatusFile(pid int, name string, ppid int, uid uint32, rssKiB, swapKiB uint64, threads int) string {
	uidText := strconv.FormatUint(uint64(uid), 10)

	return "Name:\t" + name + "\n" +
		"State:\tS (sleeping)\n" +
		"PPid:\t" + strconv.Itoa(ppid) + "\n" +
		"Uid:\t" + uidText + "\t" + uidText + "\t" + uidText + "\t" + uidText + "\n" +
		"VmRSS:\t   " + strconv.FormatUint(rssKiB, 10) + " kB\n" +
		"VmSwap:\t   " + strconv.FormatUint(swapKiB, 10) + " kB\n" +
		"Threads:\t" + strconv.Itoa(threads) + "\n"
}

func buildSystemFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	writeFixture(t, filepath.Join(root, "stat"),
		"cpu  1000 10 400 8000 500 0 0 0 0 0\n"+
			"cpu0 500 5 200 4000 250 0 0 0 0 0\n"+
			"cpu1 500 5 200 4000 250 0 0 0 0 0\n"+
			"btime 1700000000\n"+
			"processes 900\n")

	writeFixture(t, filepath.Join(root, "meminfo"),
		"MemTotal:       1000 kB\n"+
			"MemFree:         100 kB\n"+
			"MemAvailable:    400 kB\n"+
			"Buffers:          50 kB\n"+
			"Cached:          300 kB\n"+
			"SReclaimable:     20 kB\n"+
			"Shmem:            10 kB\n"+
			"SwapTotal:       500 kB\n"+
			"SwapFree:        300 kB\n"+
			"Dirty:             1 kB\n"+
			"Writeback:         2 kB\n")

	writeFixture(t, filepath.Join(root, "loadavg"), "0.50 0.40 0.30 3/100 12345\n")

	chrome := filepath.Join(root, "100")
	writeFixture(t, filepath.Join(chrome, "status"), systemStatusFile(100, "chrome", 1, 0, 1024, 128, 4))
	writeFixture(t, filepath.Join(chrome, "stat"), systemStatFile(100, "chrome", 'R', 1, 100, 50, 4, 5000, 100))
	writeFixture(t, filepath.Join(chrome, "cmdline"), "chrome\x00--type=browser\x00")
	writeFixture(t, filepath.Join(chrome, "cgroup"), "0::/user.slice/app-flatpak-chrome.scope\n")
	linkFixture(t, filepath.Join(chrome, "exe"), "/opt/chrome/chrome")
	writeFixture(t, filepath.Join(chrome, "task", "100", "stat"), systemStatFile(100, "chrome", 'S', 1, 60, 20, 1, 5000, 10))
	writeFixture(t, filepath.Join(chrome, "task", "101", "stat"), systemStatFile(101, "renderer", 'S', 1, 40, 30, 1, 5001, 10))

	renderer := filepath.Join(root, "101")
	writeFixture(t, filepath.Join(renderer, "status"), systemStatusFile(101, "chrome", 100, 0, 512, 64, 2))
	writeFixture(t, filepath.Join(renderer, "stat"), systemStatFile(101, "chrome", 'S', 100, 20, 10, 2, 5100, 50))
	writeFixture(t, filepath.Join(renderer, "cmdline"), "chrome\x00--type=renderer\x00")
	writeFixture(t, filepath.Join(renderer, "cgroup"), "0::/user.slice/app-flatpak-chrome.scope\n")
	linkFixture(t, filepath.Join(renderer, "exe"), "/opt/chrome/chrome")

	node := filepath.Join(root, "200")
	writeFixture(t, filepath.Join(node, "status"), systemStatusFile(200, "node", 1, 0, 256, 0, 1))
	writeFixture(t, filepath.Join(node, "stat"), systemStatFile(200, "node", 'S', 1, 10, 5, 1, 6000, 64))
	writeFixture(t, filepath.Join(node, "cmdline"), "node\x00/opt/app/main.js\x00")
	writeFixture(t, filepath.Join(node, "cgroup"), "0::/user.slice/app-gnome-so.pen.herdr.scope\n")
	linkFixture(t, filepath.Join(node, "exe"), "/usr/bin/node")

	kernel := filepath.Join(root, "300")
	writeFixture(t, filepath.Join(kernel, "status"), systemStatusFile(300, "kworker/0:1", 2, 0, 0, 0, 1))
	writeFixture(t, filepath.Join(kernel, "stat"), systemStatFile(300, "kworker/0:1", 'S', 2, 1, 1, 1, 7000, 0))
	writeFixture(t, filepath.Join(kernel, "cmdline"), "")

	cupsd := filepath.Join(root, "400")
	writeFixture(t, filepath.Join(cupsd, "status"), systemStatusFile(400, "cupsd", 1, 0, 128, 0, 1))
	writeFixture(t, filepath.Join(cupsd, "stat"), systemStatFile(400, "cupsd", 'S', 1, 5, 5, 1, 8000, 32))
	writeFixture(t, filepath.Join(cupsd, "cmdline"), "/usr/sbin/cupsd\x00-f\x00")
	writeFixture(t, filepath.Join(cupsd, "cgroup"), "0::/system.slice/cups.service\n")

	zombie := filepath.Join(root, "401")
	writeFixture(t, filepath.Join(zombie, "status"), systemStatusFile(401, "zombie", 1, 0, 0, 0, 1))
	writeFixture(t, filepath.Join(zombie, "stat"), systemStatFile(401, "zombie", 'Z', 1, 0, 0, 1, 8100, 0))
	writeFixture(t, filepath.Join(zombie, "cmdline"), "")

	return root
}

func newSystemFixtureService(t *testing.T) *Service {
	t.Helper()

	service, err := New(buildSystemFixture(t))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	service.users = &userCache{
		lookup:  func(id string) (string, error) { return "user-" + id, nil },
		entries: make(map[uint32]string, 4),
	}

	return service
}

func TestSystemSnapshot(t *testing.T) {
	service := newSystemFixtureService(t)

	snapshot, err := service.SystemSnapshot(context.Background())
	if err != nil {
		t.Fatalf("SystemSnapshot() error = %v", err)
	}

	if snapshot.Truncated {
		t.Error("Truncated = true, want false")
	}
	if snapshot.BootTime.Unix() != 1700000000 {
		t.Errorf("BootTime = %v, want 1700000000", snapshot.BootTime)
	}
	if snapshot.CPU.Total.Total() != 9910 || len(snapshot.CPU.Cores) != 2 {
		t.Errorf("CPU = %+v, want 9910 total ticks and 2 cores", snapshot.CPU)
	}
	if snapshot.CPU.Load1 != 0.5 || snapshot.CPU.Running != 3 || snapshot.CPU.Tasks != 100 {
		t.Errorf("load = %+v, want 0.5 / 3 / 100", snapshot.CPU)
	}
	if snapshot.Memory.Total != 1000*1024 || snapshot.Memory.Used() != 600*1024 || snapshot.Memory.Cache() != 310*1024 {
		t.Errorf("memory = %+v, want total 1000 KiB, used 600 KiB, cache 310 KiB", snapshot.Memory)
	}

	chrome, ok := snapshot.Process(domain.ProcessRef{PID: 100, StartTicks: 5000})
	if !ok {
		t.Fatalf("process 100 not found")
	}
	if chrome.State != domain.ProcessRunning || chrome.PPID != 1 || chrome.CPUTicks != 150 || chrome.Threads != 4 {
		t.Errorf("chrome = %+v, want running, ppid 1, 150 ticks, 4 threads", chrome)
	}
	if chrome.RSS != 1024*1024 || chrome.Swap != 128*1024 || chrome.User != "user-0" {
		t.Errorf("chrome memory = %+v, want 1 MiB rss, 128 KiB swap, user-0", chrome)
	}
	if chrome.Exe != "/opt/chrome/chrome" || chrome.Cgroup != "/user.slice/app-flatpak-chrome.scope" {
		t.Errorf("chrome metadata = exe %q cgroup %q", chrome.Exe, chrome.Cgroup)
	}
	if len(chrome.Args) != 2 || chrome.Args[0] != "chrome" || chrome.Args[1] != "--type=browser" {
		t.Errorf("chrome args = %v, want the two cmdline arguments", chrome.Args)
	}

	kernel, ok := snapshot.Process(domain.ProcessRef{PID: 300, StartTicks: 7000})
	if !ok || !kernel.KernelThread {
		t.Errorf("kernel thread = %+v (ok=%v), want flagged", kernel, ok)
	}

	cupsd, ok := snapshot.Process(domain.ProcessRef{PID: 400, StartTicks: 8000})
	if !ok || cupsd.Exe != "" || cupsd.Cmdline != "/usr/sbin/cupsd -f" {
		t.Errorf("cupsd = %+v (ok=%v), want no exe and the cmdline fallback", cupsd, ok)
	}

	zombie, ok := snapshot.Process(domain.ProcessRef{PID: 401, StartTicks: 8100})
	if !ok || zombie.State != domain.ProcessZombie {
		t.Errorf("zombie = %+v (ok=%v), want state zombie", zombie, ok)
	}

	groups := make(map[string]domain.ProcessGroup, len(snapshot.Groups))
	for _, group := range snapshot.Groups {
		groups[group.ID] = group
	}

	chromeGroup, ok := groups["exe:/opt/chrome/chrome"]
	if !ok {
		t.Fatalf("missing chrome group: %v", snapshot.Groups)
	}
	if chromeGroup.ProcessCount != 2 || chromeGroup.TotalRSS != 1536*1024 || chromeGroup.ThreadCount != 6 {
		t.Errorf("chrome group = %+v, want 2 processes, 1536 KiB rss, 6 threads", chromeGroup)
	}
	if len(chromeGroup.Roots) != 1 || len(chromeGroup.Roots[0].Children) != 1 {
		t.Errorf("chrome group tree = %+v, want one root with one child", chromeGroup.Roots)
	}
	if _, ok := groups["script:/usr/bin/node:/opt/app/main.js"]; !ok {
		t.Errorf("missing node script group: %v", groups)
	}
	if _, ok := groups["kernel:kworker/0:1"]; !ok {
		t.Errorf("missing kernel group: %v", groups)
	}
	if _, ok := groups["path:/usr/sbin/cupsd"]; !ok {
		t.Errorf("missing cupsd group: %v", groups)
	}
	if _, ok := groups["name:zombie"]; !ok {
		t.Errorf("missing zombie group: %v", groups)
	}
}

func TestSystemSnapshotRejectsMissingStat(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "meminfo"), "MemTotal: 1 kB\n")

	service, err := New(root)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = service.SystemSnapshot(context.Background())
	if !errors.Is(err, domain.ErrUnavailable) {
		t.Errorf("SystemSnapshot() error = %v, want %v", err, domain.ErrUnavailable)
	}
}

func TestThreads(t *testing.T) {
	service := newSystemFixtureService(t)

	threads, err := service.Threads(context.Background(), domain.ProcessRef{PID: 100, StartTicks: 5000})
	if err != nil {
		t.Fatalf("Threads() error = %v", err)
	}
	if len(threads) != 2 {
		t.Fatalf("len(threads) = %d, want 2", len(threads))
	}
	if threads[0].TID != 100 || threads[0].Name != "chrome" || threads[0].CPUTicks != 80 {
		t.Errorf("threads[0] = %+v, want tid 100, chrome, 80 ticks", threads[0])
	}
	if threads[1].TID != 101 || threads[1].Name != "renderer" || threads[1].CPUTicks != 70 {
		t.Errorf("threads[1] = %+v, want tid 101, renderer, 70 ticks", threads[1])
	}
}

func TestThreadsGuards(t *testing.T) {
	service := newSystemFixtureService(t)
	ctx := context.Background()

	if _, err := service.Threads(ctx, domain.ProcessRef{PID: 0}); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Errorf("pid 0 error = %v, want %v", err, domain.ErrInvalidArgument)
	}
	if _, err := service.Threads(ctx, domain.ProcessRef{PID: 100}); !errors.Is(err, domain.ErrProcessChanged) {
		t.Errorf("missing start ticks error = %v, want %v", err, domain.ErrProcessChanged)
	}
	if _, err := service.Threads(ctx, domain.ProcessRef{PID: 100, StartTicks: 1}); !errors.Is(err, domain.ErrProcessChanged) {
		t.Errorf("recycled pid error = %v, want %v", err, domain.ErrProcessChanged)
	}
	if _, err := service.Threads(ctx, domain.ProcessRef{PID: 999, StartTicks: 1}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing pid error = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestParseProcStat(t *testing.T) {
	stat, ok := parseProcStat([]byte(systemStatFile(42, "odd ) name", 'D', 7, 11, 12, 3, 500, 9)))
	if !ok {
		t.Fatal("parseProcStat() ok = false, want true")
	}
	if stat.Comm != "odd ) name" || stat.State != domain.ProcessDiskSleep || stat.PPID != 7 {
		t.Errorf("stat = %+v, want comm, disk sleep and ppid 7", stat)
	}
	if stat.UTime != 11 || stat.STime != 12 || stat.Threads != 3 || stat.StartTicks != 500 || stat.RSSPages != 9 {
		t.Errorf("stat counters = %+v", stat)
	}

	for _, data := range [][]byte{nil, []byte(""), []byte("42 (x) S 1 0"), []byte("42 x")} {
		if _, ok := parseProcStat(data); ok {
			t.Errorf("parseProcStat(%q) ok = true, want false", data)
		}
	}
}

func TestParseCPUStat(t *testing.T) {
	sample := parseCPUStat([]byte(
		"cpu  10 1 5 100 20 2 3 4 0 0\n" +
			"cpu0 5 0 2 50 10 1 1 2 0 0\n" +
			"cpu1 5 1 3 50 10 1 2 2 0 0\n" +
			"btime 1700000000\n"))

	if sample.bootSeconds != 1700000000 {
		t.Errorf("bootSeconds = %d, want 1700000000", sample.bootSeconds)
	}
	if sample.stats.Total.Total() != 145 || len(sample.stats.Cores) != 2 {
		t.Errorf("stats = %+v, want 145 total ticks and 2 cores", sample.stats)
	}
}

func TestParseMeminfo(t *testing.T) {
	memory := parseMeminfo([]byte(
		"MemTotal:       1000 kB\n" +
			"MemAvailable:    400 kB\n" +
			"Cached:          300 kB\n" +
			"SReclaimable:     20 kB\n" +
			"Shmem:            10 kB\n" +
			"SwapTotal:       500 kB\n" +
			"SwapFree:        300 kB\n" +
			"basura\n"))

	if memory.Total != 1000*1024 || memory.Available != 400*1024 || memory.Cache() != 310*1024 || memory.SwapUsed() != 200*1024 {
		t.Errorf("memory = %+v, want total/available/cache/swap in bytes", memory)
	}
}

func TestParseLoadavg(t *testing.T) {
	load := parseLoadavg([]byte("0.50 0.40 0.30 3/100 12345\n"))
	if load.load1 != 0.5 || load.load5 != 0.4 || load.load15 != 0.3 || load.running != 3 || load.tasks != 100 {
		t.Errorf("load = %+v, want 0.5/0.4/0.3 and 3/100", load)
	}
}

func TestParseCgroup(t *testing.T) {
	tests := []struct {
		data string
		want string
	}{
		{"0::/user.slice/app.scope\n", "/user.slice/app.scope"},
		{"12:cpu,cpuacct:/system.slice/foo.service\n3:memory:/system.slice/foo.service\n", "/system.slice/foo.service"},
		{"", ""},
		{"basura", ""},
	}

	for _, test := range tests {
		if got := parseCgroup([]byte(test.data)); got != test.want {
			t.Errorf("parseCgroup(%q) = %q, want %q", test.data, got, test.want)
		}
	}
}

func FuzzParseProcStat(f *testing.F) {
	f.Add([]byte(systemStatFile(42, "comm", 'R', 1, 1, 2, 3, 4, 5)))
	f.Fuzz(func(t *testing.T, data []byte) {
		parseProcStat(data)
	})
}

func FuzzParseMeminfo(f *testing.F) {
	f.Add([]byte("MemTotal: 1 kB\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		parseMeminfo(data)
	})
}

func FuzzParseCgroup(f *testing.F) {
	f.Add([]byte("0::/a.scope\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		parseCgroup(data)
	})
}
