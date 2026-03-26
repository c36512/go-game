package lobby

import (
	"context"
	"sync"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/protocol/pb"
	"google.golang.org/protobuf/proto"
)

type ClubCacheInfo struct {
	rooms   map[string]*pb.RoomInfo
	session map[int64]*network.ClientSession
	mu      sync.Mutex
	clubID  int32
	msgChan chan *common.ClubRoomEvent
}

func NewClub(clubID int32) *ClubCacheInfo {
	info := &ClubCacheInfo{
		clubID:  clubID,
		rooms:   make(map[string]*pb.RoomInfo),
		session: make(map[int64]*network.ClientSession),
		msgChan: make(chan *common.ClubRoomEvent),
	}
	return info
}

func (c *ClubCacheInfo) loop() {
	for event := range c.msgChan {
		c.OnRoomEvent(event)
	}
}

func (c *ClubCacheInfo) pushEvent(event *common.ClubRoomEvent) {
	c.msgChan <- event
}

func (c *ClubCacheInfo) OnRoomEvent(event *common.ClubRoomEvent) {
	c.mu.Lock()
	defer c.mu.Unlock()

	club := clubMgr.getClubByID(event.ClubID)
	if club == nil {
		return
	}

	var roomInfo *pb.RoomInfo
	switch event.Type {
	case "room_delete":
		delete(c.rooms, event.RoomID)
	case "room_update", "room_create":
		roomInfo = common.LoadRoomFromRedis(context.Background(), event.RoomID)
		c.rooms[event.RoomID] = roomInfo
	}

	not := &pb.ClubRoomInfoNot{
		Type:     event.Type,
		RoomId:   event.RoomID,
		RoomInfo: roomInfo,
	}

	c.Broadcast(uint16(pb.ModuleID_MODULE_LOBBY), uint16(pb.MsgID_CLUB_ROOM_INFO_NOT), not)
}

func (c *ClubCacheInfo) Broadcast(mainCmd uint16, subCmd uint16, msg proto.Message) {
	if len(c.session) == 0 {
		return
	}

	data, err := proto.Marshal(msg)
	if err != nil {
		logger.Errorf("Marshal failed:err=%v", err)
		return
	}

	for _, v := range c.session {
		v.Send(mainCmd, subCmd, data)
	}
}

func (c *ClubCacheInfo) DelSession(userID int32) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.session, int64(userID))
}

func (c *ClubCacheInfo) AddSession(session *network.ClientSession) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.session[session.UserID] = session

	rsp := &pb.GetClubNiuNiuRoomRsp{}
	for _, v := range c.rooms {
		rsp.RoomList = append(rsp.RoomList, v)
	}

	data, _ := proto.Marshal(rsp)
	session.Send(uint16(pb.ModuleID_MODULE_LOBBY), uint16(pb.MsgID_GET_CLUB_NIUNIU_ROOM_RSP), data)

	session.CloseCallback = func() {
		c.DelSession(int32(session.UserID))
	}
}
