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
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/protocol/pb"
	"go.uber.org/zap/zapcore"
	"google.golang.org/protobuf/proto"
)

type DelayCallInfo struct {
	cb       func()
	deadline time.Time
	tag      string
}

type BaseRoom struct {
	functions   map[string]interface{}
	session     map[int64]*network.ClientSession
	stoped      bool
	MsgChan     chan func()
	NetPktChan  chan *network.SessionPacket
	OfflineChan chan int64
	DelayCalls  []*DelayCallInfo
	roomId      string
	name        string
}

func (r *BaseRoom) Register(id string, f interface{}) {
	if _, ok := r.functions[id]; ok {
		panic(fmt.Sprintf("function id %v: already registered", id))
	}

	r.functions[id] = f
}

func (r *BaseRoom) PutOffline(uid int64) {
	r.OfflineChan <- uid
}

func (r *BaseRoom) PutNetMsg(pkt *network.SessionPacket) {
	if pkt == nil {
		return
	}
	r.NetPktChan <- pkt
}

func (r *BaseRoom) DelDelayCall(tag string) {
	r.DelayCalls = slices.DeleteFunc(r.DelayCalls, func(info *DelayCallInfo) bool {
		return info.tag == tag
	})
}

func (r *BaseRoom) AddDelayCall(tag string, d time.Duration, cb func()) {
	r.DelayCalls = append(r.DelayCalls, &DelayCallInfo{
		cb:       cb,
		deadline: time.Now().Add(d),
		tag:      tag,
	})
	sort.Slice(r.DelayCalls, func(i, j int) bool {
		return r.DelayCalls[i].deadline.After(r.DelayCalls[j].deadline)
	})
}

/*
*
协成安全,任意协成可调用
*/
func (r *BaseRoom) PutFunc(f func()) {
	r.MsgChan <- f
}

func (r *BaseRoom) sendMsgTo(rid int64, subCmd pb.MsgID, msg proto.Message) error {
	body, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	if s, ok := r.session[rid]; ok {
		s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(subCmd), body)
	}

	if logger.Enabled(zapcore.DebugLevel) {
		logger.Debugf("sendMsgToSession %v:RoomId=%v,mainCmd=%v,subCmd=%v,data=%v,bodyLen=%v",
			rid, r.roomId, pb.ModuleID_MODULE_NIUNIU, subCmd, common.ProtoToJson(msg), len(body))
	}

	return nil
}

func (r *BaseRoom) sendMsgToSession(s *network.ClientSession, subCmd pb.MsgID, msg proto.Message) error {
	if s == nil {
		return nil
	}

	body, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(subCmd), body)
	if logger.Enabled(zapcore.DebugLevel) {
		logger.Debugf("sendMsgToSession %v:RoomId=%v,mainCmd=%v,subCmd=%v,data=%v,bodyLen=%v",
			s.GetUserId(), r.roomId, pb.ModuleID_MODULE_NIUNIU, subCmd, common.ProtoToJson(msg), len(body))
	}
	return nil
}

func (r *BaseRoom) sendMsgExcept(rid int64, subCmd pb.MsgID, msg proto.Message) error {
	body, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	for k, s := range r.session {
		if k == rid {
			continue
		}
		s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(subCmd), body)
	}

	if logger.Enabled(zapcore.DebugLevel) {
		logger.Debugf("sendMsgExcept %v:RoomId=%v,mainCmd=%v,subCmd=%v,data=%v,bodyLen=%v",
			rid, r.roomId, pb.ModuleID_MODULE_NIUNIU, subCmd, common.ProtoToJson(msg), len(body))
	}

	return nil
}

func (r *BaseRoom) sendMsgToAll(subCmd pb.MsgID, msg proto.Message) error {
	body, err := proto.Marshal(msg)
	if err != nil {
		return err
	}

	for _, s := range r.session {
		s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(subCmd), body)
	}

	if logger.Enabled(zapcore.DebugLevel) {
		logger.Debugf("sendMsgToAll:RoomId=%v,mainCmd=%v,subCmd=%v,data=%v,bodyLen=%v", r.roomId,
			pb.ModuleID_MODULE_NIUNIU, subCmd, common.ProtoToJson(msg), len(body))
	}

	return nil
}
