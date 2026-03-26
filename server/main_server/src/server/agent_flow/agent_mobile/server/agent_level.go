package server

import (
	"fmt"
	global2 "server/agent_flow/agent_mobile/global"
	agent2 "server/agent_flow/model"
	"server/msg"

	"github.com/name5566/leaf/gate"
	"google.golang.org/protobuf/proto"
)

// AgentLevelList 获取代理信息的请求
func AgentLevelList(args []interface{}) {
	message := args[0].(*msg.AgentLevelListReq) // 收到的消息
	fmt.Println(message)
	agent := args[1].(gate.Agent) // 消息的发送者
	list := []*agent2.AgentLevelConfigGlobal{}
	err := global2.DB.Model(&agent2.AgentLevelConfigGlobal{}).Where("type !=0 and level != 0").Order("type asc,level asc").Find(&list).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10012),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	rspDataList := []*msg.AgentLevel{}
	for _, v := range list {
		rspDataList = append(rspDataList, &msg.AgentLevel{
			Id:        proto.Int64(v.ID),
			Type:      proto.Int32(v.Type),
			Level:     proto.Int32(v.Level),
			LevelName: proto.String(v.LevelName),
		})
	}
	agent.WriteMsg(&msg.AgentLevelListResp{
		List: rspDataList,
	})
	return
}
