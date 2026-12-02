package domain

import "time"

// ProcessState is the kernel scheduling state of a process or thread.
type ProcessState string

const (
	ProcessRunning   ProcessState = "running"
	ProcessSleeping  ProcessState = "sleeping"
	ProcessDiskSleep ProcessState = "disk_sleep"
	ProcessZombie    ProcessState = "zombie"
	ProcessStopped   ProcessState = "stopped"
	ProcessTracing   ProcessState = "tracing_stop"
	ProcessDead      ProcessState = "dead"
	ProcessIdle      ProcessState = "idle"
	ProcessParked    ProcessState = "parked"
	ProcessUnknown   ProcessState = "unknown"
)

// ProcessStateOf maps the letter in /proc/<pid>/stat to a state.
func ProcessStateOf(code byte) ProcessState {
	switch code {
	case 'R':
		return ProcessRunning
	case 'S':
		return ProcessSleeping
	case 'D':
		return ProcessDiskSleep
	case 'Z':
		return ProcessZombie
	case 'T':
		return ProcessStopped
	case 't':
		return ProcessTracing
	case 'X', 'x':
		return ProcessDead
	case 'I':
		return ProcessIdle
	case 'P':
		return ProcessParked
	default:
		return ProcessUnknown
	}
}

// Short returns the kernel letter of the state.
func (s ProcessState) Short() string {
	switch s {
	case ProcessRunning:
		return "R"
	case ProcessSleeping:
		return "S"
	case ProcessDiskSleep:
		return "D"
	case ProcessZombie:
		return "Z"
	case ProcessStopped:
		return "T"
	case ProcessTracing:
		return "t"
	case ProcessDead:
		return "X"
	case ProcessIdle:
		return "I"
	case ProcessParked:
		return "P"
	default:
		return "?"
	}
}

// CPUTicks is a cumulative CPU sample in clock ticks.
type CPUTicks struct {
	User    uint64 `json:"user"`
	Nice    uint64 `json:"nice"`
	System  uint64 `json:"system"`
	Idle    uint64 `json:"idle"`
	IOWait  uint64 `json:"iowait"`
	IRQ     uint64 `json:"irq"`
	SoftIRQ uint64 `json:"softirq"`
	Steal   uint64 `json:"steal"`
}

// Total is the sum of all accounted counters.
func (c CPUTicks) Total() uint64 {
	return c.User + c.Nice + c.System + c.Idle + c.IOWait + c.IRQ + c.SoftIRQ + c.Steal
}

// Busy is the non-idle time, with iowait excluded.
func (c CPUTicks) Busy() uint64 {
	total := c.Total()
	idle := c.Idle + c.IOWait
	if idle > total {
		return 0
	}

	return total - idle
}

// Delta returns the counter difference, never negative.
func (c CPUTicks) Delta(prev CPUTicks) CPUTicks {
	return CPUTicks{
		User:    saturatingSub(c.User, prev.User),
		Nice:    saturatingSub(c.Nice, prev.Nice),
		System:  saturatingSub(c.System, prev.System),
		Idle:    saturatingSub(c.Idle, prev.Idle),
		IOWait:  saturatingSub(c.IOWait, prev.IOWait),
		IRQ:     saturatingSub(c.IRQ, prev.IRQ),
		SoftIRQ: saturatingSub(c.SoftIRQ, prev.SoftIRQ),
		Steal:   saturatingSub(c.Steal, prev.Steal),
	}
}

// CPUStats is one CPU reading of the host.
type CPUStats struct {
	Total  CPUTicks   `json:"total"`
	Cores  []CPUTicks `json:"cores,omitempty"`
	Load1  float64    `json:"load1"`
	Load5  float64    `json:"load5"`
	Load15 float64    `json:"load15"`
	// Running and Tasks come from the fourth field of /proc/loadavg.
	Running int `json:"running"`
	Tasks   int `json:"tasks"`
}

// NumCPU returns the number of cores, with a floor of one.
func (c CPUStats) NumCPU() int {
	if len(c.Cores) == 0 {
		return 1
	}

	return len(c.Cores)
}

// MemoryStats is one /proc/meminfo reading, in bytes.
type MemoryStats struct {
	Total        uint64 `json:"total"`
	Free         uint64 `json:"free"`
	Available    uint64 `json:"available"`
	Buffers      uint64 `json:"buffers"`
	Cached       uint64 `json:"cached"`
	SReclaimable uint64 `json:"sreclaimable"`
	Shmem        uint64 `json:"shmem"`
	SwapTotal    uint64 `json:"swap_total"`
	SwapFree     uint64 `json:"swap_free"`
	Dirty        uint64 `json:"dirty"`
	Writeback    uint64 `json:"writeback"`
}

// Used is total minus available.
func (m MemoryStats) Used() uint64 {
	if m.Available >= m.Total {
		return 0
	}

	return m.Total - m.Available
}

// Cache is the reclaimable cache minus shared memory.
func (m MemoryStats) Cache() uint64 {
	total := m.Cached + m.SReclaimable
	if m.Shmem >= total {
		return 0
	}

	return total - m.Shmem
}

// SwapUsed is the swapped-out memory.
func (m MemoryStats) SwapUsed() uint64 {
	if m.SwapFree >= m.SwapTotal {
		return 0
	}

	return m.SwapTotal - m.SwapFree
}

// UsedPercent is the share of memory that is not available.
func (m MemoryStats) UsedPercent() float64 {
	return percentOf(m.Used(), m.Total)
}

// SwapPercent is the share of swap in use.
func (m MemoryStats) SwapPercent() float64 {
	return percentOf(m.SwapUsed(), m.SwapTotal)
}

// ThreadInfo is one thread of a process.
type ThreadInfo struct {
	TID        int          `json:"tid"`
	Name       string       `json:"name"`
	State      ProcessState `json:"state"`
	StartTicks uint64       `json:"start_ticks"`
	CPUTicks   uint64       `json:"cpu_ticks"`
}

// Ref returns the identity of the thread instance.
func (t ThreadInfo) Ref() ThreadRef {
	return ThreadRef{TID: t.TID, StartTicks: t.StartTicks}
}

// SystemSnapshot is one reading of CPU, memory and processes.
type SystemSnapshot struct {
	TakenAt   time.Time      `json:"taken_at"`
	BootTime  time.Time      `json:"boot_time"`
	CPU       CPUStats       `json:"cpu"`
	Memory    MemoryStats    `json:"memory"`
	Processes []Process      `json:"processes"`
	Groups    []ProcessGroup `json:"groups"`
	Truncated bool           `json:"truncated"`
}

// Process returns the process with the identity of ref.
func (s SystemSnapshot) Process(ref ProcessRef) (Process, bool) {
	for _, process := range s.Processes {
		if process.PID == ref.PID && process.StartTicks == ref.StartTicks {
			return process, true
		}
	}

	return Process{}, false
}

// Group returns the group with the given id.
func (s SystemSnapshot) Group(id string) (ProcessGroup, bool) {
	for _, group := range s.Groups {
		if group.ID == id {
			return group, true
		}
	}

	return ProcessGroup{}, false
}

func percentOf(part, total uint64) float64 {
	if total == 0 {
		return 0
	}

	return float64(part) * 100 / float64(total)
}

func saturatingSub(a, b uint64) uint64 {
	if b >= a {
		return 0
	}

	return a - b
}
