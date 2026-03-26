package network

import (
	"strconv"
	"sync"
)

type ClientSession struct {
	uid           int64
	serverSession *ServerSession
	once          sync.Once
	CloseCallback func()
	KV            sync.Map
}

func NewUserSession(uid int64, sess *ServerSession) *ClientSession {
	c := &ClientSession{
		uid:           uid,
		serverSession: sess,
	}
	return c
}

func (c *ClientSession) GetSessionIndentify() string {
	return strconv.Itoa(int(c.uid))
}

func (c *ClientSession) Send(mainCmd uint16, subCmd uint16, body []byte) {
	c.serverSession.SendToUser(c.uid, mainCmd, subCmd, body)
}

func (c *ClientSession) Close() {
	c.CloseCallback()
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
	return s.uid
}

func (s *ClientSession) GetUserId() string {
	return strconv.Itoa(int(s.uid))
}

func (s *ClientSession) CloseNoCallback() {
	s.CloseCallback = nil
	s.Close()
}
