//go:build linux

package procfs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/MiguelFPP/frtop/internal/domain"
	"github.com/MiguelFPP/frtop/internal/ports"
)

const (
	maxMeminfoBytes = 64 << 10
	maxLoadavgBytes = 4 << 10
)

const (
	statStateIndex   = 0
	statPPIDIndex    = 1
	statUTimeIndex   = 11
	statSTimeIndex   = 12
	statThreadsIndex = 17
	statRSSIndex     = 21
)

var _ ports.SystemService = (*Service)(nil)

type procStat struct {
	Comm       string
	State      domain.ProcessState
	PPID       int
	UTime      uint64
	STime      uint64
	Threads    int
	StartTicks uint64
	RSSPages   uint64
}

type cpuSample struct {
	stats       domain.CPUStats
	bootSeconds int64
}

type loadSample struct {
	load1   float64
	load5   float64
	load15  float64
	running int
	tasks   int
}

// SystemSnapshot reads CPU, memory and every process of the mount.
func (s *Service) SystemSnapshot(ctx context.Context) (domain.SystemSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return domain.SystemSnapshot{}, fmt.Errorf("procfs: SystemSnapshot: %w", err)
	}

	statPath := filepath.Join(s.root, "stat")
	statData, statCut, err := readCapped(statPath, maxStatBytes)
	if err != nil {
		return domain.SystemSnapshot{}, wrapProcFileError(statPath, err)
	}

	sample := parseCPUStat(statData)
	boot := time.Time{}
	if sample.bootSeconds > 0 {
		boot = time.Unix(sample.bootSeconds, 0).UTC()
	}

	memPath := filepath.Join(s.root, "meminfo")
	memData, memCut, err := readCapped(memPath, maxMeminfoBytes)
	if err != nil {
		return domain.SystemSnapshot{}, wrapProcFileError(memPath, err)
	}

	if loadData, _, err := readCapped(filepath.Join(s.root, "loadavg"), maxLoadavgBytes); err == nil {
		load := parseLoadavg(loadData)
		sample.stats.Load1 = load.load1
		sample.stats.Load5 = load.load5
		sample.stats.Load15 = load.load15
		sample.stats.Running = load.running
		sample.stats.Tasks = load.tasks
	}

	processes, processCut, err := s.readSystemProcesses(ctx, boot)
	if err != nil {
		return domain.SystemSnapshot{}, err
	}

	groups, groupCut := domain.BuildProcessGroups(processes)

	return domain.SystemSnapshot{
		TakenAt:   time.Now(),
		BootTime:  boot,
		CPU:       sample.stats,
		Memory:    parseMeminfo(memData),
		Processes: processes,
		Groups:    groups,
		Truncated: statCut || memCut || processCut || groupCut,
	}, nil
}

// Threads reads the threads of one process instance.
func (s *Service) Threads(ctx context.Context, target domain.ProcessRef) ([]domain.ThreadInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("procfs: Threads: %w", err)
	}
	if target.PID <= 0 {
		return nil, fmt.Errorf("%w: pid %d", domain.ErrInvalidArgument, target.PID)
	}
	if target.StartTicks == 0 {
		return nil, fmt.Errorf("%w: pid %d", domain.ErrProcessChanged, target.PID)
	}

	ticks, err := s.startTicks(target.PID)
	if err != nil {
		return nil, err
	}
	if ticks != target.StartTicks {
		return nil, fmt.Errorf("%w: pid %d", domain.ErrProcessChanged, target.PID)
	}

	dir := filepath.Join(s.root, strconv.Itoa(target.PID), "task")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, wrapProcessError(target.PID, err)
	}

	threads := make([]domain.ThreadInfo, 0, min(len(entries), domain.MaxThreadsPerProcess))
	seen := 0

	for _, entry := range entries {
		if seen%ctxCheckEvery == 0 {
			if err := ctx.Err(); err != nil {
				return nil, fmt.Errorf("procfs: Threads: %w", err)
			}
		}
		seen++

		tid, ok := pidOf(entry.Name())
		if !ok {
			continue
		}
		if len(threads) >= domain.MaxThreadsPerProcess {
			break
		}

		data, _, err := readCapped(filepath.Join(dir, entry.Name(), "stat"), maxStatBytes)
		if err != nil {
			continue
		}

		stat, ok := parseProcStat(data)
		if !ok {
			continue
		}

		threads = append(threads, domain.ThreadInfo{
			TID:        tid,
			Name:       clip(stat.Comm, domain.MaxProcessNameBytes),
			State:      stat.State,
			StartTicks: stat.StartTicks,
			CPUTicks:   stat.UTime + stat.STime,
		})
	}

	sort.Slice(threads, func(i, j int) bool { return threads[i].TID < threads[j].TID })

	return threads, nil
}

func (s *Service) readSystemProcesses(ctx context.Context, boot time.Time) ([]domain.Process, bool, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, false, wrapRootError(s.root, err)
	}

	processes := make([]domain.Process, 0, 256)
	seen, scanned := 0, 0

	for _, entry := range entries {
		if seen%ctxCheckEvery == 0 {
			if err := ctx.Err(); err != nil {
				return nil, false, fmt.Errorf("procfs: SystemSnapshot: %w", err)
			}
		}
		seen++

		if !entry.IsDir() {
			continue
		}

		pid, ok := pidOf(entry.Name())
		if !ok {
			continue
		}
		if scanned >= domain.MaxProcesses {
			sortProcessesByPID(processes)

			return processes, true, nil
		}
		scanned++

		if process, ok := readSystemProcess(s.root, pid, boot, s.users); ok {
			processes = append(processes, process)
		}
	}

	sortProcessesByPID(processes)

	return processes, false, nil
}

func readSystemProcess(root string, pid int, boot time.Time, users *userCache) (domain.Process, bool) {
	dir := filepath.Join(root, strconv.Itoa(pid))

	data, _, err := readCapped(filepath.Join(dir, "stat"), maxStatBytes)
	if err != nil {
		return domain.Process{}, false
	}

	stat, ok := parseProcStat(data)
	if !ok {
		return domain.Process{}, false
	}

	process := domain.Process{
		PID:        pid,
		PPID:       stat.PPID,
		Name:       clip(stat.Comm, domain.MaxProcessNameBytes),
		State:      stat.State,
		Threads:    stat.Threads,
		StartTicks: stat.StartTicks,
		CPUTicks:   stat.UTime + stat.STime,
	}
	if stat.RSSPages > 0 {
		process.RSS = stat.RSSPages * uint64(os.Getpagesize())
	}
	if !boot.IsZero() {
		seconds := stat.StartTicks / clockTicks
		if seconds <= maxStartSeconds {
			// #nosec G115 -- maxStartSeconds keeps the conversion inside time.Duration.
			process.StartedAt = boot.Add(time.Duration(seconds) * time.Second)
		}
	}

	if data, _, err := readCapped(filepath.Join(dir, "status"), maxStatusBytes); err == nil {
		status := parseStatus(data)
		if status.name != "" {
			process.Name = clip(status.name, domain.MaxProcessNameBytes)
		}
		if status.ppid != 0 {
			process.PPID = status.ppid
		}
		if status.rss > 0 {
			process.RSS = status.rss
		}
		if status.threads > 0 {
			process.Threads = status.threads
		}
		process.Swap = status.swap
		if status.hasUID {
			process.User = users.name(status.uid)
		}
	}

	if data, _, err := readCapped(filepath.Join(dir, "cmdline"), domain.MaxCmdlineBytes); err == nil {
		process.Args = parseArgv(data)
		process.Cmdline = strings.TrimSpace(strings.Join(process.Args, " "))
	}

	process.Exe = readLink(filepath.Join(dir, "exe"), domain.MaxExePathBytes)

	if data, _, err := readCapped(filepath.Join(dir, "cgroup"), domain.MaxCgroupBytes); err == nil {
		process.Cgroup = parseCgroup(data)
	}

	process.KernelThread = isKernelThread(process)

	return process, true
}

func parseProcStat(data []byte) (procStat, bool) {
	open := bytes.IndexByte(data, '(')
	end := bytes.LastIndexByte(data, ')')
	if open < 0 || end <= open {
		return procStat{}, false
	}

	fields := strings.Fields(string(data[end+1:]))
	if len(fields) <= statRSSIndex {
		return procStat{}, false
	}

	state := domain.ProcessUnknown
	if fields[statStateIndex] != "" {
		state = domain.ProcessStateOf(fields[statStateIndex][0])
	}

	return procStat{
		Comm:       string(data[open+1 : end]),
		State:      state,
		PPID:       parseInt(fields[statPPIDIndex]),
		UTime:      parseUint(fields[statUTimeIndex]),
		STime:      parseUint(fields[statSTimeIndex]),
		Threads:    parseInt(fields[statThreadsIndex]),
		StartTicks: parseUint(fields[statStartIndex]),
		RSSPages:   parseUint(fields[statRSSIndex]),
	}, true
}

func parseCPUStat(data []byte) cpuSample {
	var sample cpuSample

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		if fields[0] == "btime" {
			if len(fields) > 1 {
				sample.bootSeconds = parseInt64(fields[1])
			}

			continue
		}

		if !strings.HasPrefix(fields[0], "cpu") {
			continue
		}

		ticks := parseCPUTicks(fields[1:])
		if fields[0] == "cpu" {
			sample.stats.Total = ticks
		} else {
			sample.stats.Cores = append(sample.stats.Cores, ticks)
		}
	}

	return sample
}

func parseCPUTicks(fields []string) domain.CPUTicks {
	value := func(index int) uint64 {
		if index >= len(fields) {
			return 0
		}

		parsed, err := strconv.ParseUint(fields[index], 10, 64)
		if err != nil {
			return 0
		}

		return parsed
	}

	return domain.CPUTicks{
		User:    value(0),
		Nice:    value(1),
		System:  value(2),
		Idle:    value(3),
		IOWait:  value(4),
		IRQ:     value(5),
		SoftIRQ: value(6),
		Steal:   value(7),
	}
}

func parseMeminfo(data []byte) domain.MemoryStats {
	var memory domain.MemoryStats

	for _, line := range strings.Split(string(data), "\n") {
		key, raw, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		fields := strings.Fields(raw)
		if len(fields) == 0 {
			continue
		}

		kib, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		value := kib * 1024

		switch key {
		case "MemTotal":
			memory.Total = value
		case "MemFree":
			memory.Free = value
		case "MemAvailable":
			memory.Available = value
		case "Buffers":
			memory.Buffers = value
		case "Cached":
			memory.Cached = value
		case "SReclaimable":
			memory.SReclaimable = value
		case "Shmem":
			memory.Shmem = value
		case "SwapTotal":
			memory.SwapTotal = value
		case "SwapFree":
			memory.SwapFree = value
		case "Dirty":
			memory.Dirty = value
		case "Writeback":
			memory.Writeback = value
		}
	}

	return memory
}

func parseLoadavg(data []byte) loadSample {
	fields := strings.Fields(string(data))

	var sample loadSample
	if len(fields) > 0 {
		sample.load1, _ = strconv.ParseFloat(fields[0], 64)
	}
	if len(fields) > 1 {
		sample.load5, _ = strconv.ParseFloat(fields[1], 64)
	}
	if len(fields) > 2 {
		sample.load15, _ = strconv.ParseFloat(fields[2], 64)
	}
	if len(fields) > 3 {
		running, tasks, ok := strings.Cut(fields[3], "/")
		if ok {
			sample.running = parseInt(running)
			sample.tasks = parseInt(tasks)
		}
	}

	return sample
}

func parseCgroup(data []byte) string {
	fallback := ""

	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}

		value := strings.TrimSpace(parts[2])
		if value == "" {
			continue
		}
		if parts[0] == "0" && parts[1] == "" {
			return value
		}
		if fallback == "" {
			fallback = value
		}
	}

	return fallback
}

func isKernelThread(process domain.Process) bool {
	if process.PID == 2 {
		return true
	}

	return process.PPID == 2 && process.Cmdline == "" && process.Exe == ""
}

func readLink(path string, limit int) string {
	target, err := os.Readlink(path)
	if err != nil {
		return ""
	}

	return clip(target, limit)
}

func sortProcessesByPID(processes []domain.Process) {
	sort.Slice(processes, func(i, j int) bool { return processes[i].PID < processes[j].PID })
}

func parseInt(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return parsed
}

func parseInt64(value string) int64 {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}

	return parsed
}

func parseUint(value string) uint64 {
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0
	}

	return parsed
}

func wrapProcFileError(path string, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: %q", domain.ErrUnavailable, path)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%w: %q", domain.ErrPermissionDenied, path)
	default:
		return fmt.Errorf("%w: %q: %w", domain.ErrUnavailable, path, err)
	}
}

func wrapProcessError(pid int, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: pid %d", domain.ErrNotFound, pid)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%w: pid %d", domain.ErrPermissionDenied, pid)
	default:
		return fmt.Errorf("%w: pid %d: %w", domain.ErrUnavailable, pid, err)
	}
}
