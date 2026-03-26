package logics

import (
	"encoding/base64"
	"server/lobby/managers"
	"server/msg"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestClubsGetUserClubList(args []interface{}) {
	message := args[0].(*msg.ClubSGetUserClubListReq) // 收到的消息
	agent := args[1].(gate.Agent)                    // 消息的发送者

	userId := int(message.GetNUserId())
	log.Debug("My: handle_request_clubs_get_user_club_list 收到 message => userId: %d", userId)

	// 从数据库/缓存获取用户的俱乐部列表
	clubList := managers.GetUserClubList(userId)

	// 转换为 protobuf 消息格式
	arrClub := make([]*msg.ClubSItem, 0, len(clubList))
	for _, club := range clubList {
		// 俱乐部名称需要 Base64 编码
		clubNameBase64 := base64.StdEncoding.EncodeToString([]byte(club.ClubName))
		
		item := &msg.ClubSItem{
			NClubId:   proto.Int32(int32(club.ClubId)),
			SClubName: proto.String(clubNameBase64),
			NMaster:   proto.Int32(int32(club.MasterId)),
		}
		arrClub = append(arrClub, item)
	}

	getUserClubListByPage(arrClub, func(resp *msg.ClubSGetUserClubListResp) {
		onSendUserClubList(agent, resp)
	})
}

// 分页
func getUserClubListByPage(arrClub []*msg.ClubSItem, callback func(*msg.ClubSGetUserClubListResp)) {
	// 分页处理（每页50条）
	const pageSize = 50
	totalCount := len(arrClub)
	
	if totalCount > pageSize {
		// 多页分批发送
		allPage := (totalCount + pageSize - 1) / pageSize // 向上取整
		
		for page := 1; page <= allPage; page++ {
			start := (page - 1) * pageSize
			end := start + pageSize
			if end > totalCount {
				end = totalCount
			}
			
			pageClubs := arrClub[start:end]
			
			response := &msg.ClubSGetUserClubListResp{
				ArrClub:  pageClubs,
				NPage:    proto.Int32(int32(page)),
				NAllPage: proto.Int32(int32(allPage)),
			}
			callback(response)
			
			log.Debug("My: handle_request_clubs_get_user_club_list 发送第 %d/%d 页，本页 %d 条", page, allPage, len(pageClubs))
		}
	} else {
		// 单页直接发送
		response := &msg.ClubSGetUserClubListResp{
			ArrClub:  arrClub,
			NPage:    proto.Int32(1),
			NAllPage: proto.Int32(1),
		}

		callback(response)
		
		log.Debug("My: handle_request_clubs_get_user_club_list 已响应，共 %d 条记录", totalCount)
	}
}

func onSendUserClubList(agent gate.Agent, resp *msg.ClubSGetUserClubListResp) {
	
	club_list :=make([]*msg.ClubSItem,0)

	for _, v := range resp.ArrClub {
		// TODO : 会额外添加一些字段
		// t.nClubId = v.nClubId
        //     t.sClubName = v.sClubName
        //     t.nMaster = v.nMaster
        //     t.nIdentify = v.nIdentify or 0    -- 角色： 1:主席  10:管理员  20:普通成员 
        //     t.nClubGold = 0   -- 俱乐部币
        //     t.nTableCnt = 0   -- 桌数 
		club_list = append(club_list, v)
	}

	// TODO : 如果Config 里打开了大厅开关,会把大厅当做俱乐部加入进去 
	agent.WriteMsg(resp)
}
