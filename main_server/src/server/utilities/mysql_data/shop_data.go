package mysql_data

import (
	"server/utilities"

	"github.com/name5566/leaf/log"
)

// QueryShopList 从数据库查询店铺列表（只返回数据，不存储）
func QueryShopList() ([]ShopListDB, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryShopList 失败，数据库连接为空")
		return nil, nil
	}

	var rows []ShopListDB
	result := db.Table("DJH_WebDB.`group`").
		Select("Id, GroupId, ParentId, ChannelMark, TgLink").
		Find(&rows)

	if result.Error != nil {
		log.Error("My: QueryShopList 查询失败: %v", result.Error)
		return nil, result.Error
	}

	log.Debug("My: QueryShopList 查询到 %d 条记录", len(rows))
	return rows, nil
}
