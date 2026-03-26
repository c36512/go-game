package internal

import (
	"fmt"
	"server/agent_flow/agent_scheduler/global"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Gorm() *gorm.DB {
	db, err := gorm.Open(mysql.Open(global.CONFIG.Mysql), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	return db
}

func CloseMysql(db *gorm.DB) {
	dbp, err := db.DB()
	if err != nil {
		global.LOG.Error(err.Error())
		return
	}
	dbp.Close()
}
func InitDB() {
	//连接接主库
	global.DB = Gorm() // gorm连接数据库
	fmt.Println("agent_mobile gorm连接数据库完成")
	//连接其他数据库列表
	DBList()
	fmt.Println("agent_mobile 连接其他数据库列表完成")
}
