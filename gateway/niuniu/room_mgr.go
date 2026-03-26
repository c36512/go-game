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
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/spf13/viper"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm/clause"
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
	mgr.lock.Lock()
	defer mgr.lock.Unlock()

	rsp := &pb.CardDispatchRsp{
		Result: 0,
	}
	for {
		room := mgr.GetRoomByID(req.RoomId, nil)
		if room == nil {
			rsp.Result = 1
			break
		}

		room.dispatchCard = &req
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

	rsp := &pb.CreateRoomRsp{
		Result: 0,
	}
	for {
		mgr.lock.Lock()
		defer mgr.lock.Unlock()

		room := mgr.GetRoomByID(req.RoomId, req.Config)
		if room != nil {
			rsp.Result = 1
			break
		}

		room, e = mgr.CreateNiuNiuRoom(req.RoomId, req.Config)
		if e != nil {
			logger.Errorf("CreateNiuNiuRoom Failed, err=%v", e)
			rsp.Result = 2
			break
		}
		break
	}
	data, e := proto.Marshal(rsp)
	pkt.Session.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CREATE_ROOM_RSP), data)
}

func (mgr *RoomManager) join(pkt *network.SessionPacket) {
	mgr.lock.Lock()
	defer mgr.lock.Unlock()

	var req pb.JoinReq
	e := proto.Unmarshal(pkt.Body, &req)
	if e != nil {
		return
	}

	room := mgr.GetRoomByID(req.RoomId, nil)
	if room == nil {
		return
	}
	room.PutNetMsg(pkt)

	pkt.Session.CloseCallback = func() {
		room.PutOffline(pkt.Session.UserID)
	}
}

func (mgr *RoomManager) GetRoomByID(roomId string, config *pb.GameConfig) *NiuNiuRoom {
	if table, ok := mgr.rooms[roomId]; ok {
		return table
	}

	roomInfo := model.NiuNiuRoomInfo{}
	db := NiuNiuDB.Model(&model.NiuNiuRoomInfo{}).Debug()
	db = db.Where("RoomID = ?", roomId)
	err := db.Scan(&roomInfo).Error
	if err != nil || roomInfo.RoomID != roomId {
		return nil
	}

	enterPlayer := make([]int64, 0)
	json.Unmarshal([]byte(roomInfo.EnterPlayer), &enterPlayer)

	if config == nil {
		config = &pb.GameConfig{}
		jsonToProto([]byte(roomInfo.Config), config)
	}
	room, err := mgr.CreateNiuNiuRoom(roomId, config)
	room.round = roomInfo.Round

	for _, uid := range enterPlayer {
		room.enterPlayer[uid] = struct{}{}
	}
	return room
}

func (mgr *RoomManager) CreateNiuNiuRoom(roomID string, config *pb.GameConfig) (*NiuNiuRoom, error) {
	db := NiuNiuDB.Model(&model.NiuNiuRoomInfo{}).Debug()
	roomInfo := &model.NiuNiuRoomInfo{
		RoomID:    roomID,
		Round:     0,
		Config:    protoToJson(config),
		CreatedAt: time.Now(),
	}

	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "RoomID"}},
		DoNothing: true,
	}).Create(roomInfo).Error
	if err != nil {
		return nil, err
	}

	//没有找到已创建的空房间,新创建一个
	room := NewNiuNiuRoom(roomID)
	room.config = config
	mgr.rooms[roomID] = room
	if room == nil {
		return nil, fmt.Errorf("fail create table")
	}
	room.Start()
	return room, nil
}
