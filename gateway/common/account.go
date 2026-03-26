package common

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
)

var tgPrefix string = "telegram:"

func GetEncryptPassword(pwd string) string {
	mac := hmac.New(sha256.New, []byte(viper.GetString("telegram.passSecret")))
	mac.Write([]byte(pwd))
	return hex.EncodeToString(mac.Sum(nil))
}

func GetUserLastClubId(userId int32) (int32, error) {
	key := fmt.Sprintf("PublicUserInfo_%v", userId)
	cmd := RedisMap["GatewayRedis15"].Client.HGet(context.Background(), key, "nLastClubId")
	result, err := cmd.Result()
	if err != nil {
		return -1, err
	}
	clubId, err := strconv.ParseInt(result, 10, 32)
	if err != nil {
		return -1, err
	}
	return int32(clubId), nil
}

func GetUserIdByAccount(account string, password string, accountType int32) (userId int32, code int32) {
	//0 游客 ，1 ：账号，2微信 3令牌登陆 4观察 5手机 6邮箱 7TG登录 (目前只支持 1,7)
	switch accountType {
	case 7:
		if !strings.HasPrefix(account, tgPrefix) {
			return -1, 4
		}
		tgRes, err := utils.VerifyTelegramInitData(account[len(tgPrefix):],
			viper.GetString("telegram.botToken"), time.Hour*24*30)
		if err != nil {
			return -1, 2
		}

		account = fmt.Sprintf("telegram_%v", tgRes.ID)
		password = fmt.Sprintf("telegram_pass_#22vK&l7o%v", tgRes.ID)
		userId = int32(tgRes.ID)
		return userId, 0
	case 1:
	default:
		//不支持的登录类型
		return -1, 1
	}

	password = GetEncryptPassword(password)
	db := DBMap["accounts"].Model(&model.AccountsInfo{})
	//db = db.Select("UserID").Where("Accounts = ? AND Password = ?", account, password).Scan(&userId)
	db = db.Select("UserID").Where("Accounts = ?", account).Find(&userId)
	if db.Error != nil {
		logger.Errorf("Query error: user=%v, password=%v", account, password)
		return -1, 3
	}

	if userId == 0 {
		logger.Errorf("User Not Exist: user=%v, password=%v", account, password)
		return -1, 5
	}

	return userId, 0
}
