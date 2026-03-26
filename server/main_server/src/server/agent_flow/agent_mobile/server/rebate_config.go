package server

import (
	global2 "server/agent_flow/agent_mobile/global"
	"server/agent_flow/model"
	"server/msg"

	"github.com/name5566/leaf/gate"
	"google.golang.org/protobuf/proto"
)

// GetRebateConfigByUser 获取佣金配置信息请求
func GetRebateConfigByUser(args []interface{}) {
	message := args[0].(*msg.RebateLevelReq) // 收到的消息
	agent := args[1].(gate.Agent)            // 消息的发送者
	userId := message.UserId
	//查询当前用户是否使用默认配置
	agentData := model.Agent{}
	err := global2.DB.Model(&model.Agent{}).Where("user_id = ?", userId).Find(&agentData).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10016),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	//	如果不使用，返回当前用户返佣信息
	if agentData.RebateIsDefault == model.RebateDefaultNo {
		rebateLevelList := []*msg.RebateLevelData{}
		for _, v := range agentData.RebateConfig {
			rebateLevelList = append(rebateLevelList, &msg.RebateLevelData{
				Level:          &v.Level,
				CommissionRate: &v.CommissionRate,
			})
		}
		agent.WriteMsg(&msg.RebateLevelResp{
			List:         rebateLevelList,
			RebateMethod: &agentData.RebateMethod,
		})
		return
	}
	//	查询默认配置信息
	agentLevelConfigData := model.AgentLevelConfigGlobal{}
	err = global2.DB.Model(&model.AgentLevelConfigGlobal{}).Where("id = ?", agentData.LevelID).Find(&agentLevelConfigData).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10017),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	rebateLevelList := []*msg.RebateLevelData{}
	for _, v := range agentLevelConfigData.RebateConfig {
		rebateLevelList = append(rebateLevelList, &msg.RebateLevelData{
			Level:          &v.Level,
			CommissionRate: &v.CommissionRate,
		})
	}
	agent.WriteMsg(&msg.RebateLevelResp{
		List:         rebateLevelList,
		RebateMethod: &agentData.RebateMethod,
	})
	return
}
