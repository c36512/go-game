package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/liangdas/mqantserver/internal/config"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/niuniu_server/network"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/spf13/viper"

	"google.golang.org/grpc"
)

func main() {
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

	network.InitShutdownCtx()

	lis, err := net.Listen("tcp", viper.GetString("server.addr"))
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterGatewayStreamServer(
		grpcServer,
		network.NewLogicServer(viper.GetString("server.name"), viper.GetString("server.addr")),
	)

	network.StartWorkerPool(viper.GetInt("worker.poolSize"), viper.GetInt("worker.queueSize"))

	logger.Infof("Server:%v listen:%v", viper.GetString("server.name"), viper.GetString("server.addr"))
	grpcServer.Serve(lis)
}
