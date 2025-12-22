package main

import (
	"runK/container"

	"github.com/urfave/cli"
)

var removeCommand = cli.Command{
	Name:  "remove",
	Usage: "remove a container",
	Flags: []cli.Flag{
		cli.BoolFlag{
			Name:  "f",
			Usage: "force delete running container",
		},
		cli.StringFlag{
			Name:  "name",
			Usage: "specify a container to remove",
		},
	},
	Action: func(ctx *cli.Context) error {
		force := ctx.Bool("f")
		containerName := ctx.String("name")
		container.RemoveContainer(containerName, force)
		return nil
	},
}
