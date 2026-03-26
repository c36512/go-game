package utils

import (
	"github.com/liangdas/mqantserver/protocol/pb"
)

// errorMessages 存储错误码到中文的映射
var errorMessages = map[pb.ErrorCode]string{
	pb.ErrorCode_SUCCESS: "操作成功",

	// 00 - 系统级
	pb.ErrorCode_SYSTEM_INTERNAL_ERROR: "系统繁忙，请稍后再试",
	pb.ErrorCode_SYSTEM_INVALID_PARAMS: "请求参数不合法",
	pb.ErrorCode_SYSTEM_RPC_CALL_ERROR: "rpc调用失败",
	pb.ErrorCode_SYSTEM_DB_MYSQL_ERROR: "数据库查询异常",

	// 10 - 登录模块
	pb.ErrorCode_LOGIN_AUTH_FAILED:      "身份验证失败",
	pb.ErrorCode_LOGIN_USER_NOT_FOUND:   "该账号不存在",
	pb.ErrorCode_LOGIN_PASSWORD_WRONG:   "密码输入有误",
	pb.ErrorCode_LOGIN_TOKEN_EXPIRED:    "登录已过期，请重新登录",
	pb.ErrorCode_LOGIN_USER_BANNED:      "您的账号已被封禁，请联系客服",
	pb.ErrorCode_LOGIN_IP_BANNED:        "当前 IP 地址已被禁止登录",
	pb.ErrorCode_LOGIN_GPS_BANNED:       "当前所在区域暂时无法提供服务",
	pb.ErrorCode_LOGIN_REG_FAILED:       "账号自动注册失败，请重试",
	pb.ErrorCode_LOGIN_ACCOUNT_EXISTS:   "该账号已存在，请直接登录",
	pb.ErrorCode_LOGIN_DEVICE_CONFLICT:  "账号已在其他设备登录，您已被迫下线",
	pb.ErrorCode_LOGIN_CHANNEL_MISMATCH: "非法渠道登录请求",
	pb.ErrorCode_LOGIN_SESSION_INVALID:  "登录会话已失效，请重新验证",

	// 11 - 用户模块
	pb.ErrorCode_USER_QUERY_FAILED: "用户不存在",
}

// GetMsg 获取错误码对应的默认中文提示
func GetMsg(code pb.ErrorCode) string {
	if msg, ok := errorMessages[code]; ok {
		return msg
	}
	// 如果没有定义提示，返回枚举名称以便于定位问题
	return code.String()
}
