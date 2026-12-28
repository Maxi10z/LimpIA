package system_info

import (
	"runtime"

	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
)

// DriveInfo describes a storage volume.
type DriveInfo struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	TotalBytes  uint64  `json:"totalBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	FreeBytes   uint64  `json:"freeBytes"`
	UsedPercent float64 `json:"usedPercent"`
}

// SystemSummary holds basic host and storage information.
type SystemSummary struct {
	Hostname        string      `json:"hostname"`
	OS              string      `json:"os"`
	Platform        string      `json:"platform"`
	PlatformVersion string      `json:"platformVersion"`
	Arch            string      `json:"arch"`
	Drives          []DriveInfo `json:"drives"`
	TotalBytes      uint64      `json:"totalBytes"`
	UsedBytes       uint64      `json:"usedBytes"`
	FreeBytes       uint64      `json:"freeBytes"`
}

// Service retrieves read-only system and disk information using gopsutil.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetSummary() (*SystemSummary, error) {
	summary := &SystemSummary{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	if info, err := host.Info(); err == nil {
		summary.Hostname = info.Hostname
		summary.Platform = info.Platform
		summary.PlatformVersion = info.PlatformVersion
	}

	partitions, err := disk.Partitions(false)
	if err != nil {
		return summary, nil
	}

	for _, p := range partitions {
		usage, err := disk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}
		mount := p.Mountpoint
		if runtime.GOOS == "windows" && len(mount) == 2 && mount[1] == ':' {
			mount = mount + `\`
		}
		d := DriveInfo{
			Device:      p.Device,
			Mountpoint:  mount,
			Fstype:      p.Fstype,
			TotalBytes:  usage.Total,
			UsedBytes:   usage.Used,
			FreeBytes:   usage.Free,
			UsedPercent: usage.UsedPercent,
		}
		summary.Drives = append(summary.Drives, d)
		summary.TotalBytes += d.TotalBytes
		summary.UsedBytes += d.UsedBytes
		summary.FreeBytes += d.FreeBytes
	}

	return summary, nil
}
