package logics

import (
	"strconv"
	"unsafe"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/lobby/components"
	"server/lobby/managers"
	"server/msg"
	"server/utilities"
	"server/utilities/redis_data"
)

func HandleRequestLoginLobby(args []interface{}) {
	message := args[0].(*msg.LogonReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_request_login_lobby 收到 message => %v", message)    // 输出收到的消息的内容

	var user_id *int32

	log.Debug("My: agent.UserData() => %+v", agent.UserData())
	us := agent.UserData().(*UserSession)
	
	user_id_string := ecs.NewMap[components.EcsComponentUserId](us.MyEcsWorldUser).Get(us.MyEntityUser).UserId

	if v, err := strconv.Atoi(user_id_string); err == nil {
		user_id = proto.Int32(int32(v))
	}

	user_nick_name := ecs.NewMap[components.EcsComponentUserName](us.MyEcsWorldUser).Get(us.MyEntityUser).Username
	group_id := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser).Get(us.MyEntityUser).GroupId
	visitor := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser).Get(us.MyEntityUser).Visitor
	gold := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser).Get(us.MyEntityUser).Gold
	face_id := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser).Get(us.MyEntityUser).FaceId
	sex := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser).Get(us.MyEntityUser).Sex
	reg_time := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser).Get(us.MyEntityUser).RegTime


	userInfo := &msg.LogonRsp_UserInfo{    // 创建用户信息
		NUserID:   user_id,
		NSex:      proto.Int32(int32(sex)),
		NGold:     proto.Float64(float64(gold)),
		SNickName: &user_nick_name,
		SFaceID:   proto.String(face_id),
		NVisitor:  proto.Int32(int32(visitor)),
		STime:     proto.String(reg_time.Format("2006-01-02 15:04:05")),
	}

	gameList := &msg.GameListNotify{    // 创建游戏列表
		ArrGameItems: managers.GetGameListByGroupId(group_id),
		NErrCode:     proto.Int32(0),
		SErrStr:      proto.String(""),
	}

	extraConfig := redis_data.GetExtraConfigureInfo(int(group_id))

	// Tips: 去除用户是否在游戏中的判断,拒绝耦合
	
	last_club_id := redis_data.GetUserLastEnterClub(user_id_string) // 获取用户最后一次进入俱乐部的ID 

	login_response := &msg.LogonRsp{    // 创建登录响应
		NResult:             proto.Int32(0),
		TUserInfo:           userInfo,
		TGameList:           gameList,
		NLastClubId:         utilities.IntToPointerInt32(last_club_id),
		TExtraConfigureInfo: &extraConfig,
	}

	log.Debug( "My: unsafe.Sizeof(login_response) => ", unsafe.Sizeof(login_response) )

	agent.WriteMsg(login_response)    // 发送登录响应
	agent.WriteMsg(gameList)    // 发送游戏列表

	// TODO : 玩家登录大厅成功后, 增加全局在线人数
	log.Debug("My: handle_request_login_lobby 已响应")
}
