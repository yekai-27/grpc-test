package main

import (
	"context"
	"github.com/the-web3/grpc-test/services/rest"

	"github.com/ethereum/go-ethereum/log"
	"github.com/urfave/cli/v2"

	"github.com/the-web3/grpc-test/common/cliapp"
	"github.com/the-web3/grpc-test/common/opio"
	"github.com/the-web3/grpc-test/config"
	"github.com/the-web3/grpc-test/database"
	flags2 "github.com/the-web3/grpc-test/flags"
	"github.com/the-web3/grpc-test/services/grpc"
	"github.com/the-web3/grpc-test/tasker"
)

func NewCli() *cli.App {
	flags := flags2.Flags
	return &cli.App{
		Version:              "1.0.0",
		Description:          "An market services with rpc",
		EnableBashCompletion: true,
		Commands: []*cli.Command{
			{
				Name: "task",
				Flags: flags,
				Description: "Run market services task",
				Action:      cliapp.LifecycleCmd(runTask),
			},
		}
	}
}

func runTask(ctx *cli.Context, causeFunc context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	log.Info("运行市场价格任务服务")
	cfg := config.NewConfig(ctx)
	db, err := database.NewDB(ctx.Context, cfg.MasterDB)
	if err != nil {
		log.Error("数据库连接失败", "err", err)
		return nil, err
	}
	return tasker.NewMarketPriceTasker(context.Background(), db, &cfg, shutdown)
}
