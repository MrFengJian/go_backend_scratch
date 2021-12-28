package app_exit

import (
	"backend_scratch/pkg/logging"
	"os"
	"os/signal"
	"syscall"
)

func init() {
	//  用于系统信号的监听
	go func() {
		c := make(chan os.Signal)
		signal.Notify(c, os.Interrupt, os.Kill, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM) // 监听可能的退出信号
		received := <-c                                                                           //接收信号管道中的值
		logging.SugarLogger.Warnf("got exit signal %s", received)
		// 根据信号类型，通知其他模块清理资源
		close(c)
		os.Exit(1)
	}()
}
