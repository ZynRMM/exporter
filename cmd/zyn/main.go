package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type Host struct {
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

type Machine struct {
	ID string
	Host Host
	Metric Metric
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

func (a *Agent) collector() (*Machine, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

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
		return nil, err
	}
	return &Machine{
		ID: "123",
		Host: *h,
		Metric: *m,
	},nil
}

func (a *Agent) Start(ctx context.Context, interval int) {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <- ctx.Done():
			return
		case <- ticker.C:
			machine, err := a.collector()
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(machine)
		}
	}
}


func main() {
	ctx , stop := signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
	defer stop()

	agent:= Agent{}
	agent.Start(ctx,5)
}
