package logics

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/lobby/components"
	"server/lobby/managers"
	"server/lobby/models"
	"server/lobby/state_machines"
	"server/msg"
	"server/utilities"
)

func HandleRequesUserLogin( args []interface{} ) {
	message := args[0].(*msg.Ruq_Logon)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_request_user_login 收到 message => %v", message)    // 输出收到的消息内容

    user_session := &UserSession{    // 初始化用户专属 Session
        MyStateMachineUser: NewStateMachineUser(*message.Accounts),    // 新建用户状态机 
        MyEcsWorldUser: ecs.NewWorld(),    // 新建用户 ECS 世界对象
    }
    
    agent.SetUserData(user_session)    // 将整个 Session 绑定到 Agent

    error_fsm := user_session.MyStateMachineUser.FSM.Event(context.Background(), 
	                                                       string(state_machines.EventUserLogin), 
		                                                   args)    // 通过 Session 触发登录事件

    if nil != error_fsm {
        log.Debug("My: error_fsm => ", error_fsm)
    }
}

func DoUserLogin( args []interface{} ) {
	log.Debug("My: DoUserLogin")

	message := args[0].(*msg.Ruq_Logon)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

    user_session := agent.UserData().(*UserSession)    // 获取当前用户的专属 Session
    ecs_world := user_session.MyEcsWorldUser 

	my_sql_gorm := utilities.SingletonMySQL()    // MySQL 全局客户端单例，底层连接只会初始化一次

	// if !my_sql_gorm.Migrator().HasTable(&models.AccountsInfo{}) {    // 检查表是否存在，不存在则迁移
	// 	my_sql_gorm.AutoMigrate(&models.AccountsInfo{})
	// 	log.Debug("My: 已成功创建数据表")
	// } else {
	// 	log.Debug("My: 数据表已存在")
	// }

	var count int64
	my_sql_gorm.Model(&models.AccountsInfo{} ).Where("Accounts = ?", message.Accounts).Count(&count)

	if 0 == count {    // 检查用户是否存在，不存在则创建

		hash := md5.Sum( []byte(*message.Password) )	// 对密码进行 MD5 哈希处理
	    hash_string := hex.EncodeToString( hash[:] )    // 转换为 32 位十六进制字符串

		var user_id_max int

		my_sql_gorm.Raw("SELECT IFNULL(MAX(UserID), 0) FROM Accounts_InFo").Scan(&user_id_max)    // 获取 UserID 最大值

		user_id := user_id_max + 1

		accounts_info := models.AccountsInfo{    // 新建用户数据模型
			UserID: user_id,    // 指定 UserID
			Accounts: *message.Accounts, 
			Password: hash_string, 
			NickName: message.Accounts,
		}

		result_create := my_sql_gorm.Create(&accounts_info)

		if result_create.Error != nil {
			log.Debug("My: 创建用户错误 => ", result_create.Error)
		} else {
			log.Debug("My: 已成功创建用户，用户 ID => %d", accounts_info.UserID)
		}

	} else {
		log.Debug("My: 用户已存在")
	}

	var accounts_info models.AccountsInfo
	
	my_sql_gorm.First(&accounts_info, "Accounts = ?", message.Accounts)    // 根据账号名查询用户
	log.Debug("My: 查询到用户 => %+v", accounts_info)

	hash_input := md5.Sum( []byte(*message.Password) )    // 将输入的明文密码进行 MD5 处理（与注册时逻辑一致）
	hash_input_string := hex.EncodeToString( hash_input[:] )

	if accounts_info.Password == hash_input_string {    // 验证密码是否匹配
		log.Debug("My: 用户的密码正确，accounts_info.UserID => %d", accounts_info.UserID)
       
        entity_user := ecs_world.NewEntity()    // 专属 EcsWorld 中创建实体
        user_session.MyEntityUser = entity_user    // Session 中记录实体

		ecs_map_username := ecs.NewMap[components.EcsComponentUserName](ecs_world)    // 专属 EcsWorld 创建 Map
        ecs_map_username.Add( entity_user, &components.EcsComponentUserName{Username: accounts_info.Accounts} )    // 添加组件，初始化数据

        ecs_map_user_id := ecs.NewMap[components.EcsComponentUserId](ecs_world)
        ecs_map_user_id.Add( entity_user, &components.EcsComponentUserId{ UserId: strconv.Itoa(accounts_info.UserID) } )   
					
		ecs_map_user_online_club_id := ecs.NewMap[components.EcsComponentUserOnlineClubId](ecs_world)
		ecs_map_user_online_club_id.Add( entity_user, &components.EcsComponentUserOnlineClubId{ ClubId: 0 } )   // 设置用户初始onlineClubId 为 0,防止panic 

		ecs_map_user_info := ecs.NewMap[components.EcsComponentUserInfo](ecs_world)    // 添加用户基础信息
		ecs_map_user_info.Add(entity_user, &components.EcsComponentUserInfo{
			UserId:      strconv.Itoa(accounts_info.UserID),
			Username:    accounts_info.Accounts,
			Sex:         utilities.PtrValue(accounts_info.Sex, 0),
			AccountType: int(utilities.PtrValue(accounts_info.AccountType, 0)),
			GroupId:     managers.GetGroupIdByShopId(accounts_info.ShopID),
			FaceId:      utilities.PtrValue(accounts_info.FaceID, ""),
			ShopId:      accounts_info.ShopID,
			Gold: -1, // TODO : 待查询
			RegTime:     utilities.PtrValue(accounts_info.RegisTime, time.Time{}),
			Visitor:     (func() int { 
				// 如果 AccountType 为 0， 则为游客, 否则为正式玩家
				if utilities.PtrValue(accounts_info.AccountType, 0) == 0 {
					return 1
				}
				return 2
			})(),
		})

	    utilities.SingletonUsersManager().BindUser(fmt.Sprint(accounts_info.UserID), agent)    // 全局单例用户管理器，绑定登录用户，处理重复登录（顶号）

		agent.WriteMsg(&msg.Rup_Logon{    // 给发送者回应一个消息
			NUserID: utilities.IntToPointerInt32(accounts_info.UserID),
			NError: proto.Int32(1),
		})

        username := ecs_map_username.Get(user_session.MyEntityUser)    // Session 中获取实体和组件

        if username != nil {
            log.Debug("My: 专属 ECS 中的用户名 => %s", username.Username)
        }

	} else {
		log.Debug("My: 用户的密码错误，accounts_info.UserID => %d", accounts_info.UserID)
		
		agent.WriteMsg(&msg.Rup_Logon{    // 给发送者回应一个消息
			NUserID: proto.Int32(0),
			NError: proto.Int32(0),
		})

		agent.Close()	// 关闭网络连接
	}

	log.Debug("My: handle_request_user_login 已响应")
}