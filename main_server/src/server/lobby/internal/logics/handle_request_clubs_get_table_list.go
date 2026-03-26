package logics

import (
	"server/msg"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestClubsGetTableList(args []interface{}) {
	message := args[0].(*msg.ClubSGetTableListReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_request_clubs_get_table_list 收到 message => %v", message)    // 输出收到的消息内容

	response_clubs_get_table_list := &msg.ClubSGetTableListResp{
		NClubId: proto.Int32(17),
		ArrTableInfo: []string{
			`{"sTableName":"MS04NjU=","nSmallBlind":0,"nNowCnt":0,"nTabkeOutOdd":2,"nGameId":175,"nCapacity":6,"nTableIndex":2,
			  "isIPLimit":false,"nSittedList":{},"isAOF":false,"nZhuaTou":0,"isGameing":0,"nPreAnte":2,"nStartAtLeast":2,
			  "isOnlyPlayByIOS":false,"nGoldType":1,"isGPSLimit":false,"sTableId":"565#53A7C12344","nOpentime":1767090008,"nBuyMax":50,
			  "nBigBlind":0,"nIsPerson":0,"nInsureMode":1,"nUseTime":0,"isDPreAnte":true,"nLiveUserID":0,"preAnteOdd":10,"nBuyMin":20,
			  "isForceBlind":false,"nKeepTime":1800,"nClubId":17,"nTableStatus":1}`,
			`{"sTableName":"amF5MDAyLTAxLTIyNTM=","nSmallBlind":2,"nTabkeOutOdd":2,"nGameId":125,"nNowCnt":0,"nCapacity":6,
			  "isIPLimit":false,"nSittedList":{},"nTableIndex":1,"nZhuaTou":8,"isGameing":0,"isGPSLimit":false,"nPreAnte":0,
			  "isOnlyPlayByIOS":false,"nGoldType":1,"isAOF":false,"sTableId":"572#53A7C12343","nOpentime":1767090008,"nStartAtLeast":2,
			  "nBuyMax":800,"nUseTime":0,"nInsureMode":1,"nIsPerson":0,"nBigBlind":4,"nLiveUserID":0,"preAnteOdd":2,"nBuyMin":80,
			  "isForceBlind":true,"nKeepTime":1800,"nClubId":17,"nTableStatus":1}`,
		},
	}

	agent.WriteMsg(response_clubs_get_table_list)    // 给发送者回应一个消息

	log.Debug("My: handle_request_clubs_get_table_list 已响应")
}