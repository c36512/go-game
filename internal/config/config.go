package config

import (
	"log"

	"github.com/spf13/viper"
)

func InitConfig(path string) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Read config file error: %v", err)
	}
}
