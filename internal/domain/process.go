package domain

import (
	"strconv"
	"time"
)

// Process is one process of the host.
type Process struct {
	PID     int      `json:"pid"`
	PPID    int      `json:"ppid"`
	Name    string   `json:"name"`
	Cmdline string   `json:"cmdline"`
	Args    []string `json:"args,omitempty"`
	User    string   `json:"user"`
	// Exe is empty when /proc/<pid>/exe is not readable.
	Exe        string       `json:"exe,omitempty"`
	Cgroup     string       `json:"cgroup,omitempty"`
	State      ProcessState `json:"state,omitempty"`
	RSS        uint64       `json:"rss"`
	Swap       uint64       `json:"swap"`
	ReadBytes  uint64       `json:"read_bytes"`
	WriteBytes uint64       `json:"write_bytes"`
	// HasIO reports whether /proc/<pid>/io was readable.
	HasIO        bool      `json:"has_io,omitempty"`
	Threads      int       `json:"threads"`
	StartedAt    time.Time `json:"started_at"`
	StartTicks   uint64    `json:"start_ticks"`
	CPUTicks     uint64    `json:"cpu_ticks"`
	KernelThread bool      `json:"kernel_thread,omitempty"`
}

// ProcessRef identifies one process instance from a snapshot. A PID is not
// enough: the kernel can reuse it after the original process exits.
type ProcessRef struct {
	PID        int
	StartTicks uint64
}

// Ref returns the identity of the process instance.
func (p Process) Ref() ProcessRef {
	return ProcessRef{PID: p.PID, StartTicks: p.StartTicks}
}

// Label names the process, falling back to its PID.
func (p Process) Label() string {
	if p.Name != "" {
		return p.Name
	}

	return "pid " + strconv.Itoa(p.PID)
}

// Signal is the termination request the monitor can send.
type Signal uint8

const (
	SignalKill Signal = iota
	SignalTerm
)

func (s Signal) String() string {
	if s == SignalTerm {
		return "TERM"
	}

	return "KILL"
}
