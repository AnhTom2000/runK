package container

import (
	"fmt"
	"os"
	"os/exec"
	"runK/constant"
	"runK/utils"
	"syscall"

	log "github.com/sirupsen/logrus"
)

// NewParentProcess 构建command用于启动一个新的父进程
/*
这里是父进程，也就是当前进程执行的内容。
1. 这里的/proc/self/exe调用中，/proc/self/ 指当前运行进程自己的环境，exec 自己调用自己，使用这种方式对创建出来的进程进行初始化
2. args是参数，init是传递给创建出来的进程第一个参数，本例中，init参数去调用initCommand去初始化进程的一些环境和资源
3. 下面的clone参数去fork出来一个新进程，并使用namespace隔离新创建的进程和外部环境，新的namespace会使用被复制的namespace的参数
4. 如果用户指定了-it参数，就需要把当前的进程输入输出导入到标准输入输出上
*/

func NewParentProcess(tty bool, volume, containerId, imageName string, envSlice []string) (*exec.Cmd, *os.File) {
	// 创建匿名管道用于传递参数（父子进程间通过管道通信），将readPipe作为子进程的ExtraFiles，子进程从readPipe中读取参数，当父进程希望子进程继承某些文件描述符，就往里面写
	// cmd.ExtraFiles []*os.File 是一个exec.Cmd的一个字段，当调用cmd.Start()时（底层会fork+exec），这个切片里面的文件描述符会按顺序传递给子进程
	// 从下标3开始，0/1/2为stdin/stdout/stderr，父进程可以把额外需要给子进程用的文件、管道、socket等放进ExtraFiles，子进程启动后可以最直接通过对应的文件描述符读写，不用按名字open
	// 把readPipe放进程，为了让子进程一启动就有一个现成的读端文件描述符可以用。父进程用写端往里面写数据，子进程就通过对应的文件描述符读，完成通信
	// 父进程则通过writePipe将参数写入管道
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		log.Errorf("New pipe error %v", err)
		return nil, nil
	}
	cmd := exec.Command(constant.EXECSELF, "init")
	// cmd -> /proc/self/exec init /bin/sh
	// /proc/self/exe 表示当前进程的可执行文件，也就是runK
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS |
			syscall.CLONE_NEWNET | syscall.CLONE_NEWIPC,
	}
	// 将标准输入输出连接到终端，方便交互
	if tty {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	} else {
		dirPath := fmt.Sprintf(constant.InfoLocFormat, containerId)
		if err = os.MkdirAll(dirPath, constant.Perm0622); err != nil {
			log.Errorf("NEwParentProcess mkdir %s error %v", dirPath, err)
			return nil, nil
		}
		stdLogFilePath := dirPath + GetLogFile(containerId)
		stdLogFile, err := os.Create(stdLogFilePath)
		if err != nil {
			log.Errorf("NewParentprocess create file %s error %v", stdLogFilePath, err)
			return nil, nil
		}
		cmd.Stdout = stdLogFile
		cmd.Stderr = stdLogFile
	}
	cmd.ExtraFiles = []*os.File{readPipe}
	// cmd.Dir 不是用于挂载目录的
	// 用于设置子进程的工作目录，即子进程在执行时的当前目录
	NewWorkSpace(containerId, imageName, volume)
	cmd.Dir = utils.GetMerged(containerId)
	cmd.Env = append(cmd.Env, envSlice...)
	return cmd, writePipe
}
