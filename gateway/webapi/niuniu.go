package webapi

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gitlab.kkpoker.life/poker/common/jwt"
)

func JWTNNAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{
				"msg": "token required",
			})
			return
		}

		var uid int64
		if viper.GetBool("jwt-nn.enableVerify") {
			vals, err := jwt.VerifyJwt(tokenString)
			if err != nil {
				c.AbortWithStatusJSON(401, gin.H{
					"msg": "invalid token",
				})
				return
			}
			uid = vals["uid"].(int64)
			//德州的token
			c.Set("token", vals["token"].(string))
			c.Set("roomId", vals["roomId"].(string))
			c.Set("clubId", vals["clubId"].(int32))
			c.Set("password", vals["password"].(int32))
		} else {
			val, err := strconv.Atoi(tokenString)
			if err != nil {
				c.AbortWithStatusJSON(401, gin.H{
					"msg": "invalid token",
				})
				return
			}
			uid = int64(val)
		}

		// 保存用户信息
		c.Set("uid", int64(uid))
		c.Next()
	}
}

func getRoomRound(query *RoomRoundQuery) (list []*model.NiuNiuRoundInfo, total int64, err error) {
	limit := query.PageSize
	offset := query.PageSize * (query.Page - 1)

	db := common.DBMap["niuniu"].Model(&model.NiuNiuRoundInfo{})

	if !query.StartTime.IsZero() {
		db = db.Where("StartTime >= ?", query.StartTime)
	}

	if !query.EndTime.IsZero() {
		db = db.Where("StartTime < ?", query.EndTime)
	}

	if query.Room != "" {
		db = db.Where("RoomID = ?", query.Room)
	}

	db = db.Order("ID DESC")

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&list).Error
	return
}

func getPlayerWinLose(query *WinLoseQuery) (list []*model.NiuNiuWinLoseInfo, total int64, err error) {
	limit := query.PageSize
	offset := query.PageSize * (query.Page - 1)

	db := common.DBMap["niuniu"].Model(&model.NiuNiuWinLoseInfo{})
	if query.Uid != 0 {
		db = db.Where("Uid = ?", query.Uid)
	}

	if !query.StartTime.IsZero() {
		db = db.Where("Timestamp >= ?", query.StartTime)
	}

	if !query.EndTime.IsZero() {
		db = db.Where("Timestamp < ?", query.EndTime)
	}

	db = db.Order("ID DESC")
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&list).Error
	return
}

func getPlayerTotalWinLose(query *PlayerListQuery) (list []*model.NiuNiuPlayerInfo, err error) {
	db := common.DBMap["niuniu"]
	db = db.Raw(`
		SELECT Uid, 
			SUM(XianBet) AS XianBet, 
			SUM(OutBet) AS OutBet, COUNT(1) as Round, 
			SUM(TotalWin) AS TotalWin,
			SUM(BuyIn) AS BuyIn
		FROM NiuNiuWinLoseInfo
		WHERE RoomID = ? GROUP BY Uid`, query.RoomID)
	err = db.Find(&list).Error
	return
}

type NiuNiuPlayInfo struct {
	TotalWin    float64
	Round       int32
	TotalNiuNiu int32
	WinCount    int32
}

func getSelfPlayData(uid string) (*NiuNiuPlayInfo, error) {
	info := &NiuNiuPlayInfo{}
	db := common.DBMap["niuniu"]
	db = db.Raw(`
		SELECT
			SUM(TotalWin) AS TotalWin,
			COUNT(1) as Round,
			SUM(HasNiuNiu) AS TotalNiuNiu,
			SUM(IF(TotalWin > 0, 1, 0)) AS WinCount
		FROM NiuNiuWinLoseInfo
		WHERE Uid = ?`, uid)
	err := db.Find(info).Error
	return info, err
}

type NiuNiuRomRankInfo struct {
	Uid      int32
	WinRound int32
	XianBet  float32
	OutBet   float32
	TotalWin float32
}

func getRoomInfo(roomId string) (info *model.NiuNiuRoomInfo, err error) {
	info = &model.NiuNiuRoomInfo{}
	db := common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})
	db = db.Where("RoomID = ?", roomId)
	err = db.Scan(info).Error
	return
}

func getRoomRank(query *RoomRankQuery) (list []*NiuNiuRomRankInfo, err error) {
	info, err := getRoomInfo(query.RoomID)
	if err != nil {
		return
	}

	db := common.DBMap["niuniu"]
	db = db.Raw(`
		SELECT 
			Uid, 
			SUM(XianBet) AS XianBet, 
			SUM(OutBet) AS OutBet, 
			SUM(IF(TotalWin > 0, 1, 0)) as WinRound, 
			SUM(TotalWin) AS TotalWin
		FROM NiuNiuWinLoseInfo
		WHERE RoomID = ? AND Round > ? GROUP BY Uid ORDER BY TotalWin DESC`, query.RoomID, info.Round-query.Round)
	err = db.Find(&list).Error
	if len(list) > 1 {
		maxTotalWin := 0
		idx := 0
		for i, v := range list {
			if v.TotalWin > float32(maxTotalWin) {
				maxTotalWin = int(v.TotalWin)
				idx = i
			}
		}
		list = slices.Insert(list, 0, list[idx])
	}
	return
}

func updateUserRemark(uid int64, post *MarkUserInfo) (info *MarkUserInfo, err error) {
	res, err := getUserRemarkList(uid)
	if err != nil {
		return nil, err
	}

	res = append(res, post)

	ctx := context.Background()
	skey := fmt.Sprintf("mark:%v", uid)
	data, err := json.Marshal(res)
	if err != nil {
		return nil, err
	}

	intCmd := common.RedisMap["lobby"].Client.HSet(ctx, "UserMarkInfo", skey, data)
	if intCmd.Err() != nil {
		return nil, intCmd.Err()
	}

	db := common.DBMap["accounts"]
	var result int32
	err = db.Raw("UPDATE UserMark Set content = ? WHERE userid = ?", data, uid).Scan(&result).Error
	if err != nil {
		return nil, err
	}
	return post, nil
}

func getUserRemark(uid int64) (*MarkUserInfo, error) {
	res, err := getUserRemarkList(uid)
	if err != nil {
		return nil, err
	}

	for _, v := range res {
		if v.TUserId == uid {
			return v, nil
		}
	}

	return &MarkUserInfo{}, nil
}

func getUserRemarkList(uid int64) ([]*MarkUserInfo, error) {
	ctx := context.Background()
	skey := fmt.Sprintf("mark:%v", uid)
	res := make([]*MarkUserInfo, 0)
	cmd := common.RedisMap["lobby"].Client.HGet(ctx, "UserMarkInfo", skey)
	if cmd.Err() != nil && cmd.Err() != redis.Nil {
		return nil, cmd.Err()
	} else if cmd.Err() != redis.Nil {
		v, err := cmd.Bytes()
		if err != nil {
			return nil, err
		}

		if len(v) != 0 {
			err = json.Unmarshal(v, &res)
			if err != nil {
				return nil, err
			}
		}

		return res, nil
	}

	db := common.DBMap["accounts"]
	var data []byte
	err := db.Raw("SELECT content FROM UserMark WHERE userid = ?", uid).Scan(&data).Error
	if err != nil {
		return nil, err
	}

	if len(data) != 0 {
		err = json.Unmarshal(data, &res)
		if err != nil {
			return nil, err
		}
	}

	intCmd := common.RedisMap["lobby"].Client.HSet(ctx, "UserMarkInfo", skey, data)
	if intCmd.Err() != nil {
		logger.Errorf("redis cmd failed: err=%v", intCmd.Err())
	}

	return res, nil
}
