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
CPU控制器
控制 cpu 时间分配
*/
type CpuController struct {
}

const (
	PeriodDefault = 10000
	Percent       = 100
)

func (s *CpuController) Name() string {
	return "cpu"
}

func (s *CpuController) Apply(pid int, cgroupPath string) error {
	subsysCgroupPath, err := getCgroupPath(cgroupPath, false)
	if err != nil {
		return errors.Wrapf(err, "get cgroup %s", cgroupPath)
	}
	if err := os.WriteFile(path.Join(subsysCgroupPath, "cgroup.procs"), []byte(strconv.Itoa(pid)), constant.Perm0644); err != nil {
		return fmt.Errorf("set cgroup proc failed %v", err)
	}

	return nil
}

func (s *CpuController) Set(cgroupPath string, res *res.ResourceConfig) error {
	// checkCgroupControl(s.Name())
	subsysCgroupPath, err := getCgroupPath(cgroupPath, true)
	if err != nil {
		return err
	}
	// 设置cpu资源的上限（cgroupv1为cfs_quota_us）
	// cpu.cfs_quota_us 和 cpu.cfs_periods_us 都是设置cpu执行时间，单位为微妙，比如一秒钟，这个进程只能使用200ms，相当于只能使用20%的cpu
	// v2中直接将他们合并了，统一整合到cpu.max ，比如 5000 10000 这样就是限制50%的cpu时间
	if res.CpuCfsQuota > 0 {
		if err = os.WriteFile(path.Join(subsysCgroupPath, "cpu.max"), []byte(fmt.Sprintf("%s %s", strconv.Itoa(PeriodDefault/Percent*res.CpuCfsQuota), PeriodDefault)), constant.Perm0644); err != nil {
			return fmt.Errorf("set cpu.max failed: %w", err)
		}
	}
	// 控制cpu资源的分配（cgroupv1为cpu.shares）
	if res.CpuShare != "" {
		if err = os.WriteFile(path.Join(subsysCgroupPath, "cpu.weight"), []byte(res.CpuShare), constant.Perm0644); err != nil {
			return fmt.Errorf("set cpu.weight failed: %w", err)
		}
	}
	return nil
}
