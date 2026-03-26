package niuniu

import (
	"fmt"
	"time"

	"github.com/liangdas/mqantserver/internal/model"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var NiuNiuDB *gorm.DB

func getDsn() string {
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?%s",
		viper.GetString("gorm.user"), viper.GetString("gorm.password"),
		viper.GetString("gorm.address"), viper.GetString("gorm.database"),
		viper.GetString("gorm.config"))
}

func initDB() {
	if !viper.GetBool("gorm.enabled") {
		return
	}

	db, err := gorm.Open(mysql.Open(getDsn()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.LogLevel(viper.GetInt("gorm.logLevel"))), // 打印 SQL
	})
	if err != nil {
		panic(err)
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(viper.GetInt("gorm.maxOpenConn"))
	sqlDB.SetMaxIdleConns(viper.GetInt("gorm.maxIdleConn"))
	sqlDB.SetConnMaxLifetime(time.Second * time.Duration(viper.GetInt("gorm.maxIdleConn")))

	NiuNiuDB = db

	NiuNiuDB.AutoMigrate(&model.NiuNiuRoundInfo{}, &model.NiuNiuWinLoseInfo{}, &model.NiuNiuRoomInfo{})
}
