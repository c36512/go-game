package webapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liangdas/mqantserver/gateway/common"
	roomim "github.com/liangdas/mqantserver/gateway/niuniu/room/im"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"gitlab.kkpoker.life/poker/common/jwt"
)

type RoomKeyQuery struct {
	RoomId   string
	Password string
}

func JWTLobbyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{
				"msg": "token required",
			})
			return
		}

		var uid int64
		var clubId int32
		if viper.GetBool("jwt-dz.enableVerify") {
			vals, err := jwt.VerifyJwt(tokenString)
			if err != nil {
				c.AbortWithStatusJSON(401, gin.H{
					"msg": fmt.Sprintf("invalid token:%v", err),
				})
				return
			}
			uid = vals["uid"].(int64)
			clubId = vals["clubId"].(int32)
		} else {
			val, err := strconv.Atoi(tokenString)
			if err != nil {
				vals, err := jwt.VerifyJwt(tokenString)
				if err != nil {
					c.AbortWithStatusJSON(401, gin.H{
						"msg": fmt.Sprintf("invalid token:%v", err),
					})
					return
				}
				val, err := strconv.Atoi(vals["uid"].(string))
				uid = int64(val)
			} else {
				uid = int64(val)
			}
			clubId = 17
		}

		// 保存用户信息
		c.Set("uid", int64(uid))
		c.Set("clubId", clubId)
		c.Next()
	}
}

type RoomInfo struct {
	//房间ID
	RoomId string
	//房间名
	Name string
	//最大座位数量
	MaxSit int32
	//入座玩家数量
	UseSit int32
	//房间关闭时间（秒）
	CloseTime int64
	//底注
	LowBet int32
	//庄家模式，1抢庄，2固定庄，3轮庄，4上庄，5通比 (目前只有轮庄)
	BankerMode int32
	//轮庄局数
	MaxTurnRound int32
	//游戏id
	GameId int32
	//开桌人数
	MinPlayer int32
	//进入门槛
	EnterGold int32
	//创建者
	Creator int32
	//是否是私人房
	HasPassword bool
	//是否开局
	IsStart bool
}

func getRoomCfgList(gameId int32, _ int64, _ int32) (res NiuNiuRoomConfigRes, err error) {
	list := make([]*NiuNiuRoomConfig, 0)
	list = append(list, &NiuNiuRoomConfig{
		Group:           17,
		GroupName:       "test",
		LowBet:          []float32{10, 100, 200, 500, 1000, 10000},
		SitBet:          []int32{1, 2, 3, 4, 5, 10},
		BuyIn:           []int32{50, 100, 150, 200},
		Retrieve:        []int32{100, 150, 200, 300},
		MaxBet:          []int32{5, 10, 15, 20},
		FeeRate:         []int32{1, 2, 3, 4, 5},
		MinPlayer:       []int32{2, 3, 4},
		RoomLast:        []int32{6, 30, 60, 120},
		EnterGold:       []int32{10, 20, 30, 40},
		LowMarkSit:      []int32{50, 100, 150, 200},
		BankerGold:      []int32{200, 300, 500, 1000},
		LeaveBankerGold: []int32{30, 40, 50, 60},
		MaxTurnRound:    []int32{1, 5, 10},
	})
	res.GameId = gameId
	res.ConfigData = list
	return
}

func getRoomList(query *RoomQuery) (list []*RoomInfo, total int64, err error) {
	limit := query.PageSize
	offset := query.PageSize * (query.Page - 1)

	res := make([]*model.NiuNiuRoomInfo, 0)
	db := common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})

	db = db.Where("Status != 3")
	if !query.StartTime.IsZero() {
		db = db.Where("EndAt >= ?", query.StartTime)
	}

	if !query.EndTime.IsZero() {
		db = db.Where("EndAt < ?", query.StartTime)
	}

	db = db.Order("ID DESC")
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&res).Error

	rooms, err := common.LoadRoomsFromRedis(17)
	for _, v := range res {
		var cfg pb.GameConfig
		common.JsonToProto([]byte(v.Config), &cfg)
		roomInfo := &RoomInfo{
			RoomId:       v.RoomID,
			Name:         v.Name,
			MaxSit:       cfg.MaxSit,
			CloseTime:    v.EndAt.Unix(),
			LowBet:       cfg.LowBet,
			BankerMode:   int32(cfg.BankerMode),
			MaxTurnRound: cfg.MaxTurnRound,
			GameId:       102,
			MinPlayer:    cfg.MinPlayer,
			EnterGold:    cfg.EnterGold,
			Creator:      int32(v.Creator),
			HasPassword:  len(cfg.Password) != 0,
			IsStart:      v.Status == 2,
		}

		rRoomInfo := rooms[v.RoomID]
		if rRoomInfo != nil {
			roomInfo.UseSit = rRoomInfo.UseSit
		}
		list = append(list, roomInfo)
	}

	return
}

func getRoomEnterKey(ctx *gin.Context) (string, int) {
	var query RoomKeyQuery
	ctx.BindQuery(&query)

	v, ok := ctx.Keys["uid"]
	if !ok {
		return "", 4
	}

	uid := v.(int64)
	roomInfo, err := getRoomInfo(query.RoomId)
	if err != nil {
		//房间不存在
		logger.Errorf("Room %v Not Exist", query.RoomId)
		return "", 1
	}

	var info pb.GameConfig
	common.JsonToProto([]byte(roomInfo.Config), &info)
	if len(info.Password) > 0 && info.Password != query.Password {
		//密码不对
		logger.Errorf("Room Password Error")
		return "", 2
	}

	token, err := jwt.IssueJwt("nn-game", map[string]any{
		"uid":      int64(uid),
		"roomId":   query.RoomId,
		"clubId":   int32(17),
		"password": query.Password,
	}, roomInfo.EndAt)
	if err != nil {
		//生成token失败
		logger.Errorf("IssueJwt Failed, err=%v", err)
		return "", 3
	}

	return token, 0
}

type GameConfig struct {
	BankerMode      int32   `json:"bankerMode"`
	OuterBet        bool    `json:"outerBet"`
	IsCorp          bool    `json:"isCorp"`
	CorpGold        float32 `json:"corpGold"`
	CorpMin         int32   `json:"corpMin"`
	CorpMax         int32   `json:"corpMax"`
	EnterGold       int32   `json:"enterGold"`
	BankerGold      int32   `json:"bankerGold"`
	CanRetrieve     bool    `json:"canRetrieve"`
	CanMiCard       bool    `json:"canMiCard"`
	MaxTurnRound    int32   `json:"maxTurnRound"`
	LowBet          int32   `json:"lowBet"`
	LowMarkSit      int32   `json:"lowMarkSit"`
	LowMarkStand    int32   `json:"lowMarkStand"`
	MinPlayer       int32   `json:"minPlayer"`
	MaxPlayer       int32   `json:"maxPlayer"`
	MaxSit          int32   `json:"maxSit"`
	RoomLast        int32   `json:"roomLast"`
	Password        string  `json:"password"`
	LeaveBankerGold int32   `json:"leaveBankerGold"`
	SitBet          int32   `json:"sitBet"`
	MaxBet          int32   `json:"maxBet"`
	EnableVoice     bool    `json:"enableVoice"`
	FeeRate         int32   `json:"feeRate"`
	MinBuyIn        int32   `json:"minBuyIn"`
	MaxBuyIn        int32   `json:"maxBuyIn"`
	RetrieveGold    int32   `json:"retrieveGold"`
	IsPrivate       bool    `json:"isPrivate"`
}

type CreateRoomReq struct {
	Creator int64      `json:"creator"`
	Config  GameConfig `json:"config"`
	Name    string     `json:"name"`
	GameId  int32      `json:"gameId"`
}

func createRoom(req *CreateRoomReq) (code int32, err error) {
	for {
		roomId := utils.RandUpperAlphaNum(10)
		if roomId == "" {
			continue
		}

		if req.Config.RoomLast == 0 {
			req.Config.RoomLast = 24
		}

		cfgData, err := json.Marshal(req.Config)
		if err != nil {
			return 1, err
		}
		roomInfo := &model.NiuNiuRoomInfo{
			Creator:   req.Creator,
			RoomID:    roomId,
			Name:      req.Name,
			Round:     0,
			Config:    string(cfgData),
			CreatedAt: time.Now(),
			Status:    0,
			EndAt:     time.Now().Add(time.Duration(req.Config.RoomLast) * time.Minute),
		}

		db := common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})
		err = db.Create(roomInfo).Error
		if err != nil {
			break
		}

		// 开启 IM 时，和 niuniu 主建房链路保持一致，先创建 IM 房映射。
		if req.Config.EnableVoice {
			err = roomim.SetupRoom(
				context.Background(),
				roomId,
				req.Creator,
				req.Config.RoomLast,
			)
			if err != nil {
				// IM 房创建失败时，回滚刚写入的业务房间记录，避免状态不一致。
				logger.Errorf("roomim.SetupRoom failed, roomId=%v, uid=%v, err=%v", roomId, req.Creator, err)
				_ = db.Delete(roomInfo).Error
				return 2, err
			}
		}

		endTime := time.Now().Add(time.Duration(req.Config.RoomLast) * time.Minute)
		var mapData = map[string]interface{}{
			"roomId":       roomId,
			"useSit":       0,
			"maxSit":       req.Config.MaxSit,
			"closeTime":    endTime.Unix(),
			"lowBet":       req.Config.LowBet,
			"bankerMode":   int32(req.Config.BankerMode),
			"maxTurnRound": req.Config.MaxTurnRound,
			"name":         req.Name,
			"minPlayer":    req.Config.MinPlayer,
			"enterGold":    req.Config.EnterGold,
			"password":     req.Config.Password,
			"ttl":          int64(time.Until(endTime).Seconds()),
		}

		event := &common.ClubRoomEvent{
			ClubID: 17,
			RoomID: roomId,
			Data:   mapData,
			Type:   "room_create",
		}

		common.RoomPublisher.Publish(event)
		break
	}
	return
}
