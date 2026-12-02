package domain

import (
	"path"
	"sort"
	"strings"
)

// GroupKind is the signal used to group a process.
type GroupKind string

const (
	GroupExe    GroupKind = "exe"
	GroupScript GroupKind = "script"
	GroupName   GroupKind = "name"
	GroupCgroup GroupKind = "cgroup"
	GroupKernel GroupKind = "kernel"
)

// GroupStrategy selects the signal used to group processes.
type GroupStrategy string

const (
	GroupByExe    GroupStrategy = "exe"
	GroupByName   GroupStrategy = "name"
	GroupByCgroup GroupStrategy = "cgroup"

	// DefaultGroupStrategy keeps the executable as the primary key.
	DefaultGroupStrategy = GroupByExe
)

// GroupStrategyOf validates a strategy name.
func GroupStrategyOf(name string) (GroupStrategy, bool) {
	switch GroupStrategy(strings.ToLower(strings.TrimSpace(name))) {
	case GroupByExe:
		return GroupByExe, true
	case GroupByName:
		return GroupByName, true
	case GroupByCgroup:
		return GroupByCgroup, true
	default:
		return "", false
	}
}

// ProcessGroup is a program and the processes that belong to it.
type ProcessGroup struct {
	ID            string      `json:"id"`
	Label         string      `json:"label"`
	Kind          GroupKind   `json:"kind"`
	Members       []Process   `json:"members"`
	Roots         []GroupNode `json:"roots"`
	TotalRSS      uint64      `json:"total_rss"`
	TotalSwap     uint64      `json:"total_swap"`
	TotalCPUTicks uint64      `json:"total_cpu_ticks"`
	ProcessCount  int         `json:"process_count"`
	ThreadCount   int         `json:"thread_count"`
	MaxRSS        uint64      `json:"max_rss"`
}

// GroupNode is one process and its children inside a group.
type GroupNode struct {
	Process  Process     `json:"process"`
	Children []GroupNode `json:"children,omitempty"`
}

// BuildProcessGroups groups processes by executable, the default strategy.
func BuildProcessGroups(processes []Process) ([]ProcessGroup, bool) {
	return BuildProcessGroupsBy(processes, DefaultGroupStrategy)
}

// BuildProcessGroupsBy groups processes with the given strategy. The bool
// reports truncation when there are more groups than MaxGroups.
func BuildProcessGroupsBy(processes []Process, strategy GroupStrategy) ([]ProcessGroup, bool) {
	if len(processes) == 0 {
		return nil, false
	}
	if _, ok := GroupStrategyOf(string(strategy)); !ok {
		strategy = DefaultGroupStrategy
	}

	byKey := make(map[string]*ProcessGroup, len(processes)/2+1)
	keys := make([]string, 0, len(processes)/2+1)

	for _, process := range processes {
		key, label, kind := groupKey(process, strategy)
		group, ok := byKey[key]
		if !ok {
			group = &ProcessGroup{ID: key, Label: label, Kind: kind}
			byKey[key] = group
			keys = append(keys, key)
		}

		group.Members = append(group.Members, process)
	}

	groups := make([]ProcessGroup, 0, len(keys))
	for _, key := range keys {
		group := byKey[key]
		finalizeGroup(group)
		groups = append(groups, *group)
	}

	sortGroups(groups)

	if len(groups) <= MaxGroups {
		return groups, false
	}

	sort.SliceStable(groups, func(i, j int) bool {
		return groups[i].TotalRSS > groups[j].TotalRSS
	})
	groups = groups[:MaxGroups]
	sortGroups(groups)

	return groups, true
}

func groupKey(process Process, strategy GroupStrategy) (string, string, GroupKind) {
	if process.KernelThread {
		label := strings.TrimSpace(process.Name)
		if label == "" {
			label = "kernel"
		}

		return "kernel:" + label, label, GroupKernel
	}

	switch strategy {
	case GroupByName:
		label := strings.TrimSpace(process.Name)
		if label == "" {
			label = "?"
		}

		return "comm:" + label, label, GroupName
	case GroupByCgroup:
		if cgroup := cleanCgroup(process.Cgroup); cgroup != "" {
			return "cgroup:" + cgroup, cgroupLabel(cgroup), GroupCgroup
		}
	}

	return exeGroupKey(process)
}

func exeGroupKey(process Process) (string, string, GroupKind) {
	if exe := cleanPath(process.Exe); exe != "" {
		if script, ok := interpreterScript(exe, processArgs(process)); ok {
			return "script:" + exe + ":" + script, baseName(script), GroupScript
		}

		return "exe:" + exe, baseName(exe), GroupExe
	}

	if args := processArgs(process); len(args) > 0 {
		if first := cleanPath(args[0]); first != "" {
			return "path:" + first, baseName(first), GroupName
		}
	}

	label := strings.TrimSpace(process.Name)
	if label == "" {
		label = "?"
	}

	return "name:" + label, label, GroupName
}

func interpreterScript(exe string, args []string) (string, bool) {
	base := strings.ToLower(path.Base(exe))
	if !isInterpreter(base) || len(args) < 2 {
		return "", false
	}

	for i := 1; i < len(args); i++ {
		arg := args[i]

		switch arg {
		case "-c", "-e", "-m", "--eval":
			return "", false
		case "-jar":
			if i+1 < len(args) {
				return args[i+1], true
			}

			return "", false
		}

		if strings.HasPrefix(arg, "-") {
			continue
		}

		if scriptLike(base, arg) {
			return arg, true
		}

		return "", false
	}

	return "", false
}

func isInterpreter(base string) bool {
	if strings.HasPrefix(base, "python") {
		return true
	}

	switch base {
	case "node", "nodejs", "bun", "deno", "ruby", "perl", "php", "java",
		"bash", "sh", "zsh", "fish", "dash", "ash", "ksh":
		return true
	default:
		return false
	}
}

func scriptLike(base, arg string) bool {
	if arg == "" || strings.HasPrefix(arg, "-") {
		return false
	}

	if base == "java" {
		return strings.HasSuffix(arg, ".jar")
	}

	if strings.Contains(arg, "/") || strings.HasPrefix(arg, ".") {
		return true
	}

	switch path.Ext(arg) {
	case ".py", ".js", ".mjs", ".cjs", ".ts", ".rb", ".pl", ".php", ".sh", ".bash", ".jar":
		return true
	}

	switch base {
	case "node", "nodejs", "bun", "deno", "ruby", "perl", "php":
		return true
	default:
		return false
	}
}

func processArgs(process Process) []string {
	if len(process.Args) > 0 {
		return process.Args
	}

	return strings.Fields(process.Cmdline)
}

func finalizeGroup(group *ProcessGroup) {
	sortProcesses(group.Members)

	group.ProcessCount = len(group.Members)
	for _, process := range group.Members {
		group.TotalRSS += process.RSS
		group.TotalSwap += process.Swap
		group.TotalCPUTicks += process.CPUTicks
		group.ThreadCount += process.Threads
		if process.RSS > group.MaxRSS {
			group.MaxRSS = process.RSS
		}
	}

	group.Roots = buildForest(group.Members)
}

func buildForest(members []Process) []GroupNode {
	const maxDepth = 512

	byPID := make(map[int]Process, len(members))
	for _, process := range members {
		byPID[process.PID] = process
	}

	children := make(map[int][]Process, len(members))
	roots := make([]Process, 0, 4)

	for _, process := range members {
		if _, ok := byPID[process.PPID]; ok && process.PPID != process.PID {
			children[process.PPID] = append(children[process.PPID], process)
		} else {
			roots = append(roots, process)
		}
	}

	sortProcesses(roots)
	for pid := range children {
		sortProcesses(children[pid])
	}

	visited := make(map[int]bool, len(members))
	var build func(Process, int) GroupNode

	build = func(process Process, depth int) GroupNode {
		visited[process.PID] = true
		node := GroupNode{Process: process}
		if depth >= maxDepth {
			return node
		}

		for _, child := range children[process.PID] {
			if visited[child.PID] {
				continue
			}

			node.Children = append(node.Children, build(child, depth+1))
		}

		return node
	}

	nodes := make([]GroupNode, 0, len(roots))
	for _, root := range roots {
		nodes = append(nodes, build(root, 0))
	}
	for _, process := range members {
		if !visited[process.PID] {
			nodes = append(nodes, build(process, 0))
		}
	}

	return nodes
}

func sortProcesses(processes []Process) {
	sort.SliceStable(processes, func(i, j int) bool {
		if processes[i].StartTicks != processes[j].StartTicks {
			return processes[i].StartTicks < processes[j].StartTicks
		}

		return processes[i].PID < processes[j].PID
	})
}

func sortGroups(groups []ProcessGroup) {
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].Label != groups[j].Label {
			return groups[i].Label < groups[j].Label
		}

		return groups[i].ID < groups[j].ID
	})
}

func cleanPath(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, " (deleted)")

	if value == "" || value == "-" {
		return ""
	}

	return value
}

// cleanCgroup drops the root and the trailing slash so the same cgroup always
// yields the same key.
func cleanCgroup(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimRight(value, "/")

	if value == "" || value == "/" {
		return ""
	}

	return value
}

func cgroupLabel(value string) string {
	label := path.Base(value)
	if label == "." || label == "/" || label == "" {
		return "?"
	}

	return label
}

func baseName(value string) string {
	name := path.Base(value)
	if name == "." || name == "/" || name == "" {
		return "?"
	}

	return name
}
