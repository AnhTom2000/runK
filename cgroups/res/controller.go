package res


type Controller interface {

	// 控制器名称
	Name() string

	// 设置资源限制
	Set(cgroupPath string, res *ResourceConfig) error

	//
	Apply(pid int, cgroupPath string) error
}
