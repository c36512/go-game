package common

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/liangdas/mqantserver/internal/model"
)

func GetExpressionList(clubId int32) (list []*model.ChatModel, err error) {
	ctx := context.Background()
	strCmd := RedisMap["MaintainNoticeRedis"].Client.HGet(ctx, fmt.Sprintf("ClubChangeConfig_Group%v", clubId), "arrChatChangeCfg")
	if strCmd.Err() != nil {
		return nil, strCmd.Err()
	}

	val, err := strCmd.Result()
	if err != nil {
		return
	}

	err = json.Unmarshal([]byte(val), &list)
	if err != nil {
		return
	}

	return
}
