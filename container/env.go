package container

import (
	log "github.com/sirupsen/logrus"
	"os"
)

const (
	EnvExecPid       = "runK_pid"
	EnvExecCmd       = "runK_cmd"
	EnvExecContainer = "runK_containerName"
)

func setContainerEnv() {
	_ = os.Setenv("PATH", "/bin"+os.Getenv("PATH"))
	log.Infof("Environment PATH %s",os.Getenv("PATH"))
}

func SetExecEnv(pid string,cmdStr string){
	_ = os.Setenv(EnvExecPid,pid)
	_ = os.Setenv(EnvExecCmd,cmdStr)
	log.Infof("Exec Env setup Successfully with Pid: %s command: %s",pid,cmdStr)
}
