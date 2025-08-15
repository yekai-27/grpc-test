package cliapp

import (
	"context"
	"errors"
	"fmt"
	"github.com/the-web3/grpc-test/common"
	"github.com/urfave/cli/v2"
	"os"
)

type Lifecycle interface {
	// Start 启动服务。服务只会完全启动一次，后续启动可能返回错误。
	// 提供 context 用于启动期间的中断。
	// 启动失败后应调用 Stop 进行清理。
	Start(ctx context.Context) error
	// Stop 优雅关闭服务。
	// 提供的 ctx 可用于加速关闭，但节点必须完全停止。
	Stop(ctx context.Context) error
	// Stopped 判断服务是否已被 Stop 停止。
	Stopped() bool
}

type LifecycleAction func(ctx *cli.Context, close context.CancelCauseFunc) (Lifecycle, error)

func LifecycleCmd(fn LifecycleAction) cli.ActionFunc {
	return lifecycleCmd(fn, opio.BlockOnInterruptsContext)
}

type waitSignalFn func(ctx context.Context, signals ...os.Signal)

var interruptErr = errors.New("interrupt signal")

func lifecycleCmd(fn LifecycleAction, blockOnInterrupt waitSignalFn) cli.ActionFunc {
	return func(ctx *cli.Context) error {
		hostCtx := ctx.Context
		appCtx, appCancel := context.WithCancelCause(hostCtx)
		ctx.Context = appCtx
		// 监听中断信号，收到后取消 context
		go func() {
			blockOnInterrupt(appCtx)
			appCancel(interruptErr)
		}()
		appLifecycle, err := fn(ctx, appCancel)
		if err != nil {
			// 返回 setup 阶段的错误和 context 错误
			return errors.Join(
				fmt.Errorf("服务初始化失败: %w", err),
				context.Cause(appCtx),
			)
		}
		if err := appLifecycle.Start(appCtx); err != nil {
			// 返回启动阶段的错误和 context 错误
			return errors.Join(
				fmt.Errorf("服务启动失败: %w", err),
				context.Cause(appCtx),
			)
		}
		// 等待服务关闭（中断或 context 主动关闭）
		<-appCtx.Done()
		// 优雅关闭 context，允许服务在关闭前处理收尾逻辑
		stopCtx, stopCancel := context.WithCancelCause(hostCtx)
		go func() {
			blockOnInterrupt(stopCtx)
			stopCancel(interruptErr)
		}()
		// 执行优雅关闭
		stopErr := appLifecycle.Stop(stopCtx)
		stopCancel(nil)
		if stopErr != nil {
			// 返回关闭阶段的错误和 context 错误
			return errors.Join(
				fmt.Errorf("服务关闭失败: %w", stopErr),
				context.Cause(stopCtx),
			)
		}
		return nil
	}
}
