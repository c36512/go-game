package mysql_data

import (
	"server/utilities"

	"github.com/name5566/leaf/log"
)

// QueryGameList 从数据库查询所有游戏列表（只返回数据，不存储）
func QueryGameList() ([]GameItemDB, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryGameList 失败，数据库连接为空")
		return nil, nil
	}

	var rows []GameItemDB

	// 使用 GORM 链式调用
	result := db.Table("DJH_PlatformDB.Config_GameList AS GL").
		Select(`
			GL.GameId,
			GL.GroupId,
			GL.GameOrder,
			GL.IconUrl,
			GL.GamePath,
			CUP.Version AS Version,
			CUP.ZipFilePath AS ZipFilePath,
			CUP.MD5FilePath AS MD5FilePath,
			CUP.Platform AS Platform,
			CUP.GroupID AS CUPGroupID,
			CASE WHEN (M.GameStatus = 0 OR M.GameStatus IS NULL) THEN GL.GameStatus ELSE M.GameStatus END AS GameStatus
		`).
		Joins("LEFT JOIN DJH_PlatformDB.Config_Game_ServType AS ST ON GL.GameId = ST.GameId").
		Joins("LEFT JOIN DJH_PlatformDB.Config_GameStatus_Master AS M ON M.ServerType = ST.ServerType").
		Joins("LEFT JOIN DJH_WebDB.Config_Update_Package AS CUP ON CUP.GameCode = GL.GamePath AND CUP.GroupID = GL.GroupId").
		Where("GL.IsEnable = ?", 1).
		Order("GL.GroupId, GL.GameOrder").
		Find(&rows)

	if result.Error != nil {
		log.Error("My: QueryGameList 查询失败: %v", result.Error)
		return nil, result.Error
	}
	
	log.Debug("My: QueryGameList 查询到 %d 条游戏记录", len(rows))
	return rows, nil
}