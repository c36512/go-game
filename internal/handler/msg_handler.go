package handler

import (
	"reflect"
	"time"

	"github.com/liangdas/mqantserver/utils"
	"google.golang.org/protobuf/proto"
)

func key(m, s uint16) uint32 {
	return uint32(m)<<16 | uint32(s)
}

type Session interface {
	GetSessionIndentify() string
	Send(uint16, uint16, []byte)
	Close()
	GetInterface(string) interface{}
	SetInterface(string, interface{})
}

type Packet interface {
	GetMainCmd() uint16
	GetSubCmd() uint16
	GetBody() []byte
}

type SessionPacket struct {
	Session   Session
	MainCmd   uint16
	SubCmd    uint16
	Body      []byte
	Timestamp time.Time
}

type SessionMsg struct {
	Session   Session
	Msg       proto.Message
	Timestamp time.Time
}

type MsgHandler func(Session, proto.Message)

type MsgHandlerInfo struct {
	handler MsgHandler
	msgType reflect.Type
}

type MsgHandlerMgr struct {
	needLoginCmdKey map[uint32]struct{}
	handlers        map[uint32]*MsgHandlerInfo
}

func NewMsgHandlerMgr() *MsgHandlerMgr {
	return &MsgHandlerMgr{
		needLoginCmdKey: make(map[uint32]struct{}),
		handlers:        make(map[uint32]*MsgHandlerInfo),
	}
}

func (mgr *MsgHandlerMgr) Register(m, s uint16, msg proto.Message, h MsgHandler) {
	tp := reflect.TypeOf(msg).Elem()
	utils.NPool.Register(tp.Name(), func() any {
		return reflect.New(tp).Interface()
	})
	mgr.handlers[key(m, s)] = &MsgHandlerInfo{
		handler: h,
		msgType: tp,
	}
}

func (mgr *MsgHandlerMgr) RegisterNeedLoginCmd(mainCmd, subCmd uint16) {
	mgr.needLoginCmdKey[key(mainCmd, subCmd)] = struct{}{}
}

// 如果消息处理程序不存在，那么返回false
func (mgr *MsgHandlerMgr) Dispatch(sess Session, pkt Packet) bool {
	if h, ok := mgr.handlers[key(pkt.GetMainCmd(), pkt.GetSubCmd())]; ok {
		v := utils.NPool.Get(h.msgType.Name())
		msg := v.(proto.Message)
		proto.Unmarshal(pkt.GetBody(), msg.(proto.Message))
		h.handler(sess, msg.(proto.Message))
		return true
	}

	return false
}

func (mgr *MsgHandlerMgr) RequireLogin(s Session, mainCmd uint16, subCmd uint16) bool {
	if _, ok := mgr.needLoginCmdKey[key(mainCmd, subCmd)]; !ok {
		return true
	}

	return s.GetSessionIndentify() == ""
}
