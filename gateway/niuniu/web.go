package niuniu

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/spf13/viper"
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

type RoomRoundQuery struct {
	StartTime time.Time
	EndTime   time.Time
	Room      string
	Page      int
	PageSize  int
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(401, gin.H{
				"error": "missing token",
			})
			c.Abort() // 直接终止
			return
		}

		// TODO: 校验 token
		c.Set("uid", 123) // 放上下文

		c.Next()
	}
}

func StartWeb() {
	addr := viper.GetString("web.addr")
	if addr == "" {
		return
	}

	r := gin.Default()
	//r.Use(CORSMiddleware(), AuthMiddleware())

	r.GET("/getPlayerWinLose", func(ctx *gin.Context) {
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

	r.GET("/getRoomList", func(ctx *gin.Context) {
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

	r.GET("/getRoomRound", func(ctx *gin.Context) {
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
		ctx.JSON(200, gin.H{
			"Code":     0,
			"List":     list,
			"Total":    total,
			"Page":     query.Page,
			"PageSize": query.PageSize,
		})
	})

	r.Run(addr)
}

func getRoomRound(query *RoomRoundQuery) (list []*model.NiuNiuRoundInfo, total int64, err error) {
	limit := query.PageSize
	offset := query.PageSize * (query.Page - 1)

	db := NiuNiuDB.Model(&model.NiuNiuRoundInfo{}).Debug()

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

	err = db.Debug().Find(&list).Error
	return
}

func getPlayerWinLose(query *WinLoseQuery) (list []*model.NiuNiuWinLoseInfo, total int64, err error) {
	limit := query.PageSize
	offset := query.PageSize * (query.Page - 1)

	db := NiuNiuDB.Model(&model.NiuNiuWinLoseInfo{}).Debug()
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

	err = db.Debug().Find(&list).Error
	return
}

func getRoomList(query *RoomQuery) (list []*model.NiuNiuRoomInfo, total int64, err error) {
	limit := query.PageSize
	offset := query.PageSize * (query.Page - 1)

	db := NiuNiuDB.Model(&model.NiuNiuRoomInfo{}).Debug()

	db = db.Where("Status != 3")
	if !query.StartTime.IsZero() {
		db = db.Where("CreatedAt >= ?", query.StartTime)
	}

	if !query.EndTime.IsZero() {
		db = db.Where("CreatedAt < ?", query.EndTime)
	}

	db = db.Where("EndAt < Now()")
	db = db.Order("ID DESC")
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Debug().Find(&list).Error
	return
}
