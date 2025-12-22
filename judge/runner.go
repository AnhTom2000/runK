package judge

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runK/cgroups"
	"runK/cgroups/res"
	"runK/constant"
	"runK/container"
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

// 启动评测机容器执行自动化运行脚本
func RunInContainer(containerId, imageName, volume string, resouceCfg *res.ResourceConfig, timeoutSeconds int) error {
	// 容器内执行自动化运行脚本，run.sh
	comArray := []string{"sh", "/code/run.sh"}

	parent, writePipe := container.NewParentProcess(false, volume, containerId, imageName, []string{})

	if parent == nil {
		return fmt.Errorf("failed to create parent process")
	}

	if err := parent.Start(); err != nil {
		return fmt.Errorf("failed to start container: %v", err)
	}

	log.Infof("Container started, PID: %d", parent.Process.Pid)

	cgroupManager := cgroups.NewCgroupManager("runK-judge-" + containerId)
	_ = cgroupManager.Set(resouceCfg)
	_ = cgroupManager.Apply(parent.Process.Pid)

	log.Infof("Cgroup applied: memoryLimit=%s", resouceCfg.MemoryLimit)

	sendInitCommand(comArray, writePipe)

	done := make(chan error, 1)
	go func() {
		done <- parent.Wait()
	}()
	var waitErr error
	select {
	case waitErr := <-done:
		if waitErr != nil {
			log.Warnf("Container exited with error: %v", waitErr)
		}
		log.Info("Container finished")
	case <-time.After(time.Duration(timeoutSeconds) * time.Second):
		log.Warnf("Container Timeout: %d, Check CPU Time...", timeoutSeconds)
		parent.Process.Kill()
		cpuTime, err := getCpuTime(containerId)
		if err != nil {
			log.Errorf("Failed to read CPU usage: %v", err)
		}
		cpuTime = cpuTime / 1000
		log.Infof("Actual CPU TIME: %d ms", cpuTime)
		if cpuTime > int64(timeoutSeconds) {
			waitErr = fmt.Errorf("TLE: CPU time: %d ms", cpuTime)
		} else {
			waitErr = fmt.Errorf("TLE: Container Timeout :%d ms", timeoutSeconds)
		}
		<-done
	}
	time.Sleep(200 * time.Millisecond)
	cgroupManager.Destory()
	return waitErr
}

// sendInitCommand 通过管道发送命令给容器
func sendInitCommand(comArray []string, writePipe *os.File) {
	command := strings.Join(comArray, " ")
	log.Infof("Sending command: %s", command)
	_, _ = writePipe.WriteString(command)
	_ = writePipe.Close()
}

func getCpuTime(containerId string) (int64, error) {
	cpuStatPath := filepath.Join(constant.CgroupRoot, "runK-judge-"+containerId, "cpu.stat")
	file, err := os.Open(cpuStatPath)
	if err != nil {
		log.Errorf("open cpu.stat failed: %v", err)
		return 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "usage_usec") {
			field := strings.Fields(line)
			if len(field) > 2 {
				usage, err := strconv.ParseInt(field[1], 10, 64)
				if err != nil {
					log.Errorf("parse cpu usage failed: %v", err)
					return 0, err
				}
				return usage, nil
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return 0, fmt.Errorf("usage_usec not found in path %s", cpuStatPath)
}
