package network

import (
	"io"
	"sync"
	"time"

	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/redis"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/spf13/viper"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

var LogicServerInstance *LogicServer

type LogicServer struct {
	pb.UnimplementedGatewayStreamServer
	mu                      sync.Mutex
	clientSessions          map[int64]*ClientSession
	serverSessions          map[string]*ServerSession
	rdb                     *redis.RedisClient
	addr                    string
	name                    string //服务的名字，全局唯一
	cap                     int32
	BackendServerMsgHandler *handler.MsgHandlerMgr
}

func NewLogicServer(name, addr string) *LogicServer {
	rds, err := redis.NewRedisClient(&redis.Config{
		Host:     viper.GetString("redis.host"),
		Port:     viper.GetString("redis.port"),
		Password: viper.GetString("redis.password"),
		Db:       viper.GetInt("redis.db"),
	})

	if err != nil {
		logger.Errorf("Connect To Redis Failed, err=%v", err)
		return nil
	}

	logger.Infof("Connect To Redis Success, addr=%v:%v", viper.GetString("redis.host"), viper.GetString("redis.port"))
	s := &LogicServer{
		name:           name,
		addr:           addr,
		clientSessions: make(map[int64]*ClientSession),
		serverSessions: make(map[string]*ServerSession),
		rdb:            rds,
	}
	s.BackendServerMsgHandler = handler.NewMsgHandlerMgr()
	s.Start()
	LogicServerInstance = s
	return s
}

func (s *LogicServer) Start() {
	ticker := time.NewTicker(time.Second * 60)
	go func() {
		for {
			select {
			case <-ticker.C:

			}
		}
	}()
}

func (s *LogicServer) SendInfo(stream pb.GatewayStream_ConnectServer) error {
	data, _ := proto.Marshal(&pb.NotifyServerInfo{
		Name: s.name,
		Num:  int32(len(s.clientSessions)),
		Cap:  s.cap,
	})

	return stream.Send(&pb.Packet{
		MainCmd: int32(pb.ModuleID_MODULE_NIUNIU),
		SubCmd:  int32(pb.ServerMsgID_NOTIFY_SERVER_INFO),
		Payload: data,
	})
}

func (s *LogicServer) Connect(stream pb.GatewayStream_ConnectServer) error {
	err := s.SendInfo(stream)
	if err != nil {
		return err
	}

	for {
		pkt, err := stream.Recv()
		if err != nil {
			if err == io.EOF || status.Code(err) == codes.Canceled {
				return nil
			}
			return err
		}

		if pkt.Uid == 0 {
			if pkt.MainCmd == int32(pb.ModuleID_MODULE_NIUNIU) && pkt.SubCmd == int32(pb.ServerMsgID_NOTIFY_SERVER_INFO) {
			}
		} else {
			uid := pkt.Uid
			s.mu.Lock()
			sess, ok := s.clientSessions[uid]
			if !ok {
				sess = NewUserSession(uid, nil)
				s.clientSessions[uid] = sess
			}
			s.mu.Unlock()
			workerChan <- func() {
				Dispatch(sess, pkt)
			}
		}
	}
}
