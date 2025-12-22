package main

// 项目入口
import (
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli"
)

const usage = `runK is a simple container runtime implementation`

func main() {
	app := cli.NewApp()
	app.Name = "runK"
	app.Usage = usage

	app.Commands = []cli.Command{
		initCommand,
		runCommand,
		judgeCommand,
		exportCommand,
		listCommand,
		logsCommand,
		execCommand,
		stopCommand,
		removeCommand,
	}

	app.Before = func(context *cli.Context) error {
		log.SetFormatter(&log.JSONFormatter{})
		log.SetOutput(os.Stdout)
		return nil
	}
	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
