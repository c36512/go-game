package niuniu

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/spf13/viper"
)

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

func StartWeb() {
	r := gin.Default()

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

	r.Run(viper.GetString("web.addr"))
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
