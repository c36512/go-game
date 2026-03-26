package logics

import (
	"context"
	"strconv"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/lobby/components"
	"server/lobby/entities"
	"server/lobby/models"
	"server/lobby/state_machines"
	"server/msg"
	"server/utilities"
)

func HandleRequesUserLogin(args []interface{}) {
	message := args[0].(*msg.Ruq_Logon) // 收到的消息
	// agent := args[1].(gate.Agent)    // 消息的发送者

	MyArgs = args // 接收的参数列表

	log.Debug("My: handle_request_user_login 收到 message => %v", message) // 输出收到的消息内容

	StateMachineUser = NewStateMachineUser("state_machine_player") // 新建用户状态机
	EcsWorld = ecs.NewWorld()                                      // 创建新的 ECS 世界对象

	error_fsm := StateMachineUser.FSM.Event(context.Background(), string(state_machines.EventUserLogin)) // 触发登录事件

	if error_fsm != nil {
		log.Debug("My: error_fsm => ", error_fsm)
	}
}

func DoUserLogin() {
	log.Debug("My: DoUserLogin()")

	message := MyArgs[0].(*msg.Ruq_Logon) // 收到的消息

	my_sql_gorm := utilities.SingletonMySQL() // MySQL 全局客户端单例，底层连接只会初始化一次

	// if !my_sql_gorm.Migrator().HasTable(&models.AccountsInfo{}) {    // 检查表是否存在，不存在则迁移
	// 	my_sql_gorm.AutoMigrate(&models.AccountsInfo{})
	// 	log.Debug("My: 已成功创建数据表")
	// } else {
	// 	log.Debug("My: 数据表已存在")
	// }

	var count int64
	my_sql_gorm.Model(&models.AccountsInfo{}).Where("Accounts = ?", message.Accounts).Count(&count)

	if 0 == count { // 检查用户是否存在，不存在则创建
		accounts_info := models.AccountsInfo{Accounts: *message.Accounts}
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

	my_sql_gorm.First(&accounts_info, "Accounts = ?", message.Accounts) // 根据账号名查询用户
	log.Debug("My: 查询到用户 => %+v", accounts_info)

	entities.EcsEntityUser = EcsWorld.NewEntity() // 创建实体

	ecs_map_user_id := ecs.NewMap[components.EcsComponentUserId](EcsWorld) // 添加组件，初始化数据
	ecs_map_user_id.Add(entities.EcsEntityUser, &components.EcsComponentUserId{UserId: strconv.Itoa(accounts_info.UserID)})

	ecs_map_username := ecs.NewMap[components.EcsComponentUserName](EcsWorld) // 添加组件，初始化数据
	ecs_map_username.Add(entities.EcsEntityUser, &components.EcsComponentUserName{Username: accounts_info.Accounts})

	MyArgs[1].(gate.Agent).SetUserData(entities.EcsEntityUser) // 将实体绑定到 Agent 上

	MyArgs[1].(gate.Agent).WriteMsg(&msg.Rup_Logon{ // 给发送者回应一个消息
		NUserID: int_to_pointer_int32(accounts_info.UserID),
		NError:  proto.Int32(1),
	})

	user_data := MyArgs[1].(gate.Agent).UserData() // 从 Agent 上获取实体

	if entity, ok := user_data.(ecs.Entity); ok { // 类型断言，将 interface{} 转换为 ecs.Entity

		username := ecs_map_username.Get(entity) // 获取组件指针

		if nil != username {
			log.Debug("My: username.Username => " + username.Username)

			// username.Username = "modified_" + username.Username    // 修改组件数据
			// log.Debug("My: 修改用户名")

			// log.Debug("My: username.Username => " + username.Username)
		}
	} else {
		log.Debug("My: UserData 中存储的不是 ecs.Entity 类型")
	}

	log.Debug("My: handle_request_user_login 已响应")
}

func int_to_pointer_int32(i int) *int32 { // 辅助函数，将 int 转换为 *int32
	var p int32 = int32(i)

	return &p
}
