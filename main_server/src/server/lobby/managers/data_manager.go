package managers

import (
	"server/msg"
	"sync"

	"github.com/name5566/leaf/log"
)
var (
	// 全局游戏列表
	gameList []*msg.GameListNotify_GameItem
	// 组ID对应的游戏列表
	gameGroupList = make(map[int][]*msg.GameListNotify_GameItem)
	// 店铺列表
	shopList []ShopItem

	// 用户在线俱乐部缓存 (key: userId, value: clubId)
	userOnlineClubCache = make(map[int]int)
	onlineClubMutex sync.RWMutex

	// 用户俱乐部列表缓存 (key: userId, value: 用户的俱乐部列表)
	userClubListCache = make(map[int][]ClubItem)
	// 组ID列表
	groupList []int
	// 读写锁保护
	rwMutex sync.RWMutex
)

// InitManagerData 服务器启动时初始化游戏数据
func InitManagerData() {
	log.Debug("My: [DataManager] 开始初始化全局游戏数据...")
	rwMutex.Lock()
	defer rwMutex.Unlock()

	go loadShopList()

	go loadGameList()

	log.Debug("My: [DataManager] 全局游戏数据初始化完成")
}

// ==================== 数据重载函数 ====================

func ReloadShopList() {
	rwMutex.Lock()
	defer rwMutex.Unlock()

	log.Debug("My: [DataManager] 开始重新加载店铺列表...")
	loadShopList()
}

func ReloadGameList() {
	rwMutex.Lock()
	defer rwMutex.Unlock()

	log.Debug("My: [DataManager] 开始重新加载游戏列表...")
	loadGameList()
}

func ReloadAll() {
	rwMutex.Lock()
	defer rwMutex.Unlock()

	log.Debug("My: [DataManager] 开始重新加载所有数据...")
	loadShopList()
	loadGameList()
}
