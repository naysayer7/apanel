// Package processes lists processes like top does, by reading /proc.
package processes

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type Process struct {
	PID     int    `json:"pid"`
	PPID    int    `json:"ppid"`
	Name    string `json:"name"`
	Command string `json:"command"`
	// Kernel threads have no command line and are children of kthreadd (PID 2)
	Kernel bool `json:"kernel"`
	// R running, S sleeping, D uninterruptible sleep, Z zombie, T stopped, t traced, I idle, X dead
	State    string `json:"state"`
	UID      int    `json:"uid"`
	User     string `json:"user"`
	Threads  int    `json:"threads"`
	Priority int    `json:"priority"`
	Nice     int    `json:"nice"`
	// Percent of one CPU core since the previous sample, may exceed 100 for multithreaded processes
	CPU float64 `json:"cpu"`
	// Resident memory in bytes
	Memory        uint64  `json:"memory"`
	MemoryPercent float64 `json:"memoryPercent"`
	// Unix timestamp in seconds
	StartTime int64 `json:"startTime"`
}

type Snapshot struct {
	Processes []Process `json:"processes"`
	// Logical CPU cores, the maximum of the CPU column is 100 times this
	Cores int `json:"cores"`
}

// A sample older than this isn't used to compute CPU usage, a fresh pair is taken instead
const maxSampleAge = 10 * time.Second
const warmupInterval = 500 * time.Millisecond

type sample struct {
	time time.Time
	// CPU ticks by PID and start time, so that a reused PID isn't mistaken for the previous process
	ticks map[pidStart]uint64
}

type pidStart struct {
	pid   int
	start uint64
}

var (
	mutex    sync.Mutex
	previous *sample
	users    = make(map[int]string)
)

// List returns all processes with their CPU usage since the previous call.
// When there is no recent previous call, it measures CPU usage over a short interval.
func List() (Snapshot, error) {
	mutex.Lock()
	defer mutex.Unlock()

	if previous == nil || time.Since(previous.time) > maxSampleAge {
		_, s, err := read(nil)
		if err != nil {
			return Snapshot{}, err
		}
		previous = s
		time.Sleep(warmupInterval)
	}

	list, s, err := read(previous)
	if err != nil {
		return Snapshot{}, err
	}
	previous = s
	cores, _ := cpu.Counts(true)
	return Snapshot{Processes: list, Cores: cores}, nil
}

func read(prev *sample) ([]Process, *sample, error) {
	bootTime, err := host.BootTime()
	if err != nil {
		return nil, nil, err
	}
	memory, err := mem.VirtualMemory()
	if err != nil {
		return nil, nil, err
	}
	dirs, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	current := &sample{time: now, ticks: make(map[pidStart]uint64, len(dirs))}
	pageSize := uint64(os.Getpagesize())
	list := make([]Process, 0, len(dirs))
	for _, dir := range dirs {
		pid, err := strconv.Atoi(filepath.Base(dir))
		if err != nil {
			continue
		}
		// The process may exit while it is being read
		stat, err := readStat(dir)
		if err != nil {
			continue
		}
		key := pidStart{pid, stat.startTicks}
		ticks := stat.utime + stat.stime
		current.ticks[key] = ticks

		p := Process{
			PID:       pid,
			PPID:      stat.ppid,
			Name:      stat.name,
			Kernel:    pid == 2 || stat.ppid == 2,
			State:     stat.state,
			Threads:   stat.threads,
			Priority:  stat.priority,
			Nice:      stat.nice,
			Memory:    stat.rssPages * pageSize,
			StartTime: int64(bootTime) + int64(float64(stat.startTicks)/cpu.ClocksPerSec),
		}
		if memory.Total > 0 {
			p.MemoryPercent = float64(p.Memory) / float64(memory.Total) * 100
		}
		if prev != nil {
			if prevTicks, ok := prev.ticks[key]; ok && ticks >= prevTicks {
				seconds := now.Sub(prev.time).Seconds()
				p.CPU = float64(ticks-prevTicks) / cpu.ClocksPerSec / seconds * 100
			}
		}

		cmdline, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		p.Command = strings.TrimSpace(string(bytes.ReplaceAll(cmdline, []byte{0}, []byte{' '})))
		if p.Command == "" {
			p.Command = "[" + p.Name + "]"
		}

		// The owner of /proc/<pid> is the effective user of the process, like ps shows it
		if info, err := os.Stat(dir); err == nil {
			if st, ok := info.Sys().(*syscall.Stat_t); ok {
				p.UID = int(st.Uid)
				p.User = username(p.UID)
			}
		}

		list = append(list, p)
	}
	return list, current, nil
}

type stat struct {
	name       string
	state      string
	ppid       int
	utime      uint64
	stime      uint64
	priority   int
	nice       int
	threads    int
	startTicks uint64
	rssPages   uint64
}

// readStat parses /proc/<pid>/stat, see proc_pid_stat(5). The name is in parentheses and may
// contain spaces and parentheses itself, so the fields are counted from the last ")".
func readStat(dir string) (stat, error) {
	data, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return stat{}, err
	}
	open := bytes.IndexByte(data, '(')
	closing := bytes.LastIndexByte(data, ')')
	if open == -1 || closing < open {
		return stat{}, fmt.Errorf("%s: invalid stat", dir)
	}
	// fields[0] is field 3 of the man page (state)
	fields := strings.Fields(string(data[closing+1:]))
	if len(fields) < 22 {
		return stat{}, fmt.Errorf("%s: invalid stat", dir)
	}

	var errs []error
	parseInt := func(i int) int {
		v, err := strconv.Atoi(fields[i])
		errs = append(errs, err)
		return v
	}
	parseUint := func(i int) uint64 {
		v, err := strconv.ParseUint(fields[i], 10, 64)
		errs = append(errs, err)
		return v
	}
	s := stat{
		name:       string(data[open+1 : closing]),
		state:      fields[0],
		ppid:       parseInt(1),
		utime:      parseUint(11),
		stime:      parseUint(12),
		priority:   parseInt(15),
		nice:       parseInt(16),
		threads:    parseInt(17),
		startTicks: parseUint(19),
		rssPages:   parseUint(21),
	}
	if err := errors.Join(errs...); err != nil {
		return stat{}, fmt.Errorf("%s: %w", dir, err)
	}
	return s, nil
}

func username(uid int) string {
	if name, ok := users[uid]; ok {
		return name
	}
	name := strconv.Itoa(uid)
	if u, err := user.LookupId(name); err == nil {
		name = u.Username
	}
	users[uid] = name
	return name
}

var signals = map[string]syscall.Signal{
	"TERM": syscall.SIGTERM,
	"KILL": syscall.SIGKILL,
}

// Signal sends "TERM" or "KILL" to a process.
func Signal(pid int, signal string) error {
	sig, ok := signals[signal]
	if !ok {
		return fmt.Errorf("unsupported signal %q", signal)
	}
	if pid <= 1 {
		return fmt.Errorf("refusing to signal PID %d", pid)
	}
	if pid == os.Getpid() {
		return errors.New("refusing to signal the panel itself")
	}
	return syscall.Kill(pid, sig)
}
