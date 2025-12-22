package constant

// 常见的文件/目录权限值（八进制）
const (
	Perm0777 = 0777 // 全权限
	Perm0755 = 0755 // 所有者读写执行，所属组和其他用户只读+执行
	Perm0644 = 0644 // 所有者读写，所属组和其他用户只读
	Perm0622 = 0622 // 所有者只写，所有组合其他用户只写
)

// 容器挂载的目录
const (
	ROOT       = "root"
	PIVOT_ROOT = ".pivot_root" // 和pivot root操作相关，用来指定挂载或切换时的目录名
)

const (
	ROOTDIR   = "/"                    // 根目录
	MOUNTINFO = "/proc/self/mountinfo" // 指向当前进程的挂载信息文件
	EXECSELF  = "/proc/self/exe"       // 指向当前进程的可执行文件
)
