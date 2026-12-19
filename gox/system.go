package gox

import (
	"runtime"
	"strings"
	"sync"
	"time"

	"speedtest/units"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

type SystemInfo struct {
	OS               string
	Distro           string
	Kernel           string
	Arch             string
	Hostname         string
	CPUModel         string
	CPUCores         int
	CPUPhysicalCores int
	CPUSpeedGHz      float64
	MemTotalGB       float64
	TotalDiskGB      float64
}

// GetSystemInfo collects host system information.
func GetSystemInfo() SystemInfo {
	info := SystemInfo{
		OS:               runtime.GOOS,
		Arch:             runtime.GOARCH,
		CPUModel:         runtime.GOARCH,
		CPUCores:         runtime.NumCPU(),
		CPUPhysicalCores: runtime.NumCPU(),
	}
	// Host info
	if h, err := host.Info(); err == nil && h != nil {
		info.Distro = h.Platform
		if h.PlatformVersion != "" {
			info.Distro += " " + h.PlatformVersion
		}
		if h.KernelArch != "" {
			info.Arch = h.KernelArch
		}
		info.Kernel = h.KernelVersion
		info.Hostname = h.Hostname
	}
	// CPU info
	if c, err := cpu.Info(); err == nil && len(c) > 0 {
		info.CPUModel = strings.TrimSpace(c[0].ModelName)
		info.CPUSpeedGHz = c[0].Mhz / 1000.0
	}
	if logical, err := cpu.Counts(true); err == nil && logical > 0 {
		info.CPUCores = logical
	}
	if physical, err := cpu.Counts(false); err == nil && physical > 0 {
		info.CPUPhysicalCores = physical
	}
	// Memory info
	if m, err := mem.VirtualMemory(); err == nil && m != nil {
		info.MemTotalGB = units.BytesToGB(m.Total)
	}
	// Disk info
	d, err := disk.Usage("/host")
	if err != nil {
		d, _ = disk.Usage("/")
	}
	if d != nil {
		info.TotalDiskGB = units.BytesToGB(d.Total)
	}
	return info
}

type SystemMetrics struct {
	Timestamp     int64
	CPUUsagePct   float64
	MemUsedPct    float64
	MemUsedGB     float64
	DiskUsedPct   float64
	DiskUsedGB    float64
	NetInMbps     float64
	NetOutMbps    float64
	UptimeSeconds int64
}

var (
	netMu       sync.Mutex
	lastNetRecv uint64
	lastNetSent uint64
	lastNetTime time.Time
)

// Loopback and virtual interfaces repeat traffic or never leave the machine,
// so counting them would inflate the network speed.
var virtualPrefixes = []string{"lo", "tailscale", "docker", "veth", "br-", "virbr", "podman", "tun", "wg"}

// netBytes adds up the traffic of the real network interfaces.
func netBytes() (recv, sent uint64, ok bool) {
	counters, err := net.IOCounters(true)
	if err != nil {
		return 0, 0, false
	}
next:
	for _, c := range counters {
		for _, prefix := range virtualPrefixes {
			if strings.HasPrefix(c.Name, prefix) {
				continue next
			}
		}
		recv += c.BytesRecv
		sent += c.BytesSent
		ok = true
	}
	return recv, sent, ok
}

// GetSystemMetrics collects current CPU, memory, disk, and network metrics.
func GetSystemMetrics() SystemMetrics {
	now := time.Now()
	metrics := SystemMetrics{
		Timestamp: now.Unix(),
	}
	// CPU usage, averaged since the previous call like the network rate below
	if percents, err := cpu.Percent(0, false); err == nil && len(percents) > 0 {
		metrics.CPUUsagePct = units.Round2(percents[0])
	}
	// Memory usage
	if m, err := mem.VirtualMemory(); err == nil && m != nil {
		metrics.MemUsedPct = units.Round2(m.UsedPercent)
		metrics.MemUsedGB = units.BytesToGB(m.Used)
	}
	// Disk usage
	d, err := disk.Usage("/host")
	if err != nil {
		d, _ = disk.Usage("/")
	}
	if d != nil {
		metrics.DiskUsedPct = units.Round2(d.UsedPercent)
		metrics.DiskUsedGB = units.BytesToGB(d.Used)
	}
	// Host uptime
	if h, err := host.Info(); err == nil && h != nil {
		metrics.UptimeSeconds = int64(h.Uptime)
	}
	// Network speed (Mbps)
	if currentRecv, currentSent, ok := netBytes(); ok {
		netMu.Lock()
		if !lastNetTime.IsZero() {
			elapsed := now.Sub(lastNetTime).Seconds()
			if elapsed > 0 {
				var deltaRecv, deltaSent uint64
				if currentRecv >= lastNetRecv {
					deltaRecv = currentRecv - lastNetRecv
				}
				if currentSent >= lastNetSent {
					deltaSent = currentSent - lastNetSent
				}
				metrics.NetInMbps = units.BytesToMbps(deltaRecv, elapsed)
				metrics.NetOutMbps = units.BytesToMbps(deltaSent, elapsed)
			}
		}
		lastNetRecv = currentRecv
		lastNetSent = currentSent
		lastNetTime = now
		netMu.Unlock()
	}
	return metrics
}
