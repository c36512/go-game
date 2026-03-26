package managers

import (
	"server/msg"
	"server/utilities/mysql_data"

	"github.com/name5566/leaf/log"
	"google.golang.org/protobuf/proto"
)

// loadGameList 从数据库加载所有游戏列表（内部函数，不加锁）
func loadGameList() {
	rows, err := mysql_data.QueryGameList()
	if err != nil {
		log.Error("My: [DataManager] LoadGameList 失败: %v", err)
		return
	}

	// 清空旧数据
	gameGroupList = make(map[int][]*msg.GameListNotify_GameItem)
	gameList = make([]*msg.GameListNotify_GameItem, 0, len(rows))

	// 在内存中按 GroupId 分组，转换 DB 结构体为 protobuf 消息
	for _, row := range rows {
		item := &msg.GameListNotify_GameItem{
			NGameId:      proto.Int32(int32(row.GameId)),
			NGameOrder:   proto.Int32(int32(row.GameOrder)),
			NGameStatus:  proto.Int32(int32(row.GameStatus)),
			SIconUrl:     proto.String(row.IconUrl),
			SGamePath:    proto.String(row.GamePath),
			SVersion:     proto.String(row.Version),
			SZipFilePath: proto.String(row.ZipFilePath),
			SMD5FilePath: proto.String(row.MD5FilePath),
		}

		// 按 GroupId 分组存储
		gameGroupList[row.GroupId] = append(gameGroupList[row.GroupId], item)

		// 同时添加到全局列表
		gameList = append(gameList, item)
	}

	log.Debug("My: [DataManager] 游戏列表加载完成，共 %d 个组", len(gameGroupList))
}


// ==================== 游戏相关查询函数 ====================

// GetGameListByGroupId 获取指定组ID的游戏列表
func GetGameListByGroupId(groupId int) []*msg.GameListNotify_GameItem {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	if items, ok := gameGroupList[groupId]; ok {
		return items
	}
	return nil
}

// GetAllGameList 获取所有游戏列表
func GetAllGameList() []*msg.GameListNotify_GameItem {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	return gameList
}
