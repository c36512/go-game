// Copyright 2014 loolgame Author. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package niuniu

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	roomim "github.com/liangdas/mqantserver/gateway/niuniu/room/im"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"google.golang.org/protobuf/proto"
)

var roomMgr *RoomManager

func init() {
	roomMgr = NewRoomMgr()
}

type RoomManager struct {
	lock    *sync.RWMutex
	rooms   map[string]*NiuNiuRoom
	pkgChan chan *network.SessionPacket
}

func NewRoomMgr() *RoomManager {
	mgr := &RoomManager{
		lock:    new(sync.RWMutex),
		rooms:   map[string]*NiuNiuRoom{},
		pkgChan: make(chan *network.SessionPacket, 1024),
	}
	return mgr
}

func (mgr *RoomManager) Run() {
	go func() {
		for pkt := range mgr.pkgChan {
			switch pb.MsgID(pkt.SubCmd) {
			case pb.MsgID_JOIN_REQ:
				mgr.join(pkt)
			case pb.MsgID_CREATE_ROOM_REQ:
				mgr.create(pkt)
			case pb.MsgID_CARD_DISPATCH_REQ:
				mgr.dispatchCard(pkt)
			}
		}
	}()
}

func (mgr *RoomManager) dispatchCard(pkt *network.SessionPacket) {
	if !viper.GetBool("game.enable_dispatch") {
		pkt.Session.Close()
		return
	}

	var req pb.CardDispatchReq
	e := proto.Unmarshal(pkt.Body, &req)
	if e != nil {
		return
	}

	rsp := &pb.CardDispatchRsp{
		Result: 0,
	}
	for {
		room := mgr.GetRoomByID(req.RoomId)
		if room == nil {
			rsp.Result = 1
			break
		}

		room.dispatchCard = proto.Clone(&req).(*pb.CardDispatchReq)
		break
	}

	data, e := proto.Marshal(rsp)
	pkt.Session.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CARD_DISPATCH_RSP), data)
}

func (mgr *RoomManager) create(pkt *network.SessionPacket) {
	var req pb.CreateRoomReq
	e := proto.Unmarshal(pkt.Body, &req)
	if e != nil {
		return
	}

	logger.Infof("CreateRoomReq:%v", common.ProtoToJson(&req))

	rsp := &pb.CreateRoomRsp{
		Result: 0,
	}

	for {
		roomId := req.RoomId
		if roomId == "" {
			roomId = utils.RandUpperAlphaNum(10)
			if roomId == "" {
				continue
			}
		}

		req.Config.RoomLast = 24 * 60000

		db := common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})
		roomInfo := &model.NiuNiuRoomInfo{
			RoomID:    roomId,
			Name:      req.Name,
			Round:     0,
			Config:    common.ProtoToJson(req.Config),
			CreatedAt: time.Now(),
			Status:    ROOM_STATUS_STOP,
			EndAt:     time.Now().Add(time.Duration(req.Config.RoomLast) * time.Minute),
		}

		err := db.Create(roomInfo).Error
		if err != nil {
			if req.RoomId != "" {
				rsp.Result = 1
				break
			}
			continue
		}

		// 开启语音房时，先去 NewPlatform 创建语音房并写入 Redis 映射。
		if req.Config.EnableVoice {
			err = roomim.SetupRoom(
				context.Background(),
				roomId,
				pkt.Session.GetUserId(),
				req.Config.RoomLast,
			)
			if err != nil {
				// 语音房创建失败时，回滚刚写入的房间记录，避免业务房和语音房状态不一致。
				logger.Errorf("roomim.SetupRoom failed, roomId=%v, uid=%v, err=%v", roomId, pkt.Session.GetUserId(), err)
				_ = db.Delete(roomInfo).Error
				rsp.Result = 2
				break
			}
		}

		room, e := mgr.CreateNiuNiuRoom(roomId, req.Config)
		if e != nil {
			logger.Errorf("CreateNiuNiuRoom Failed, err=%v", e)
			if req.Config.EnableVoice {
				// 牛牛房创建失败时，也要把前面写入的 IM 映射清掉。
				if err := roomim.CleanupRoom(context.Background(), roomId); err != nil {
					logger.Errorf("roomim.CleanupRoom failed, roomId=%v, err=%v", roomId, err)
				}
			}
			rsp.Result = 2
			break
		}

		room.CreateRoomInRedis()
		rsp.RoomId = roomId
		break
	}

	data, e := proto.Marshal(rsp)
	pkt.Session.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CREATE_ROOM_RSP), data)
}

func (mgr *RoomManager) join(pkt *network.SessionPacket) {
	var req pb.JoinReq
	e := proto.Unmarshal(pkt.Body, &req)
	if e != nil {
		return
	}

	rsp := &pb.JoinRsp{}
	room := mgr.GetRoomByID(req.RoomId)
	if room == nil {
		rsp.Result = 2
		body, _ := proto.Marshal(rsp)
		pkt.Session.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_RSP), body)
		return
	}

	room.PutNetMsg(pkt)

	pkt.Session.CloseCallback = func() {
		room.PutOffline(pkt.Session.UserID)
	}
}

func (mgr *RoomManager) GetRoomByID(roomId string) *NiuNiuRoom {
	mgr.lock.RLock()
	if table, ok := mgr.rooms[roomId]; ok {
		mgr.lock.RUnlock()
		return table
	}
	mgr.lock.RUnlock()

	roomInfo := model.NiuNiuRoomInfo{}
	db := common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})
	db = db.Where("RoomID = ?", roomId)
	err := db.Scan(&roomInfo).Error
	if err != nil {
		return nil
	}

	if roomInfo.Status == ROOM_STATUS_DISMISS {
		return nil
	}

	config := &pb.GameConfig{}
	common.JsonToProto([]byte(roomInfo.Config), config)
	if time.Now().After(roomInfo.EndAt) {
		return nil
	}

	room, err := mgr.CreateNiuNiuRoom(roomId, config)
	if err != nil {
		return nil
	}
	expressions, err := common.GetExpressionList(roomInfo.ClubId)
	room.Expressions = expressions
	room.name = roomInfo.Name
	room.round = roomInfo.Round
	room.createTime = roomInfo.CreatedAt

	enterPlayer := make([]*model.BasePlayer, 0)
	json.Unmarshal([]byte(roomInfo.EnterPlayer), &enterPlayer)
	room.enterPlayer = enterPlayer
	room.CreateRoomInRedis()
	return room
}

func (mgr *RoomManager) CreateNiuNiuRoom(roomID string, config *pb.GameConfig) (*NiuNiuRoom, error) {
	mgr.lock.Lock()
	defer mgr.lock.Unlock()
	if _, ok := mgr.rooms[roomID]; ok {
		return nil, errors.New("fail create table")
	}

	//没有找到已创建的空房间,新创建一个
	room := NewNiuNiuRoom(roomID)
	if room == nil {
		return nil, errors.New("fail create table")
	}
	room.config = config
	mgr.rooms[roomID] = room
	room.Start()
	return room, nil
}

func (mgr *RoomManager) dismiss(roomID string) {
	mgr.lock.Lock()
	defer mgr.lock.Unlock()

	delete(mgr.rooms, roomID)
}
