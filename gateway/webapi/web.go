package webapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/spf13/viper"
	"gitlab.kkpoker.life/poker/common/jwt"
)

type RoomQuery struct {
	StartTime time.Time
	EndTime   time.Time
	Page      int
	PageSize  int
}

type WinLoseQuery struct {
	StartTime time.Time
	EndTime   time.Time
	Uid       int64
	Page      int
	PageSize  int
}

type PlayerListQuery struct {
	RoomID string
}

type RoomRankQuery struct {
	RoomID string
	Round  int32
}

type RoomRoundQuery struct {
	StartTime time.Time
	EndTime   time.Time
	Room      string
	Page      int
	PageSize  int
}

type MarkUserInfo struct {
	//头像框
	ColorId int32 `json:"nColorId"`
	//备注
	Remark string `json:"nText"`
	//被设置的用户
	TUserId int64 `json:"nUserID"`
}

type NiuNiuRoomConfig struct {
	Group           int32     `json:"group"`
	GroupName       string    `json:"groupName"`
	LowBet          []float32 `json:"lowBet"`
	SitBet          []int32   `json:"sitBet"`
	BuyIn           []int32   `json:"buyIn"`
	Retrieve        []int32   `json:"retrive"`
	MaxBet          []int32   `json:"maxBet"`
	FeeRate         []int32   `json:"feeRate"`
	MinPlayer       []int32   `json:"minPlayer"`
	RoomLast        []int32   `json:"roomLast"`
	EnterGold       []int32   `json:"enterGold"`
	LowMarkSit      []int32   `json:"lowMarkSit"`
	BankerGold      []int32   `json:"bankerGold"`
	LeaveBankerGold []int32   `json:"leaveBankerGold"`
	MaxTurnRound    []int32   `json:"maxTurnRound"`
}

type NiuNiuRoomConfigQuery struct {
	GameId int32
}

type NiuNiuRoomConfigRes struct {
	GameId     int32               `json:"gameId"`
	ConfigData []*NiuNiuRoomConfig `json:"data"`
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) { // 返回数据格式
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, Referer, User-Agent")
		}

		// 放行所有OPTIONS方法
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
		}
		// 处理请求
		c.Next()
	}
}

func initModule() {
	common.InitDB("niuniu", "accounts")

	common.InitRedis("lobby", "MaintainNoticeRedis")

	common.InitEventPublisher(common.RedisMap["lobby"].Client)

	jwt.SetSecret(viper.GetString("jwt-nn.iss"), viper.GetString("jwt-nn.secret"))
	jwt.SetSecret(viper.GetString("jwt-dz.iss"), viper.GetString("jwt-dz.secret"))
}

func StartWeb() {
	addr := viper.GetString("web.addr")
	if addr == "" {
		return
	}

	gin.SetMode(viper.GetString("web.mode"))

	initModule()

	r := gin.Default()
	r.Use(CORSMiddleware())

	privateLobby := r.Group("lobby")
	privateLobby.Use(JWTLobbyAuth())
	{
		privateLobby.GET("/getRoomEnterKey", func(ctx *gin.Context) {
			token, code := getRoomEnterKey(ctx)
			if code != 0 {
				ctx.JSON(200, gin.H{
					"Code": code,
				})
			} else {
				ctx.JSON(200, gin.H{
					"Code": 0,
					"Data": map[string]any{
						"token": token,
					},
				})
			}
		})

		privateLobby.GET("/getRoomList", func(ctx *gin.Context) {
			var query RoomQuery
			ctx.BindQuery(&query)

			list, _, err := getRoomList(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code": 1,
					"Err":  err,
				})
			} else {
				ctx.JSON(200, gin.H{
					"Code":     0,
					"List":     list,
					"Page":     query.Page,
					"PageSize": query.PageSize,
				})
			}
		})

		privateLobby.POST("/createRoom", func(ctx *gin.Context) {
			uid, _ := ctx.Keys["uid"]
			var query CreateRoomReq
			ctx.BindJSON(&query)
			query.Creator = uid.(int64)
			code, err := createRoom(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code": code,
					"Err":  err,
				})
			} else {
				ctx.JSON(200, gin.H{
					"Code": 0,
				})
			}
		})

		privateLobby.GET("/getRoomCfgList", func(ctx *gin.Context) {
			var query NiuNiuRoomConfigQuery
			ctx.BindQuery(&query)
			uid, _ := ctx.Keys["uid"]
			//clubId, _ := ctx.Keys["club_id"]
			res, err := getRoomCfgList(query.GameId, uid.(int64), 1)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code": 1,
					"Err":  err,
				})
			} else {
				ctx.JSON(200, gin.H{
					"Code": 0,
					"Data": res,
				})
			}
		})
	}

	privateNN := r.Group("auth")
	privateNN.Use(JWTNNAuth())
	{
		privateNN.GET("/getPlayerWinLose", func(ctx *gin.Context) {
			var query WinLoseQuery
			ctx.BindQuery(&query)
			list, total, err := getPlayerWinLose(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}
			ctx.JSON(200, gin.H{
				"Code":     0,
				"List":     list,
				"Total":    total,
				"Page":     query.Page,
				"PageSize": query.PageSize,
			})
		})

		privateNN.GET("/getPlayerTotalWinLose", func(ctx *gin.Context) {
			var query PlayerListQuery
			ctx.BindQuery(&query)
			list, err := getPlayerTotalWinLose(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}
			roomInfo, _ := getRoomInfo(query.RoomID)
			ctx.JSON(200, gin.H{
				"Code":        0,
				"List":        list,
				"EnterPlayer": roomInfo.EnterPlayer,
			})
		})

		privateNN.GET("/getSelfPlayData", func(ctx *gin.Context) {
			uid := ctx.Query("Uid")
			info, err := getSelfPlayData(uid)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}
			ctx.JSON(200, gin.H{
				"Code": 0,
				"Info": info,
			})
		})

		privateNN.GET("/getRoomRank", func(ctx *gin.Context) {
			var query RoomRankQuery
			ctx.BindQuery(&query)
			list, err := getRoomRank(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}
			roomInfo, _ := getRoomInfo(query.RoomID)
			ctx.JSON(200, gin.H{
				"Code":        0,
				"List":        list,
				"Name":        roomInfo.Name,
				"EnterPlayer": roomInfo.EnterPlayer,
			})
		})

		privateNN.GET("/getRoomList", func(ctx *gin.Context) {
			var query RoomQuery
			ctx.BindQuery(&query)
			list, total, err := getRoomList(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}
			ctx.JSON(200, gin.H{
				"Code":     0,
				"List":     list,
				"Total":    total,
				"Page":     query.Page,
				"PageSize": query.PageSize,
			})
		})

		privateNN.GET("/getRoomRound", func(ctx *gin.Context) {
			var query RoomRoundQuery
			ctx.BindQuery(&query)
			list, total, err := getRoomRound(&query)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}
			roomInfo, _ := getRoomInfo(query.Room)
			ctx.JSON(200, gin.H{
				"Code":        0,
				"List":        list,
				"EnterPlayer": roomInfo.EnterPlayer,
				"Name":        roomInfo.Name,
				"Total":       total,
				"Page":        query.Page,
				"PageSize":    query.PageSize,
			})
		})

		privateNN.POST("/updateUserRemark", func(ctx *gin.Context) {
			var post MarkUserInfo
			ctx.BindJSON(&post)
			uid, ok := ctx.Get("uid")
			if !ok {
				ctx.AbortWithStatusJSON(401, gin.H{
					"msg": "invalid token",
				})
			}

			remark, err := updateUserRemark(uid.(int64), &post)
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}

			ctx.JSON(200, gin.H{
				"Code": 0,
				"Data": remark,
			})
		})

		privateNN.GET("/getUserRemark", func(ctx *gin.Context) {
			uid, ok := ctx.Get("uid")
			if !ok {
				ctx.AbortWithStatusJSON(401, gin.H{
					"msg": "invalid token",
				})
			}

			expressionList, err := common.GetExpressionList(17)
			remark, err := getUserRemark(uid.(int64))
			if err != nil {
				ctx.JSON(200, gin.H{
					"Code":  1,
					"Error": err.Error(),
				})
				return
			}

			ctx.JSON(200, gin.H{
				"Code":        0,
				"Data":        remark,
				"Expressions": expressionList,
			})
		})
	}

	go r.Run(addr)
}
