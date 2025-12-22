package container

import (
	"os"
	"os/exec"
	"runK/constant"
	"runK/utils"

	log "github.com/sirupsen/logrus"
)

func createLower(containerId, imageName string) {
	lowerPath := utils.GetLower(containerId)
	imagePath := utils.GetImage(imageName)
	log.Infof("lower:=%s image.tar:%s", lowerPath, imagePath)
	exist, err := utils.PathExists(lowerPath)
	if err != nil {
		log.Infof("Fail to judge whether dir %s exists. %v", lowerPath, err)
	}
	if !exist {
		if err = os.MkdirAll(lowerPath, constant.Perm0777); err != nil {
			log.Errorf("Mkdir dir %s error. %v", lowerPath, err)
		} else {
			log.Infof("Mkdir dir %s success.", lowerPath)
		}
		if _, err = exec.Command("tar", "-xvf", imagePath, "-C", lowerPath).CombinedOutput(); err != nil {
			log.Errorf("Untar dir %s error %v", lowerPath, err)
		} else {
			log.Info("tar dir %s success", imagePath)
		}
	}
}

func createDir(containerId string) {
	dirs := []string{
		utils.GetMerged(containerId),
		utils.GetUpper(containerId),
		utils.GetWorker(containerId),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, constant.Perm0777); err != nil {
			log.Errorf("mkdir dir %s error. %v", dir, err)
		}
	}
}

// 挂载联合文件系统
func mountOverlayFS(containerId string) {
	// 拼接参数
	// e.g. lowerdir=/root/busybox,upperdir=/root/upper,worddir=/root/work
	lower := utils.GetLower(containerId)
	upper := utils.GetUpper(containerId)
	work := utils.GetWorker(containerId)
	dirs := utils.GetOverlayFSDir(lower, upper, work)
	mergePath := utils.GetMerged(containerId)
	// 挂载命令：mount -t overlay overlay -o lowerdir=/root/{containerId}/lower,
	// upperdir=/root/{containerId}/upper
	// workdir=/root/{containerId}/work /root/{containerId}/merged
	cmd := exec.Command("mount", "-t", "overlay", "overlay", "-o", dirs, mergePath)
	log.Infof("mount overlayfs: [%s]", cmd.String())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Errorf("%v", err)
	}
}

// 用户代码运行完后，删除生成的临时目录
func deleteDirs(containerId string) {
	dirs := []string{
		utils.GetMerged(containerId),
		utils.GetUpper(containerId),
		utils.GetWorker(containerId),
		utils.GetLower(containerId),
		utils.GetRoot(containerId),
	}
	for _, dir := range dirs {
		if err := os.RemoveAll(dir); err != nil {
			log.Errorf("Remove dir %s error %v", dir, err)
		}
	}
}

func unmountOverlayFS(containerId string) {
	mntPath := utils.GetMerged(containerId)
	cmd := exec.Command("umount", "-l", mntPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	log.Infof("umountOverlayFS,cmd:%v", cmd.String())
	if err := cmd.Run(); err != nil {
		log.Errorf("%v", err)
	}
}
