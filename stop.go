package main

import (
	"runK/container"

	"github.com/urfave/cli"
)

var stopCommand = cli.Command{
	Name:  "stop",
	Usage: "stop a container, e.g. runk stop",
	Flags: []cli.Flag{
		cli.StringFlag{
			Name:  "name",
			Usage: `Specify a container to stop`,
		},
	},
	Action: func(ctx *cli.Context) error {
		containerName := ctx.String("name")
		container.StopContainer(containerName)
		return nil
	},
}
