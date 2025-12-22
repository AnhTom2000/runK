package cgroups

import (
	"os"
	"path"
	"runK/cgroups/fs"
	"runK/cgroups/res"
	"runK/constant"

	log "github.com/sirupsen/logrus"
)

type CgroupManager struct {
	Path     string
	Resource *res.ResourceConfig // 包含统一的资源配置，只需要在创建cgroup时设置一次即可，故这里用指针
}

// 构造函数
func NewCgroupManager(path string) *CgroupManager {
	return &CgroupManager{
		Path: path,
	}
}

// 做一次统一的注册到子管理组的cgroup.procs文件中
func (c *CgroupManager) Apply(pid int) error {
	// /sys/fs/cgroup/[cgroupPath]
	for _, controllerIns := range fs.ControllerIns {
		err := controllerIns.Apply(pid, c.Path)
		if err != nil {
			log.Errorf("apply cgroup %s faild : %v", c.Path, err)
		}
	}
	return nil
}

func (c *CgroupManager) Set(config *res.ResourceConfig) error {
	for _, ctrl := range fs.ControllerIns {
		if err := ctrl.Set(c.Path, config); err != nil {
			log.Errorf("set cgroup %s %s failed: %v", c.Path, ctrl.Name(), err)
		}
	}
	return nil
}

// 确认没有进程/线程运行了，可以直接删除子目录
func (c *CgroupManager) Destory() error {
	cgroupPath := path.Join(constant.CgroupRoot, c.Path)
	if err := os.RemoveAll(cgroupPath); err != nil {
		log.Errorf("destory cgroup %s failed: %v", cgroupPath, err)
	}
	return nil
}
