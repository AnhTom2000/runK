package fs

import (
	"os"
	"path"
	"runK/constant"

	"github.com/pkg/errors"
)

func getCgroupPath(cgroupPath string, autoCreate bool) (string, error) {
	cgroupRoot := constant.CgroupRoot
	// /sys/fs/cgroup/cgroupPath
	absPath := path.Join(cgroupRoot, cgroupPath)
	if !autoCreate {
		return absPath, nil
	}
	_, err := os.Stat(absPath)
	if err != nil && os.IsNotExist(err) {
		err = os.Mkdir(absPath, constant.Perm0755)
		return absPath, err
	}
	// "github.com/pkg/errors" 包装错误，添加更多上下文信息
	return absPath, errors.Wrap(err, "create cgroup path failed")
}

// func checkCgroupControl(controller string) error {
// 	// /sys/fs/cgroup/cgroup.controllers 可以查看cgroup里面添加的控制器信息
// 	CgroupSubtreeControl := path.Join(constant.CgroupRoot, constant.CgroupSubtreeControl)
// 	CgroupControllers := path.Join(constant.CgroupRoot, constant.CgroupControllers)
// 	f, err := os.Open(CgroupSubtreeControl)
// 	if err != nil {
// 		return errors.Wrap(err, "open cgroup.suntree_control failed")
// 	}
// 	defer f.Close()
// 	fc ,err := os.Open(CgroupControllers)
// 	if err != nil {
// 		return errors.Wrap(err, "open cgroup.cgroup.controllers failed")
// 	}
// 	defer fc.Close()
// 	// 读取cgroup.controllers的文件内容
// 	// 文件内容类似：cpu memory cpuset 按空格分割
// 	scanner := bufio.NewScanner(f)
// 	line := scanner.Text()
// 	controllers := strings.Split(line, " ")
// 	for _, ctrl := range controllers {
// 		if ctrl == controller {
// 			return nil
// 		}
// 	}
// 	if err = scanner.Err(); err != nil {
// 		return errors.Wrap(err, "scan cgroup.cgroup.controllers failed")
// 	}
// 	// 如果没有添加对应的控制器，就要往cgroup.cgroup.controllers添加（v1的话是挂载对应的子系统）
// 	if _, err := f.WriteString("+" + controller + "\t"); err != nil {
// 		return errors.Wrap(err, "add controller to cgroup.cgroup.controllers failed")
// 	}
// 	return nil
// }
