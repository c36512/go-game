package main

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Gorm() *gorm.DB {
	db, err := gorm.Open(mysql.Open("root:root@123@tcp(127.0.0.1:3306)/accounts?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	return db
}
