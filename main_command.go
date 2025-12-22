package main

// 包含了所有的command
import (
	"encoding/json"
	"fmt"
	"os"
	"runK/cgroups/res"
	"runK/container"
	"runK/judge"

	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli"
)

var judgeCommand = cli.Command{
	Name:  "judge",
	Usage: `Run judge on submitted code`,
	Flags: []cli.Flag{
		cli.StringFlag{Name: "lang,l", Usage: "Language: c, cpp, java, go, python"},
		cli.StringFlag{Name: "code,c", Usage: "Path to source code file"},
		cli.StringFlag{Name: "testdata,t", Usage: "Path to test data JSON file"},
		cli.IntFlag{Name: "time", Value: 2, Usage: "Time limit per case (seconds)"},
		cli.StringFlag{Name: "mem", Value: "64m", Usage: "Memory limit"},
		cli.StringFlag{Name: "image,i", Usage: "OJ-Container image"},
	},
	Action: func(ctx *cli.Context) error {
		language := ctx.String("lang")
		codePath := ctx.String("code")
		testcodePath := ctx.String("testdata")
		time := ctx.Int("time")
		memoryLimit := ctx.String("mem")
		image := ctx.String("image")
		containerId := container.GenerateContainerID()
		if language == "" || codePath == "" || testcodePath == "" {
			return fmt.Errorf("required: --lang, --code, --testdata")
		}

		codeBytes, err := os.ReadFile(codePath)
		if err != nil {
			log.Errorf("read code file failed: %v", err)
			return err
		}
		sourceCode := string(codeBytes)

		testBytes, err := os.ReadFile(testcodePath)
		if err != nil {
			log.Errorf("read test case file failed: %v", err)
			return err
		}
		var testCases []judge.TestCase
		json.Unmarshal(testBytes, &testCases)
		fmt.Println("testCase: ", testCases)

		cfg := &judge.JudgeConfig{
			Language:    language,
			SourceCode:  sourceCode,
			TestCases:   testCases,
			TimeLimit:   time,
			MemoryLimit: memoryLimit,
			ImageName:   image,
			ContainerID: containerId,
		}
		result := judge.Judge(cfg)

		log.Info("\n===== Judge Result =====")
		log.Infof("Status:  %s\n", result.Status)
		log.Infof("Passed:  %d/%d\n", result.PassedCases, result.TotalCases)
		log.Infof("Message: %s\n", result.Message)
		return nil
	},
}

var runCommand = cli.Command{
	Name: "run",
	Usage: `Create a container with namespace and cgroups limit
	 runK run -it [command]`,
	Flags: []cli.Flag{
		cli.BoolFlag{Name: "it", Usage: "enable tty"},                           // 把-i 和 -t合并成了一个
		cli.BoolFlag{Name: "d", Usage: "detach container"},                      // 后台运行容器
		cli.StringFlag{Name: "mem", Usage: "memory limit,e.g.: -mem 100m"},      // -- mem 限制进程内存使用率
		cli.IntFlag{Name: "cpu", Usage: "cpu quota,e.g.: -cpu 100"},             // --cpu 限制进程cpu使用率
		cli.StringFlag{Name: "cpuset", Usage: "cpuset limit,e.g.: -cpuset 2,4"}, // -- cpuset 限制进程使用的cpu核心数
		cli.StringFlag{Name: "v", Usage: "volume,e.g.: -v /etc/conf:/etc/conf"}, // -v 挂载卷
		cli.StringFlag{Name: "name,n", Usage: "container name"},                 // 获取容器名称
		cli.StringFlag{Name: "image,i", Usage: "container image"},               // 容器镜像
		cli.StringSliceFlag{Name: "e", Usage: "set environment, e.g. -e -name=runK"},
		cli.StringSliceFlag{
			Name:  "p",
			Usage: "port mapping,e.g. -p 8080:80 -p 30336:3306",
		},
	},
	/*
		Run是真正执行函数
		1. 判断参数是否包含command
		2. 获取用户指定的command
		3. 调用run function
	*/
	Action: func(ctx *cli.Context) error {
		if len(ctx.Args()) < 1 {
			return fmt.Errorf("missing container command")
		}
		var cmdArray []string
		for _, arg := range ctx.Args() {
			cmdArray = append(cmdArray, arg)
		}
		resConf := &res.ResourceConfig{
			MemoryLimit: ctx.String("mem"),
			CpuSet:      ctx.String("cpuset"),
			CpuCfsQuota: ctx.Int("cpu"),
		}
		imageName := ctx.String("image")
		tty := ctx.Bool("tty")
		detach := ctx.Bool("d")
		containerName := ctx.String("name")
		envSlice := ctx.StringSlice("e")
		volume := ctx.String("v")
		portMapping := ctx.StringSlice("p")

		if tty && detach {
			return fmt.Errorf("it and d paramter can not both provided")
		}
		if !detach {
			tty = true
		}
		log.Infof("createTTY %v", tty)
		Run(tty, cmdArray, envSlice, resConf, volume, containerName, imageName, portMapping)
		return nil
	},
}

var initCommand = cli.Command{
	Name:  "init",
	Usage: `Init container process run user's process in container. Do not call it outside`,
	Action: func(context *cli.Context) error {
		log.Infof("init come on")
		err := container.RunContainerInitProcess()
		return err
	},
}

var execCommand = cli.Command{
	Name:  "exec",
	Usage: "exec a command into container",
	Flags: []cli.Flag{
		cli.StringFlag{Name: "name,n", Usage: "exec container Name"},
	},
	Action: func(ctx *cli.Context) error {
		if os.Getenv(container.EnvExecPid) != "" {
			log.Infof("pid callback pid %v", os.Getgid())
			return nil
		}
		containerName := ctx.String("name")
		commandArray := ctx.Args()
		ExecContainer(containerName, commandArray)
		return nil
	},
}
