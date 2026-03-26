package msg

func agentMobile() {
	Processor.Register(&AgentInfoReq{}, 1000, 101)       // 代理信息请求
	Processor.Register(&AgentInfoResp{}, 1000, 102)      // 代理信息返回
	Processor.Register(&AgentLevelListReq{}, 1000, 103)  // 代理等级请求
	Processor.Register(&AgentLevelListResp{}, 1000, 104) // 代理等级信息返回
	Processor.Register(&RebateLevelReq{}, 1000, 105)     // 返佣等级请求
	Processor.Register(&RebateLevelResp{}, 1000, 106)    // 返佣等级信息返回
	Processor.Register(&AgentStatsReq{}, 1000, 107)      // 代理统计列表请求
	Processor.Register(&AgentStatsResp{}, 1000, 108)     // 代理统计列表返回
}
