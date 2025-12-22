package main

import (
	"fmt"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli"
	"os/exec"
	"runK/utils"
)

// 将容器打包成镜像导出
var exportCommand = cli.Command{
	Name:  "export",
	Usage: "export container to image, e.g. runK export 1234567890 myiamge",
	Action: func(ctx *cli.Context) error { // 回调函数，会自动调用
		if len(ctx.Args()) < 2 {
			return fmt.Errorf("missing containerName and image name")
		}
		containerId := ctx.Args().Get(0)
		imageName := ctx.Args().Get(1)

		return exportContainer(containerId, imageName)
	},
}

// 这行调用外部命令：相当于在命令行运行 tar -czf <imageTar> -C <mntPath> .，将 mntPath 目录打包并 gzip 成 imageTar 文件。
func exportContainer(containerId, imageName string) error {
	mntPath := utils.GetMerged(containerId)
	imageTar := utils.GetImage(imageName)
	exists, err := utils.PathExists(imageTar)
	if err != nil {
		return errors.WithMessagef(err, "check is iamge [%s%s] exist failed", imageName, imageTar)
	}
	if exists {
		return errors.Errorf("Image %s Already Exists", imageName)
	}

	log.Infof("export Container imageTar:%s", imageTar)
	if out, err := exec.Command("tar", "-czf", imageTar, "-C", mntPath, ".").CombinedOutput(); err != nil {
		log.Errorf("tar folder %s error %v, output: %s", mntPath, err, string(out))
	}
	return nil
}
