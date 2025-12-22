package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"runK/constant"
	"runK/container"
	"strings"

	log "github.com/sirupsen/logrus"
)

func ExecContainer(containerName string, comArray []string) {
	// 根据容器名称获取容器id
	containerId := container.GetContainerIdByName(containerName)

	pid, err := GetPidByContainerId(containerId)
	if err != nil {
		log.Errorf("Exec container getContainerPidByname %s error %v", containerId, err)
		return
	}

	// 构造exec.Command 执行当前进程的可执行文件
	cmd := exec.Command(constant.EXECSELF, "exec")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	// 将传进来的执行命令根据空格连接，比如要启动可交互的bash
	cmdStr := strings.Join(comArray, " ")
	log.Infof("container pid: %ss command: %s", pid, cmdStr)
	_ = os.Setenv(container.EnvExecPid, pid)
	_ = os.Setenv(container.EnvExecCmd, cmdStr)
	// 把指定PID进程的环境变量传递给新启动的进程，实现通过exec命令也能查询到容器的环境变量
	containerEnvs := GetEnvsByPid(pid)
	cmd.Env = append(os.Environ(),containerEnvs...)
	if err = cmd.Run(); err != nil{
		log.Errorf("Exec container %s error %v",containerId,err)
	}
}

// 获取指定PID进程的环境变量
func GetEnvsByPid(pid string) []string {
	envsPath := fmt.Sprintf("/proc/%s/environ", pid)
	contentBytes, err := os.ReadFile(envsPath)
	if err != nil {
		log.Errorf("Read file %s error %v", envsPath, err)
		return nil
	}
	envs := parseEnvs(contentBytes)
	return envs
}

func parseEnvs(contentBytes []byte) []string {
	parts := bytes.Split(contentBytes, []byte{0}) // [][] byte
	envs := make([]string, 0, len(parts))
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		envs = append(envs, string(p))
	}
	return envs
}

// 根据容器id获取容器里面init进程的pid
func GetPidByContainerId(containerId string) (string, error) {
	dirPath := fmt.Sprintf(constant.InfoLocFormat, containerId)
	// 读取对应容器的配置文件
	configFilePath := path.Join(dirPath, constant.ConfigName)
	fmt.Println("configFilePath>", configFilePath)
	contentBytes, err := os.ReadFile(configFilePath)
	if err != nil {
		return "", err
	}
	// 反序列化为containerIfo
	var containerInfo container.ContainerInfo
	if err = json.Unmarshal(contentBytes, &containerInfo); err != nil {
		return "", err
	}
	return containerInfo.Pid, nil
}
