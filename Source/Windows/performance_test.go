package main

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestPerformanceCounters(t *testing.T) {
	if unsafe.Sizeof(performanceInfo{}) != 104 {
		t.Fatal("Win64 layout size changed")
	}
	p := performanceInfo{CommitTotal: 2000, CommitLimit: 8000, CommitPeak: 3000, PageSize: 4096, ProcessCount: 130, ThreadCount: 2100}
	m, ok := commitMetrics(p)
	if !ok || m["commitUsed"] != uint64(8192000) || m["commitLimit"] != uint64(32768000) || m["processCount"] != uint32(130) {
		t.Fatal("commit conversion", m)
	}
	p.PageSize = 0
	if _, ok = commitMetrics(p); ok {
		t.Fatal("zero page size accepted")
	}
	p.PageSize = 4096
	p.CommitLimit = ^uintptr(0)
	if _, ok = commitMetrics(p); ok {
		t.Fatal("overflow accepted")
	}
}
func TestPowerMetrics(t *testing.T) {
	var b [12]byte
	b[0] = 1
	b[1] = 8
	b[2] = 77
	b[3] = 0
	binary.LittleEndian.PutUint32(b[4:8], 0xffffffff)
	m := powerMetrics(b)
	if m["battery"] != 77 || m["ac"] != "online" || m["charging"] != true || m["batterySeconds"] != int64(-1) {
		t.Fatal("AC charging", m)
	}
	b[0] = 0
	b[1] = 1
	binary.LittleEndian.PutUint32(b[4:8], 3600)
	m = powerMetrics(b)
	if m["ac"] != "battery" || m["batterySeconds"] != int64(3600) || m["charging"] != false {
		t.Fatal("battery estimate", m)
	}
	b[0] = 255
	b[1] = 255
	b[2] = 255
	m = powerMetrics(b)
	if m["battery"] != -1 || m["ac"] != "unknown" || m["charging"] != false {
		t.Fatal("unknown must not fabricate")
	}
	b[1] = 128
	b[2] = 99
	m = powerMetrics(b)
	if m["battery"] != -1 {
		t.Fatal("no battery")
	}
}
