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
memroy控制器
限制内存使用量，统计内存消耗
*/
type MemoryController struct {
}

func (s *MemoryController) Name() string {
	return "memory"
}

func (s *MemoryController) Set(cgroupPath string, res *res.ResourceConfig) error {
	subsysCgroupPath, err := getCgroupPath(cgroupPath, true)
	if err != nil {
		return fmt.Errorf("set memory failed: %w", err)
	}
	// 限制内存上限（cgroupv1为memory.limit_in_bytes）
	if res.MemoryLimit != "" {
		if err = os.WriteFile(path.Join(subsysCgroupPath, "memory.max"), []byte(res.MemoryLimit), constant.Perm0644); err != nil {
			return fmt.Errorf("set memory.max failed: %w", err)
		}
	}
	return nil
}

func (s *MemoryController) Apply(pid int, cgroupPath string) error {
	subsysCgroupPath, err := getCgroupPath(cgroupPath, false)
	if err != nil {
		return errors.Wrapf(err, "get cgroup %s", cgroupPath)
	}
	if err := os.WriteFile(path.Join(subsysCgroupPath, "cgroup.procs"), []byte(strconv.Itoa(pid)), constant.Perm0644); err != nil {
		return fmt.Errorf("set cgroup proc failed %v", err)
	}

	return nil
}
