// Package sysload watches the machine Agentchi runs on and says when its RAM or CPU is nearly full and which
// program is using the most. It reads /proc, so it does nothing on systems without it.
package sysload

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Status is what the dock shows: Active while the machine is overloaded, and Seq grows with every new alert (the
// dock plays its sweat and toast once per Seq).
type Status struct {
	Active bool    `json:"active"`
	Seq    int     `json:"seq"`
	Kind   string  `json:"kind,omitempty"`  // "ram" or "cpu"
	Pct    int     `json:"pct,omitempty"`   // how full the machine is
	Proc   string  `json:"proc,omitempty"`  // the program using the most (all its processes added up)
	Value  float64 `json:"value,omitempty"` // that program's use: MB of RAM, or percent of one core
}

// Monitor samples the machine. Call Tick every few seconds.
type Monitor struct {
	Root      string     // /proc by default (tests point it at a fake one)
	Threshold func() int // percent that counts as full; 0 turns the alert off
	Now       func() time.Time

	mu       sync.Mutex
	st       Status
	cpuPrev  cpuTimes
	havePrev bool
	procPrev map[int]uint64 // pid -> utime+stime at the previous scan
	hot      map[string]int // kind -> consecutive samples above the threshold
	calm     int
	lastSeq  time.Time
	topCPU   topProc
}

// Samples above the threshold it takes to alert: RAM is steady, CPU spikes, so it must hold longer.
const (
	ramSamples  = 3                // 15 s at one sample per 5 s
	cpuSamples  = 6                // 30 s
	calmSamples = 2                // samples below the threshold (minus 5 points) before the alert ends
	minGap      = 10 * time.Minute // a new alert is not announced again sooner than this
)

type cpuTimes struct{ total, idle uint64 }

// Status returns the current status.
func (m *Monitor) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st
}

func (m *Monitor) root() string {
	if m.Root != "" {
		return m.Root
	}
	return "/proc"
}

func (m *Monitor) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

// Tick takes one sample and updates the status.
func (m *Monitor) Tick() {
	m.mu.Lock()
	defer m.mu.Unlock()
	th := 0
	if m.Threshold != nil {
		th = m.Threshold()
	}
	if th <= 0 {
		m.st.Active, m.hot, m.calm, m.procPrev, m.havePrev = false, nil, 0, nil, false
		return
	}
	if m.hot == nil {
		m.hot = map[string]int{}
	}
	mem, memOK := memUsed(m.root())
	cur, ncpu, cpuOK := readCPU(m.root())
	cpu := -1.0
	if cpuOK {
		if m.havePrev && cur.total > m.cpuPrev.total {
			cpu = 100 * (1 - float64(cur.idle-m.cpuPrev.idle)/float64(cur.total-m.cpuPrev.total))
		}
		dTotal := cur.total - m.cpuPrev.total
		m.cpuPrev, m.havePrev = cur, true
		// Per-program CPU needs two scans: only look while the CPU is high.
		if cpu >= float64(th) {
			scan := scanProcs(m.root())
			m.cpuTop(scan, dTotal, ncpu)
			m.procPrev = scan.ticks
		} else {
			m.procPrev = nil
		}
	}
	for kind, v := range map[string]float64{"ram": mem, "cpu": cpu} {
		if (kind == "ram" && !memOK) || v < float64(th) {
			m.hot[kind] = 0
		} else {
			m.hot[kind]++
		}
	}
	need := map[string]int{"ram": ramSamples, "cpu": cpuSamples}
	kind := ""
	for _, k := range []string{"ram", "cpu"} { // RAM first: a full RAM is the worse trouble
		if m.hot[k] >= need[k] {
			kind = k
			break
		}
	}
	switch {
	case kind != "":
		m.calm = 0
		pct, proc, val := int(mem+.5), "", 0.0
		if kind == "cpu" {
			pct = int(cpu + .5)
			proc, val = m.topCPU.name, m.topCPU.value
		} else {
			proc, val = topRAM(m.root())
		}
		if !m.st.Active {
			if m.lastSeq.IsZero() || m.now().Sub(m.lastSeq) >= minGap {
				m.st.Seq++
				m.lastSeq = m.now()
			}
		}
		m.st.Active, m.st.Kind, m.st.Pct, m.st.Proc, m.st.Value = true, kind, pct, proc, val
	case m.st.Active:
		if mem < float64(th-5) && cpu < float64(th-5) {
			if m.calm++; m.calm >= calmSamples {
				m.st.Active, m.calm = false, 0
			}
		} else {
			m.calm = 0
		}
	}
}

// ---- reading /proc ----

func memUsed(root string) (pct float64, ok bool) {
	f, err := os.Open(filepath.Join(root, "meminfo"))
	if err != nil {
		return 0, false
	}
	defer f.Close()
	var total, avail float64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 2 {
			continue
		}
		v, _ := strconv.ParseFloat(fs[1], 64)
		switch fs[0] {
		case "MemTotal:":
			total = v
		case "MemAvailable:":
			avail = v
		}
	}
	if total <= 0 || avail <= 0 {
		return 0, false
	}
	return 100 * (1 - avail/total), true
}

func readCPU(root string) (t cpuTimes, ncpu int, ok bool) {
	f, err := os.Open(filepath.Join(root, "stat"))
	if err != nil {
		return t, 0, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 5 || !strings.HasPrefix(fs[0], "cpu") {
			continue
		}
		if fs[0] != "cpu" {
			ncpu++
			continue
		}
		for i, s := range fs[1:] {
			v, _ := strconv.ParseUint(s, 10, 64)
			if i >= 8 { // guest times are already counted in user
				break
			}
			t.total += v
			if i == 3 || i == 4 { // idle, iowait
				t.idle += v
			}
		}
		ok = true
	}
	if ncpu == 0 {
		ncpu = 1
	}
	return t, ncpu, ok
}

type procScan struct {
	ticks map[int]uint64
	names map[int]string
}

func scanProcs(root string) procScan {
	out := procScan{ticks: map[int]uint64{}, names: map[int]string{}}
	ents, _ := os.ReadDir(root)
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, e.Name(), "stat"))
		if err != nil {
			continue
		}
		s := string(b)
		i := strings.LastIndexByte(s, ')')
		if i < 0 {
			continue
		}
		fs := strings.Fields(s[i+1:]) // fs[0] is the state (field 3): utime and stime are fields 14 and 15
		if len(fs) < 13 {
			continue
		}
		u, _ := strconv.ParseUint(fs[11], 10, 64)
		st, _ := strconv.ParseUint(fs[12], 10, 64)
		out.ticks[pid] = u + st
		if c, err := os.ReadFile(filepath.Join(root, e.Name(), "comm")); err == nil {
			out.names[pid] = strings.TrimSpace(string(c))
		}
	}
	return out
}

type topProc struct {
	name  string
	value float64
}

// cpuTop finds the program that used the most CPU since the previous scan (all its processes added up).
func (m *Monitor) cpuTop(scan procScan, dTotal uint64, ncpu int) {
	if m.procPrev == nil || dTotal == 0 {
		return
	}
	sum := map[string]uint64{}
	for pid, t := range scan.ticks {
		if p, ok := m.procPrev[pid]; ok && t >= p {
			sum[scan.names[pid]] += t - p
		}
	}
	var best topProc
	for n, t := range sum {
		if v := 100 * float64(t) / float64(dTotal) * float64(ncpu); v > best.value && n != "" {
			best = topProc{n, v}
		}
	}
	if best.name != "" {
		m.topCPU = best
	}
}

// topRAM names the program whose processes hold the most resident memory, and how many MB.
func topRAM(root string) (string, float64) {
	page := float64(os.Getpagesize())
	sum := map[string]float64{}
	ents, _ := os.ReadDir(root)
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, e.Name(), "statm"))
		if err != nil {
			continue
		}
		fs := strings.Fields(string(b))
		if len(fs) < 2 {
			continue
		}
		pages, _ := strconv.ParseFloat(fs[1], 64)
		c, _ := os.ReadFile(filepath.Join(root, e.Name(), "comm"))
		if n := strings.TrimSpace(string(c)); n != "" {
			sum[n] += pages * page / (1 << 20)
		}
	}
	names := make([]string, 0, len(sum))
	for n := range sum {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return sum[names[i]] > sum[names[j]] })
	if len(names) == 0 {
		return "", 0
	}
	return names[0], sum[names[0]]
}
