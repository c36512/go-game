package network

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var (
	ShutdownCtx    context.Context
	shutdownCancel context.CancelFunc
	shutdownOnce   sync.Once
)

func InitShutdownCtx() {
	ShutdownCtx, shutdownCancel = context.WithCancel(context.Background())
}

func TriggerShutdown() {
	if shutdownCancel != nil {
		shutdownCancel()
	}
}

// WaitShutdown 监听系统信号并触发全局关闭
func WaitShutdown(httpSrv *http.Server) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)

	<-ch
	shutdownOnce.Do(func() {
		println("[INFO] Received shutdown signal")
		TriggerShutdown()

		GracefulShutdown(httpSrv)
	})
}

// GracefulShutdown 执行模块关闭
func GracefulShutdown(httpSrv *http.Server) {
	// 1. 关闭 HTTP Server
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if httpSrv != nil {
		if err := httpSrv.Shutdown(ctx); err != nil {
			println("[WARN] HTTP server shutdown error:", err.Error())
		} else {
			println("[INFO] HTTP server shutdown gracefully")
		}
	}
	/*
		// 2. 关闭所有 Session
		for _, s := range SessionMgr.All() {
			s.Close()
		}
	*/

	// 3. 关闭 worker pool
	close(workerChan)

	println("[INFO] Server shutdown complete")
}
