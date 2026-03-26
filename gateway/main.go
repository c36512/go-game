package main

import (
	"flag"
	"fmt"
	"net/http"
	"runtime"
	"slices"

	"github.com/liangdas/mqantserver/gateway/lobby"
	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/gateway/niuniu"
	"github.com/liangdas/mqantserver/gateway/router"
	"github.com/liangdas/mqantserver/gateway/webapi"
	"github.com/liangdas/mqantserver/internal/config"
	"github.com/liangdas/mqantserver/internal/logger"

	"github.com/spf13/viper"

	_ "net/http/pprof"
)

func hasModule(module string) bool {
	return slices.Contains(viper.GetStringSlice("modules"), module)
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	var configPath string
	flag.StringVar(&configPath, "c", "", "配置文件路径")
	flag.Parse()
	config.InitConfig(configPath)

	logger.Init()
	defer logger.Sync()

	pprofPort := viper.GetInt("pprof.port")
	if pprofPort > 0 {
		go func() {
			address := fmt.Sprintf("0.0.0.0:%v", pprofPort)
			http.ListenAndServe(address, nil)
		}()
	}

	logger.Infof("Config loaded:%v", configPath)

	network.InitShutdownCtx()
	network.StartWorkerPool(viper.GetInt("worker.poolSize"), viper.GetInt("worker.queueSize"))
	// Heartbeat
	heartbeatInterval := viper.GetInt64("heartbeat.interval")
	heartbeatTimeout := viper.GetInt64("heartbeat.timeout")
	network.StartHeartbeatCheck(heartbeatInterval, heartbeatTimeout)
	network.RegisterDispatcher(router.Dispatch)

	if hasModule("niuniu") {
		niuniu.OnInit()
	}

	if hasModule("webapi") {
		webapi.StartWeb()
	}

	if hasModule("lobby") {
		lobby.OnInit()
	}

	// HTTP Server
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", network.ServeWS)

	addr := viper.GetString("server.host")
	port := viper.GetInt("server.port")
	httpSrv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", addr, port),
		Handler: mux,
	}

	// 启动信号监听，优雅退出
	go network.WaitShutdown(httpSrv)

	// 启动 HTTP Server
	logger.Infof("HTTP server starting on %v:%v", addr, port)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Errorf("HTTP server error:%v", err.Error())
	}
}
