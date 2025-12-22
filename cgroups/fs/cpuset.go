package fs

import (
	"fmt"
	"os"
	"path"
	"runK/cgroups/res"
	"runK/constant"
	"strconv"

	"github.com/pkg/errors"
)

/*
	cpuset控制器
	限制容器可以使用的 cpu 核心

*/

type CpusetController struct {
}

func (s *CpusetController) Name() string {
	return "cpuset"
}

func (s *CpusetController) Apply(pid int, cgroupPath string) error {
	subsysCgroupPath, err := getCgroupPath(cgroupPath, false)
	if err != nil {
		return errors.Wrapf(err, "get cgroup %s", cgroupPath)
	}
	if err := os.WriteFile(path.Join(subsysCgroupPath, "cgroup.procs"), []byte(strconv.Itoa(pid)), constant.Perm0644); err != nil {
		return fmt.Errorf("set cgroup proc failed %v", err)
	}

	return nil
}

func (s *CpusetController) Set(cgroupPath string, res *res.ResourceConfig) error {
	subsysCgroupPath, err := getCgroupPath(cgroupPath, true)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path.Join(subsysCgroupPath, "cpuset.cpus"), []byte(res.CpuSet), constant.Perm0644); err != nil {
		return fmt.Errorf("set cpuset.cpus failed: %v", err)
	}
	return nil
}
