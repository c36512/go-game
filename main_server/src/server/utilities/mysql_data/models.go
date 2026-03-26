package mysql_data

// ShopListDB 数据库查询结果映射 - 对应 DJH_WebDB.Group 表
type ShopListDB struct {
	Id          int    `gorm:"column:Id;primaryKey"`
	GroupId     int    `gorm:"column:GroupId"`
	ParentId    int    `gorm:"column:ParentId"`
	ChannelMark string `gorm:"column:ChannelMark"`
	TgLink      string `gorm:"column:TgLink"`
}

// TableName 指定表名
func (ShopListDB) TableName() string {
	return "DJH_WebDB.Group"
}

// GameItemDB 游戏列表数据库查询结果映射
type GameItemDB struct {
	GameId      int    `gorm:"column:GameId"`      // 游戏ID
	GameOrder   int    `gorm:"column:GameOrder"`   // 排序位置
	GameStatus  int    `gorm:"column:GameStatus"`  // 游戏状态: 0默认 1热门 2最新 3即将开启 4正在维护
	IconUrl     string `gorm:"column:IconUrl"`     // 图标地址
	GamePath    string `gorm:"column:GamePath"`    // 游戏路径
	Version     string `gorm:"column:Version"`     // 版本号
	ZipFilePath string `gorm:"column:ZipFilePath"` // 压缩包地址
	MD5FilePath string `gorm:"column:MD5FilePath"` // MD5文件地址
	GroupId     int    `gorm:"column:GroupId"`     // 组ID
	Platform    string `gorm:"column:Platform"`    // 平台
	CUPGroupID  string `gorm:"column:CUPGroupID"`  // Config_Update_Package的组ID
}
	