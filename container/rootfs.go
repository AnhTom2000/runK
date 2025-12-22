package container

import (
	"runK/utils"

	log "github.com/sirupsen/logrus"
)

func NewWorkSpace(containerId, imageName, volume string) {
	createLower(containerId, imageName)
	createDir(containerId)
	mountOverlayFS(containerId)

	if volume != "" {
		mntPath := utils.GetMerged(containerId)
		hostPath, containerPath, err := volumeExtract(volume)
		if err != nil {
			log.Errorf("extract volume failed，maybe volume parameter input is not correct，detail:%v", err)
			return
		}
		mountVolume(mntPath, hostPath, containerPath)
	}
}

func DeleteWorkSpace(containerId string, volume string) {

	// 如果指定了volume则需要先unmount volume
	// [NOTE] 一定要先 umount volume，然后在删除目录，否则由于bind mount 存在，删除临时目录会导致volume目录中的数据丢失。
	if volume != "" {
		_, containerPath, err := volumeExtract(volume)
		if err != nil {
			log.Errorf("extract volume failed, maybe volume parameter input is not correct, detail: %v", err)
			return
		}
		// umount /containerPath
		mntPath := utils.GetMerged(containerId)
		umountVolume(mntPath, containerPath)
	}

	unmountOverlayFS(containerId)
	deleteDirs(containerId)
}
