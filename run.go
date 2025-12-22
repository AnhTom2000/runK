package main

// 命令核心逻辑
import (
	"os"
	"runK/cgroups"
	"runK/cgroups/res"
	"runK/container"
	"strings"

	log "github.com/sirupsen/logrus"
)

/*
 */
func Run(tty bool, comArray, envSlice []string, res *res.ResourceConfig, volume, containerName, imageName string, portMappingt []string) {
	// 为新容器创建容器id
	containerId := container.GenerateContainerID()
	// clone父进程，创建一个新的进程
	parent, writePipe := container.NewParentProcess(tty, volume, containerId, imageName, envSlice)
	if parent == nil {
		log.Errorf("New parent process error")
		return
	}
	// Start方法在真正开始启动前创建好command的调用，首先会clone一个namespace隔离的子进程（上面的newparentprocess），
	// 在子进程里调用/proc/self/exe，自己调用自己，发送init参数，调用init方法，初始化容器的一些资源
	if err := parent.Start(); err != nil {
		log.Errorf("Run parent. Start err: %v", err)
		return
	}
	_, err := container.RecordContainerInfo(parent.Process.Pid, comArray, containerName, containerId, volume, portMappingt)
	if err != nil {
		log.Errorf("Record container info error %v", err)
		return
	}

	cgroupManager := cgroups.NewCgroupManager("runK-cgroup")
	defer cgroupManager.Destory()
	_ = cgroupManager.Set(res)
	_ = cgroupManager.Apply(parent.Process.Pid)
	log.Infof("Current container pid is %d", parent.Process.Pid)

	sendInitCommand(comArray, writePipe)

	if tty {
		_ = parent.Wait()
		container.DeleteWorkSpace(containerId, volume)
		_ = container.DeleteContainerInfo(containerId)
	}
}

func sendInitCommand(comArray []string, writePipe *os.File) {
	command := strings.Join(comArray, " ")
	log.Infof("command all is %s", command)
	_, _ = writePipe.WriteString(command)
	_ = writePipe.Close()
}
