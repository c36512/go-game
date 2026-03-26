package managers

import (
	"server/utilities/mysql_data"

	"github.com/name5566/leaf/log"
)

// ShopItem 店铺信息结构体（业务逻辑结构）
type ShopItem struct {
	ShopId   int    // 店铺ID（渠道）
	GroupId  int    // 组ID
	SubStore int    // 分店
	Channel  string // 渠道标识
}

// loadShopList 从数据库加载店铺列表（内部函数，不加锁）
func loadShopList() {
	rows, err := mysql_data.QueryShopList()
	if err != nil {
		log.Error("My: [DataManager] LoadShopList 失败: %v", err)
		return
	}

	// 用于记录不重复的 GroupId
	groupIdMap := make(map[int]bool)
	shops := make([]ShopItem, 0, len(rows))

	// 转换 DB 结构体为业务结构体
	for _, row := range rows {
		item := ShopItem{
			ShopId:   row.Id,
			GroupId:  row.GroupId,
			SubStore: row.ParentId,
			Channel:  row.TgLink,
		}
		shops = append(shops, item)
		groupIdMap[row.GroupId] = true
	}

	// 更新全局变量
	shopList = shops

	// 更新组ID列表
	groups := make([]int, 0, len(groupIdMap))
	for groupId := range groupIdMap {
		groups = append(groups, groupId)
	}
	groupList = groups

	log.Debug("My: [DataManager] 店铺列表加载完成，共 %d 个店铺，%d 个分组", len(shopList), len(groupList))
}

// ==================== 店铺相关查询函数 ====================

// GetGroupIdByShopId 根据店铺ID获取组ID
func GetGroupIdByShopId(shopId int) int {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	for _, item := range shopList {
		if item.ShopId == shopId {
			return item.GroupId
		}
	}
	return -1
}

// GetShopItem 根据店铺ID获取完整的店铺配置
func GetShopItem(shopId int) *ShopItem {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	for _, item := range shopList {
		if item.ShopId == shopId {
			copyItem := item
			return &copyItem
		}
	}
	return nil
}

// GetSubStoreByShopId 根据店铺ID获取分店ID
func GetSubStoreByShopId(shopId int) int {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	for _, item := range shopList {
		if item.ShopId == shopId {
			return item.SubStore
		}
	}
	return 2
}

// GetShopIdByStoreChannel 根据分店和渠道获取店铺ID
func GetShopIdByStoreChannel(subStore int, channel string) int {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	for _, item := range shopList {
		if item.SubStore == subStore && item.Channel == channel {
			return item.ShopId
		}
	}
	return 0
}

// GetGroupList 获取所有组ID列表的副本
func GetGroupList() []int {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	result := make([]int, len(groupList))
	copy(result, groupList)
	return result
}

// GetShopList 获取所有店铺列表的副本
func GetShopList() []ShopItem {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	result := make([]ShopItem, len(shopList))
	copy(result, shopList)
	return result
}
