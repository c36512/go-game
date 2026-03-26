package constant

const (
	LogonVerifyCodeMail  = "Logon:MailVeri:%d:%s" // purpose, addr
	LogonVerifyCodePhone = "Logon:PhoneVeri:%d:%s"
)

const (
	// 验证方式 5:手机 6:邮箱
	LogonVerifyCodeWayPhone = 5 // 手机
	LogonVerifyCodeWayMail  = 6 // 邮箱
)

const (
	// 验证码用途(0:注册与绑定; 1:密码重置 2:修改支付密码)
	LogonVerifyPurposeRegisterBind = 0
	LogonVerifyPurposeResetPwd     = 1
	LogonVerifyPurposeModifyPayPwd = 2
)
