package common

import (
	"fmt"
	"time"

	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/redis"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

type DBInfo struct {
	Name        string `yaml:"name"`
	User        string `yaml:"user"`
	Password    string `yaml:"password"`
	Address     string `yaml:"address"`
	Database    string `yaml:"database"`
	Config      string `yaml:"config"`
	LogLevel    int    `yaml:"logLevel"`
	MaxOpenConn int    `yaml:"maxOpenConn"`
	MaxIdleConn int    `yaml:"maxIdleConn"`
	MaxLifetime int    `yaml:"maxLifetime"` // seconds
	Enabled     bool   `yaml:"enabled"`
}

type RedisInfo struct {
	Name     string `yaml:"name"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// 获取房间在哪个服务器上
func GetNiuNiuRoomKey(roomId string) string {
	return fmt.Sprintf("game:niuniu:room:%v", roomId)
}

// 该club下有哪些room
func GetNiuNiuClubKey(clubID int32) string {
	return fmt.Sprintf("game:niuniu:club:rooms:%v", clubID)
}

type ClubRoomEvent struct {
	Type   string                 `json:"type"` // room_create / room_update / room_delete
	ClubID int32                  `json:"clubId"`
	RoomID string                 `json:"roomId"`
	Data   map[string]interface{} `json:"-"`
}

func (e *ClubRoomEvent) Key() string {
	return fmt.Sprintf("%v_%v", e.RoomID, e.Type)
}

func getDsn(info *DBInfo) string {
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?%s",
		info.User, info.Password, info.Address, info.Database, info.Config)
}

var DBMap = map[string]*gorm.DB{}
var RedisMap = map[string]*redis.RedisClient{}

func InitRedis(names ...string) {
	var redisList []*RedisInfo
	viper.UnmarshalKey("redis", &redisList)
	for _, v := range redisList {
		if !utils.Contains(names, v.Name) || RedisMap[v.Name] != nil {
			continue
		}
		rds, err := redis.NewRedisClient(&redis.Config{
			Host:     v.Host,
			Port:     v.Port,
			Password: v.Password,
			Db:       v.DB,
		})

		if err != nil {
			logger.Errorf("Connect To Redis Failed, err=%v", err)
			return
		}

		RedisMap[v.Name] = rds
		logger.Infof("Connect To Redis Success, name=%v", v.Name)
	}
}

func InitDB(names ...string) {
	var dbList []*DBInfo
	viper.UnmarshalKey("gorm", &dbList)
	for _, v := range dbList {
		if !utils.Contains(names, v.Name) || DBMap[v.Name] != nil {
			continue
		}

		db, err := gorm.Open(mysql.Open(getDsn(v)), &gorm.Config{
			Logger: gormLogger.Default.LogMode(gormLogger.LogLevel(v.LogLevel)), // 打印 SQL
		})
		if err != nil {
			panic(err)
		}

		sqlDB, _ := db.DB()
		sqlDB.SetMaxOpenConns(v.MaxOpenConn)
		sqlDB.SetMaxIdleConns(v.MaxIdleConn)
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(v.MaxIdleConn))
		DBMap[v.Name] = db
	}

	/*
		if DBMap["niuniu"] != nil {
			sync.OnceFunc(func() {
				DBMap["niuniu"].AutoMigrate(&model.NiuNiuRoundInfo{}, &model.NiuNiuWinLoseInfo{}, &model.NiuNiuRoomInfo{})
			})()
		}
	*/
}
