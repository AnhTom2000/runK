package fs

import "runK/cgroups/res"

var ControllerIns = []res.Controller{
	&CpusetController{},
	&MemoryController{},
	&CpuController{},
}
