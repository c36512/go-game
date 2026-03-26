package utilities

import (
	"fmt"
	"sync"

	"github.com/name5566/leaf/log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"server/conf"
)

var (
	my_sql_gorm *gorm.DB
	once_my_sql sync.Once
)

func SingletonMySQL() *gorm.DB {    // MySQL 全局客户端单例
	once_my_sql.Do(func() {

		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",    // 构建 DSN 字符串
			conf.Server.MySql.Username,    // MySQL 用户名
			conf.Server.MySql.Password,    // MySQL 密码
			conf.Server.MySql.Host,
			conf.Server.MySql.Port,
			conf.Server.MySql.Database,    // 数据库名称
		)

		var error_my_sql_gorm error

		my_sql_gorm, error_my_sql_gorm = gorm.Open(mysql.Open(dsn), &gorm.Config{    // 连接数据库
			NamingStrategy: schema.NamingStrategy{
				SingularTable: true,    // 使用单数表名
				// NoLowerCase: true,    // 禁用自动转小写，会加下划线
			},
		})

		if error_my_sql_gorm != nil {
			log.Debug("My: SingletonMySQL 连接 MySQL 有错误，error_my_sql_gorm => ", error_my_sql_gorm)

			return
		}

		my_sql_gorm_database, _ := my_sql_gorm.DB()    // 配置连接池
		my_sql_gorm_database.SetMaxIdleConns(50)    // 最大空闲连接数
		my_sql_gorm_database.SetMaxOpenConns(1000)    // 最大打开连接数

	    log.Debug("My: SingletonMySQL 已成功连接 MySQL")

	})

	return my_sql_gorm
}