package domain

// MemoryDetail is the proportional and shared memory accounting of one process,
// read from /proc/<pid>/smaps_rollup.
type MemoryDetail struct {
	RSS          uint64 `json:"rss"`
	PSS          uint64 `json:"pss"`
	PSSAnon      uint64 `json:"pss_anon"`
	PSSFile      uint64 `json:"pss_file"`
	PSSShmem     uint64 `json:"pss_shmem"`
	SharedClean  uint64 `json:"shared_clean"`
	SharedDirty  uint64 `json:"shared_dirty"`
	PrivateClean uint64 `json:"private_clean"`
	PrivateDirty uint64 `json:"private_dirty"`
	Swap         uint64 `json:"swap"`
	SwapPSS      uint64 `json:"swap_pss"`
}

// Shared is the resident memory shared with other processes.
func (m MemoryDetail) Shared() uint64 {
	return m.SharedClean + m.SharedDirty
}

// Private is the resident memory that belongs only to this process (USS).
func (m MemoryDetail) Private() uint64 {
	return m.PrivateClean + m.PrivateDirty
}
