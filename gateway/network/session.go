package network

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/spf13/viper"
)

type SessionPacket struct {
	*handler.NetPacket
	Session *ClientSession
}

type ClientSession struct {
	Conn          *websocket.Conn
	SendChan      chan *handler.NetPacket
	RecvChan      chan *handler.NetPacket
	Done          chan struct{}
	UserID        int64
	Token         string
	LastPing      int64
	Limiter       *RateLimiter
	Closed        int32
	CloseCallback func()
	KV            sync.Map
	Mtx           sync.Mutex
}

func NewSession(conn *websocket.Conn) *ClientSession {
	return &ClientSession{
		Conn:     conn,
		SendChan: make(chan *handler.NetPacket, 32),
		RecvChan: make(chan *handler.NetPacket, 32),
		Done:     make(chan struct{}),
		LastPing: time.Now().Unix(),
		Limiter:  NewRateLimiter(viper.GetInt("rate_limit.rate"), viper.GetInt("rate_limit.burst")),
	}
}

func (s *ClientSession) GetInterface(key string) interface{} {
	v, ok := s.KV.Load(key)
	if !ok {
		return ""
	}
	return v
}

func (s *ClientSession) SetInterface(key string, val interface{}) {
	s.KV.Store(key, val)
}

func (s *ClientSession) GetUserIdInt64() int64 {
	return s.UserID
}

func (s *ClientSession) GetUserId() string {
	return strconv.Itoa(int(s.UserID))
}

func (s *ClientSession) Send(mainCmd, subCmd uint16, body []byte) {
	s.Mtx.Lock()
	defer s.Mtx.Unlock()

	if atomic.LoadInt32(&s.Closed) == 1 {
		return
	}

	select {
	case <-s.Done:
		return
	case s.SendChan <- &handler.NetPacket{
		MainCmd: mainCmd,
		SubCmd:  subCmd,
		Body:    body,
	}:
	}
}

func (s *ClientSession) Close() {
	s.Mtx.Lock()
	defer s.Mtx.Unlock()

	if atomic.CompareAndSwapInt32(&s.Closed, 0, 1) {
		logger.Infof("Close:UserID=%v,RemotAddr=%v", s.UserID, s.Conn.RemoteAddr())
		if s.UserID != 0 {
			userSessions.Delete(s.UserID)
			UnbindUser(s.UserID)
		}
		if s.CloseCallback != nil {
			s.CloseCallback()
		}
		close(s.Done)
		close(s.SendChan)
		_ = s.Conn.Close()
		SessionMgr.Remove(s)
	}
}

func (s *ClientSession) CloseNoCallback() {
	s.CloseCallback = nil
	s.Close()
}

func (s *ClientSession) AllowRequest() bool {
	if s.Limiter == nil {
		return true
	}
	return s.Limiter.Allow()
}
