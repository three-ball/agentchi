package sysload

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, root, name, text string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func meminfo(t *testing.T, root string, availPct int) {
	write(t, root, "meminfo", fmt.Sprintf("MemTotal: 1000000 kB\nMemFree: 1 kB\nMemAvailable: %d kB\n", 10000*availPct))
}

func cpu(t *testing.T, root string, busy, idle uint64) {
	write(t, root, "stat", fmt.Sprintf("cpu  %d 0 0 %d 0 0 0 0 0 0\ncpu0 1 0 0 1 0 0 0 0 0 0\ncpu1 1 0 0 1 0 0 0 0 0 0\n", busy, idle))
}

func proc(t *testing.T, root string, pid int, name string, ticks uint64, rssMB int) {
	d := fmt.Sprint(pid)
	write(t, root, d+"/comm", name+"\n")
	write(t, root, d+"/stat", fmt.Sprintf("%d (%s) S 1 1 1 0 -1 0 0 0 0 0 %d 0 0 0 20 0 1 0 0 0 0", pid, name+" x", ticks))
	write(t, root, d+"/statm", fmt.Sprintf("0 %d 0 0 0 0 0", rssMB*(1<<20)/os.Getpagesize()))
}

func TestRAMAlertNamesTheBiggestProgram(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	m := &Monitor{Root: root, Threshold: func() int { return 90 }, Now: func() time.Time { return now }}
	cpu(t, root, 1, 100)
	proc(t, root, 10, "chrome", 0, 3000)
	proc(t, root, 11, "chrome", 0, 3000)
	proc(t, root, 12, "node", 0, 500)
	meminfo(t, root, 50)
	m.Tick()
	meminfo(t, root, 8)
	for i := 0; i < ramSamples-1; i++ {
		m.Tick()
		if m.Status().Active {
			t.Fatal("alert too early")
		}
	}
	m.Tick()
	st := m.Status()
	if !st.Active || st.Kind != "ram" || st.Pct != 92 || st.Proc != "chrome" || st.Seq != 1 || st.Value < 5900 || st.Value > 6100 {
		t.Fatalf("%+v", st)
	}
	meminfo(t, root, 50)
	m.Tick()
	if !m.Status().Active {
		t.Fatal("one calm sample does not end it")
	}
	m.Tick()
	if m.Status().Active {
		t.Fatal("two calm samples end it")
	}
	// back within 10 minutes: active again, no new announcement
	meminfo(t, root, 8)
	for i := 0; i < ramSamples; i++ {
		m.Tick()
	}
	if s := m.Status(); !s.Active || s.Seq != 1 {
		t.Fatalf("flapping must stay quiet: %+v", s)
	}
}

func TestCPUAlert(t *testing.T) {
	root := t.TempDir()
	m := &Monitor{Root: root, Threshold: func() int { return 90 }}
	meminfo(t, root, 80)
	var busy, idle, ticks uint64
	step := func(dBusy, dIdle, dTicks uint64) {
		busy, idle, ticks = busy+dBusy, idle+dIdle, ticks+dTicks
		cpu(t, root, busy, idle)
		proc(t, root, 20, "ffmpeg", ticks, 100)
		proc(t, root, 21, "bash", 1, 1)
		m.Tick()
	}
	step(0, 200, 0)
	for i := 0; i < cpuSamples; i++ {
		step(196, 4, 190) // two cores: 190 of 200 ticks
	}
	st := m.Status()
	if !st.Active || st.Kind != "cpu" || st.Proc != "ffmpeg" || st.Pct != 98 || st.Value < 180 || st.Value > 200 {
		t.Fatalf("%+v", st)
	}
}

func TestOffAndMissingProc(t *testing.T) {
	m := &Monitor{Root: filepath.Join(t.TempDir(), "none"), Threshold: func() int { return 90 }}
	for i := 0; i < 10; i++ {
		m.Tick()
	}
	if m.Status().Active {
		t.Fatal("no /proc, no alert")
	}
	root := t.TempDir()
	meminfo(t, root, 1)
	m = &Monitor{Root: root, Threshold: func() int { return 0 }}
	for i := 0; i < 10; i++ {
		m.Tick()
	}
	if m.Status().Active {
		t.Fatal("off means off")
	}
}
