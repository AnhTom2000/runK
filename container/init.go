package container

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runK/constant"
	"strings"
	"syscall"

	"github.com/pkg/errors"

	log "github.com/sirupsen/logrus"
)

const fdIndex = 3

// 启动容器的init进程
/*

 */
func RunContainerInitProcess() error {
	cmdArray := readUserCommand()

	if len(cmdArray) == 0 {
		return errors.New("run container get user commad error,cmdArray is nil")
	}
	setupMount()

	path, err := exec.LookPath(cmdArray[0])
	if err != nil {
		log.Errorf("Exec loop path error %v", err)
		return err
	}

	log.Infof("Find path %s", path)
	// command-> /bin/sh
	// argv -> [/bin/sh]
	if err := syscall.Exec(path, cmdArray[0:], os.Environ()); err != nil {
		// syscall.Exec(command,argv,os.Environ()) 相当于调用系统执行命令
		// 并将当前进程替换为一个新的进程，同时将当前进程的环境变量传递给新的进程
		log.Errorf("RunContainerInitProcess exec : " + err.Error())
	}
	return nil
}

func readUserCommand() []string {
	pipe := os.NewFile(uintptr(fdIndex), "pipe")
	defer pipe.Close()
	msg, err := io.ReadAll(pipe)

	if err != nil {
		log.Errorf("init read pipe error %v", err)
		return nil
	}
	msgStr := string(msg)
	return strings.Split(msgStr, " ")
}

/*
初始化挂载点
*/
func setupMount() {
	pwd, err := os.Getwd()
	if err != nil {
		log.Errorf("Get current location error %v", err)
		return
	}
	log.Infof("Current location is %s", pwd)
	// systemd 加入linux后，mount namespace就变成shared by default
	// 必须显示声明要新的mount namespace独立
	// 不先做private mount，会导致挂载事件外泄，后续直接pivotRoot会出现invalid argument错误
	err = syscall.Mount("", constant.ROOTDIR, "", syscall.MS_PRIVATE|syscall.MS_REC, "")

	err = pivotRoot(pwd)

	if err != nil {
		log.Errorf("pivotRoot failed,detail: %v", err)
		return
	}
	// mount /proc
	defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	_ = syscall.Mount("proc", "/proc", "proc", uintptr(defaultMountFlags), "")

	_ = syscall.Mount("tmpfs", "/dev", "tmpfs", syscall.MS_NOSUID|syscall.MS_STRICTATIME, "mode=755")
	_ = syscall.Mknod("/dev/null", syscall.S_IFCHR|0666, makeDev(1, 3))
	_ = syscall.Mknod("/dev/zero", syscall.S_IFCHR|0666, makeDev(1, 5))
	_ = syscall.Mknod("/dev/random", syscall.S_IFCHR|0666, makeDev(1, 8))
	_ = syscall.Mknod("/dev/urandom", syscall.S_IFCHR|0666, makeDev(1, 9))

	setContainerEnv()
}

func makeDev(major, minor int) int {
	return (major << 8) | (minor & 0xff) | ((minor & 0xfff00) << 12)
}

func pivotRoot(root string) error {
	if err := syscall.Mount(root, root, "bind", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return errors.Wrap(err, "mount rootfs to itself")
	}
	// 创建 rootfs/.pivot_root 目录用于存储old_root
	pivotDir := filepath.Join(root, constant.PIVOT_ROOT)
	if err := os.Mkdir(pivotDir, constant.Perm0777); err != nil {
		return err
	}
	// 执行pivot_root调用,将系统rootfs切换到新的rootfs，
	// PivotRoot调用会把 old_root 挂载到pivotDir，也就是rootfs/ .pivot_root，挂载点现在依然可以在mount命令看到
	if err := syscall.PivotRoot(root, pivotDir); err != nil {
		return errors.WithMessagef(err, "pivotRoot failed,new_root:%v old_put:%v", root, pivotDir)
	}
	// 修改当前的工作目录到根目录
	if err := syscall.Chdir(constant.ROOTDIR); err != nil {
		return errors.WithMessage(err, "chdir to / failed")
	}

	//
	pivotDir = filepath.Join(constant.ROOTDIR, constant.PIVOT_ROOT)
	if err := syscall.Unmount(pivotDir, syscall.MNT_DETACH); err != nil {
		return errors.WithMessage(err, "unmount pivot_root dir")
	}
	return os.Remove(pivotDir)
}
