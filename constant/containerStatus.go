package constant

/*
前三个为容器的生命周期状态字符串
InfoLoc 存放容器信息的根目录
InfoLocFormat InfoLoc下面每一个容器自己的目录格式
ConfigName 容器配置文件名
IDLength 容器ID生成时采用的长度
LogFile 容器日志文件名格式
CgroupRoot 容器cgroup根目录
CgroupSubtreeControl 容器cgroup子树控制文件
*/
const (
	RUNNING              = "running"
	STOP                 = "stopped"
	EXIT                 = "exited"
	InfoLoc              = "/var/lib/runK/containers/"
	InfoLocFormat        = InfoLoc + "%s/"
	ConfigName           = "config.json"
	IDLength             = 10
	LogFile              = "%s-json.log"
	CgroupRoot           = "/sys/fs/cgroup"
	CgroupSubtreeControl = "cgroup.subtree_control"
	CgroupControllers    = "cgroup.cgroupControllers"
)
