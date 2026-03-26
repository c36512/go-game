package logics

import (
	"encoding/json"
	"server/lobby/components"
	"server/lobby/managers"
	"server/msg"
	"strconv"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestClubsGetTableList(args []interface{}) {
	message := args[0].(*msg.ClubSGetTableListReq)
	agent := args[1].(gate.Agent)

	userSession, ok := agent.UserData().(*UserSession)
	if !ok || userSession == nil {
		log.Error("My: HandleRequestClubsGetTableList user session is nil")
		return
	}

	userInfo := ecs.NewMap[components.EcsComponentUserInfo](userSession.MyEcsWorldUser).Get(userSession.MyEntityUser)
	if userInfo == nil {
		log.Error("My: HandleRequestClubsGetTableList user info component is nil")
		return
	}

	userId, err := strconv.Atoi(userInfo.UserId)
	if err != nil || userId <= 0 {
		log.Error("My: HandleRequestClubsGetTableList invalid user id=%s err=%v", userInfo.UserId, err)
		return
	}

	nClubId := int(message.GetNClubId())
	nGameId := int(message.GetNGameId())
	nCnt := int(message.GetNCnt())
	nTableIndex := int(message.GetNTableIndex())
	sScreen := message.GetSScreen()
	if nCnt <= 0 {
		nCnt = 10
	}
	if nTableIndex < 0 {
		nTableIndex = 0
	}

	log.Debug("My: HandleRequestClubsGetTableList req clubId=%d userId=%d cnt=%d tableIndex=%d gameId=%d screen=%s",
		nClubId, userId, nCnt, nTableIndex, nGameId, sScreen)

	// nClubId=0 代表大厅，转换为用户分组 id
	if nClubId == 0 {
		nClubId = userInfo.GroupId
		log.Debug("My: HandleRequestClubsGetTableList 请求大厅牌桌，转换 clubId=%d", nClubId)
	}

	// 俱乐部不存在时与 cservice 保持一致：直接返回
	clubScene, sceneErr := managers.GetClubSceneData(nClubId)
	if sceneErr != nil || clubScene == nil {
		log.Error("My: HandleRequestClubsGetTableList 俱乐部不存在 clubId=%d err=%v", nClubId, sceneErr)
		return
	}

	arrTableInfo, _, listErr := managers.GetClubGameTableList(nClubId, nTableIndex, nCnt, nGameId, sScreen, userId)
	if listErr != nil {
		log.Error("My: HandleRequestClubsGetTableList get list failed clubId=%d err=%v", nClubId, listErr)
	}

	// 与 cservice 对齐：单次最多回 5 条，并清空 nSittedList 避免包过大
	sendBatch := make([]string, 0, 5)
	for idx, tableInfoJSON := range arrTableInfo {
		normalized := tableInfoJSON
		var tableInfo map[string]interface{}
		if unmarshalErr := json.Unmarshal([]byte(tableInfoJSON), &tableInfo); unmarshalErr == nil {
			tableInfo["nSittedList"] = make([]int, 0)
			if data, marshalErr := json.Marshal(tableInfo); marshalErr == nil {
				normalized = string(data)
			}
		}

		sendBatch = append(sendBatch, normalized)
		if len(sendBatch) >= 5 || idx == len(arrTableInfo)-1 {
			agent.WriteMsg(&msg.ClubSGetTableListResp{
				NClubId:      proto.Int32(int32(nClubId)),
				ArrTableInfo: sendBatch,
			})
			sendBatch = make([]string, 0, 5)
		}
	}

	if len(arrTableInfo) == 0 {
		agent.WriteMsg(&msg.ClubSGetTableListResp{
			NClubId:      proto.Int32(int32(nClubId)),
			ArrTableInfo: make([]string, 0),
		})
	}

	log.Debug("My: HandleRequestClubsGetTableList resp clubId=%d tableCount=%d", nClubId, len(arrTableInfo))
}
