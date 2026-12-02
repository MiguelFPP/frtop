package domain

// ThreadRef identifies one thread instance.
type ThreadRef struct {
	TID        int
	StartTicks uint64
}

// CPUReport holds the percentages derived from two system snapshots.
// A process or group can exceed 100% because each saturated core counts as 100.
type CPUReport struct {
	HasPrevious     bool
	TotalPercent    float64
	UserPercent     float64
	SystemPercent   float64
	IOWaitPercent   float64
	IdlePercent     float64
	CorePercents    []float64
	ProcessPercents map[ProcessRef]float64
	GroupPercents   map[string]float64
	// NCpu, PrevTotalTicks and CurTotalTicks let the thread report reuse the
	// system delta without carrying a second snapshot through the UI.
	NCpu           int
	PrevTotalTicks uint64
	CurTotalTicks  uint64
}

// ComputeCPUUsage compares two snapshots and returns the CPU percentages.
func ComputeCPUUsage(prev, cur SystemSnapshot) CPUReport {
	report := CPUReport{
		ProcessPercents: make(map[ProcessRef]float64, len(cur.Processes)),
		GroupPercents:   make(map[string]float64, len(cur.Groups)),
		CorePercents:    make([]float64, len(cur.CPU.Cores)),
		NCpu:            cur.CPU.NumCPU(),
		PrevTotalTicks:  prev.CPU.Total.Total(),
		CurTotalTicks:   cur.CPU.Total.Total(),
	}

	for _, process := range cur.Processes {
		report.ProcessPercents[process.Ref()] = 0
	}
	for _, group := range cur.Groups {
		report.GroupPercents[group.ID] = 0
	}

	if prev.TakenAt.IsZero() || prev.CPU.Total.Total() == 0 || cur.CPU.Total.Total() == 0 {
		return report
	}

	deltaTotal := saturatingSub(cur.CPU.Total.Total(), prev.CPU.Total.Total())
	if deltaTotal == 0 {
		return report
	}

	report.HasPrevious = true
	ncpu := cur.CPU.NumCPU()
	maxPercent := float64(ncpu) * 100

	delta := cur.CPU.Total.Delta(prev.CPU.Total)
	report.UserPercent = percentOf(delta.User+delta.Nice, deltaTotal)
	report.SystemPercent = percentOf(delta.System+delta.IRQ+delta.SoftIRQ+delta.Steal, deltaTotal)
	report.IOWaitPercent = percentOf(delta.IOWait, deltaTotal)
	report.IdlePercent = percentOf(delta.Idle, deltaTotal)
	report.TotalPercent = clampPercent(report.UserPercent+report.SystemPercent, 0, 100)

	for i := range cur.CPU.Cores {
		if i >= len(prev.CPU.Cores) {
			continue
		}

		coreTotal := saturatingSub(cur.CPU.Cores[i].Total(), prev.CPU.Cores[i].Total())
		if coreTotal == 0 {
			continue
		}

		coreIdle := saturatingSub(cur.CPU.Cores[i].Idle, prev.CPU.Cores[i].Idle)
		coreIOWait := saturatingSub(cur.CPU.Cores[i].IOWait, prev.CPU.Cores[i].IOWait)
		coreBusy := saturatingSub(coreTotal, coreIdle+coreIOWait)
		report.CorePercents[i] = clampPercent(float64(coreBusy)*100/float64(coreTotal), 0, 100)
	}

	before := make(map[ProcessRef]Process, len(prev.Processes))
	for _, process := range prev.Processes {
		before[process.Ref()] = process
	}

	for _, process := range cur.Processes {
		old, ok := before[process.Ref()]
		if !ok {
			continue
		}

		delta := saturatingSub(process.CPUTicks, old.CPUTicks)
		percent := float64(delta) * float64(ncpu) * 100 / float64(deltaTotal)
		report.ProcessPercents[process.Ref()] = clampPercent(percent, 0, maxPercent)
	}

	for _, group := range cur.Groups {
		var percent float64
		for _, process := range group.Members {
			percent += report.ProcessPercents[process.Ref()]
		}

		report.GroupPercents[group.ID] = clampPercent(percent, 0, maxPercent)
	}

	return report
}

// ThreadReport holds the CPU percentages derived from two thread samples.
type ThreadReport struct {
	HasPrevious bool
	Percents    map[ThreadRef]float64
}

// ComputeThreadUsage compares two thread samples using the CPU delta of the
// process snapshots they belong to.
func ComputeThreadUsage(prev, cur []ThreadInfo, prevTotal, curTotal uint64, ncpu int) ThreadReport {
	report := ThreadReport{Percents: make(map[ThreadRef]float64, len(cur))}
	for _, thread := range cur {
		report.Percents[thread.Ref()] = 0
	}

	if len(prev) == 0 || prevTotal == 0 || curTotal <= prevTotal {
		return report
	}

	deltaTotal := curTotal - prevTotal
	if deltaTotal == 0 {
		return report
	}

	report.HasPrevious = true
	if ncpu < 1 {
		ncpu = 1
	}
	maxPercent := float64(ncpu) * 100

	before := make(map[ThreadRef]ThreadInfo, len(prev))
	for _, thread := range prev {
		before[thread.Ref()] = thread
	}

	for _, thread := range cur {
		old, ok := before[thread.Ref()]
		if !ok {
			continue
		}

		delta := saturatingSub(thread.CPUTicks, old.CPUTicks)
		percent := float64(delta) * float64(ncpu) * 100 / float64(deltaTotal)
		report.Percents[thread.Ref()] = clampPercent(percent, 0, maxPercent)
	}

	return report
}

func clampPercent(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}

	return value
}
