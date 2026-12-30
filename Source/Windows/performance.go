package main

import "encoding/binary"

// Win64 PERFORMANCE_INFORMATION: DWORD cb, ten SIZE_T counters, three DWORDs.
type performanceInfo struct {
	Size                                               uint32
	Pad                                                uint32
	CommitTotal, CommitLimit, CommitPeak               uintptr
	PhysicalTotal, PhysicalAvailable, SystemCache      uintptr
	KernelTotal, KernelPaged, KernelNonpaged, PageSize uintptr
	HandleCount, ProcessCount, ThreadCount             uint32
}

func commitMetrics(p performanceInfo) (map[string]any, bool) {
	page := uint64(p.PageSize)
	if page == 0 || p.CommitLimit == 0 {
		return nil, false
	}
	max := ^uint64(0) / page
	if uint64(p.CommitTotal) > max || uint64(p.CommitLimit) > max || uint64(p.CommitPeak) > max {
		return nil, false
	}
	return map[string]any{"commitUsed": uint64(p.CommitTotal) * page, "commitLimit": uint64(p.CommitLimit) * page, "commitPeak": uint64(p.CommitPeak) * page, "processCount": p.ProcessCount, "threadCount": p.ThreadCount}, true
}
func powerMetrics(b [12]byte) map[string]any {
	ac := "unknown"
	if b[0] == 0 {
		ac = "battery"
	} else if b[0] == 1 {
		ac = "online"
	}
	battery := -1
	if b[2] <= 100 && b[1] != 255 && b[1]&128 == 0 {
		battery = int(b[2])
	}
	charging := b[1] != 255 && b[1]&128 == 0 && b[1]&8 != 0
	seconds := int64(-1)
	if ac == "battery" && battery >= 0 {
		t := binary.LittleEndian.Uint32(b[4:8])
		if t != 0xffffffff {
			seconds = int64(t)
		}
	}
	return map[string]any{"battery": battery, "ac": ac, "charging": charging, "batterySeconds": seconds}
}
