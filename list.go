package main

import (
	"runK/container"

	"github.com/urfave/cli"
)


var listCommand = cli.Command{
	Name:"ps",
	Usage: "list all the containers",
	Action: func (ctx *cli.Context)  error{
		container.PrintListContainers()		
		return nil
	},
}