package global

import (
	"server/agent_flow/agent_mobile/config"
	"sync"

	"github.com/name5566/leaf/log"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	CONFIG config.Server
	LOG    *log.Logger
	VP     *viper.Viper
	DB     *gorm.DB
	DBMap  map[string]*gorm.DB
	lock   sync.RWMutex
)

// MustGetGlobalDBByDBName 通过名称获取db 如果不存在则panic
func MustGetGlobalDBByDBName(dbname string) *gorm.DB {
	lock.RLock()
	defer lock.RUnlock()
	db, ok := DBMap[dbname]
	if !ok || db == nil {
		panic("db no init")
	}
	return db
}
