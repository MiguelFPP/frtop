package domain

// IORate is the read and write throughput of a process, in bytes per second.
type IORate struct {
	Read  float64
	Write float64
}

// IOReport holds the I/O rates derived from two system snapshots. A process
// that was not present in the previous snapshot has no rate.
type IOReport struct {
	HasPrevious  bool
	ProcessRates map[ProcessRef]IORate
	GroupRates   map[string]IORate
}

// ComputeIOUsage compares two snapshots and returns the per-process and
// per-group I/O rates. The caller must ignore processes without HasIO.
func ComputeIOUsage(prev, cur SystemSnapshot) IOReport {
	report := IOReport{
		ProcessRates: make(map[ProcessRef]IORate, len(cur.Processes)),
		GroupRates:   make(map[string]IORate, len(cur.Groups)),
	}

	for _, process := range cur.Processes {
		report.ProcessRates[process.Ref()] = IORate{}
	}
	for _, group := range cur.Groups {
		report.GroupRates[group.ID] = IORate{}
	}

	elapsed := 0.0
	if !prev.TakenAt.IsZero() && !cur.TakenAt.IsZero() {
		elapsed = cur.TakenAt.Sub(prev.TakenAt).Seconds()
	}
	if elapsed <= 0 {
		return report
	}

	before := make(map[ProcessRef]Process, len(prev.Processes))
	for _, process := range prev.Processes {
		before[process.Ref()] = process
	}

	report.HasPrevious = true
	for _, process := range cur.Processes {
		if !process.HasIO {
			continue
		}

		old, ok := before[process.Ref()]
		if !ok || !old.HasIO {
			continue
		}

		report.ProcessRates[process.Ref()] = IORate{
			Read:  float64(saturatingSub(process.ReadBytes, old.ReadBytes)) / elapsed,
			Write: float64(saturatingSub(process.WriteBytes, old.WriteBytes)) / elapsed,
		}
	}

	for _, group := range cur.Groups {
		var rate IORate
		for _, process := range group.Members {
			member := report.ProcessRates[process.Ref()]
			rate.Read += member.Read
			rate.Write += member.Write
		}

		report.GroupRates[group.ID] = rate
	}

	return report
}
