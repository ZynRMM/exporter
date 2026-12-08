package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"errors"
)

type Host struct {
	ID             string
	Hostname       string
	OSName         string
	OSVersion      string
	OSArchitecture string
	CPUName        string
	CPUCores       int
	MemoryTotal    uint64
	DiskTotal      uint64
}

type Metric struct {
	CPUUsage    float64
	MemoryUsage float64
	DiskUsage   float64
	DiskFree    uint64
}

type IAgent interface {
	Start(ctx context.Context) error
}

type Agent struct {}

func (a *Agent) hostInfo(ctx context.Context) (*Host, error){
	hostInfo,err := host.InfoWithContext(ctx);
	if err != nil {
		return nil, err
	}
	cpuInfo, err := cpu.InfoWithContext(ctx)
	if err != nil {
		return nil, err
	}
	cpuCounts, err := cpu.CountsWithContext(ctx,true)
	if err != nil {
		return nil, err
	}
	virtualMem, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, err
	}
	diskUsage, err := disk.UsageWithContext(ctx,"C:\\")
	if err != nil {
		return nil, err
	}

	return &Host{
		ID: hostInfo.HostID,
		Hostname: hostInfo.Hostname,
		OSName: hostInfo.Platform,
		OSVersion: hostInfo.PlatformVersion,
		OSArchitecture: hostInfo.KernelArch,
		CPUName: cpuInfo[0].ModelName,
		CPUCores: cpuCounts,
		MemoryTotal: virtualMem.Total,
		DiskTotal: diskUsage.Total,
	}, nil
}

func (a *Agent) metricInfo(ctx context.Context) (*Metric, error) {
	cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil {
		return nil, err
	}
	if len(cpuPercent) == 0 {
		return nil, fmt.Errorf("cpu percent: empty")
	}
	virtualMem, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, err
	}
	diskUsage, err := disk.UsageWithContext(ctx, "C:\\")
	if err != nil {
		return nil, err
	}

	return &Metric{
		CPUUsage:    cpuPercent[0],
		MemoryUsage: virtualMem.UsedPercent,
		DiskUsage:   diskUsage.UsedPercent,
		DiskFree:    diskUsage.Free,
	}, nil

}
func (a* Agent) send(ctx context.Context, message ...interface{}) error {
	return nil
}
// func (a* Agent) receive(ctx context.Context, message ...interface{}) error {
// 	return  nil
// }

func (a *Agent) Start(ctx context.Context) error {
	var (
		wg      sync.WaitGroup
		h    	*Host
		m  		*Metric
		hErr    error
		mErr    error
	)

	wg.Go(func() {h, hErr = a.hostInfo(ctx)})
	wg.Go(func() {m, mErr = a.metricInfo(ctx)})
	wg.Wait()

	if err := errors.Join(hErr, mErr); err != nil {
		return err
	}
	a.send(ctx,h,m)
	return nil;
}

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		60 * time.Minute,
	)
	defer cancel();

	agent := Agent{};
	agent.Start(ctx)
}
