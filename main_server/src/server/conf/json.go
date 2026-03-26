package conf

import (
	"os"
	"encoding/json"
	"github.com/name5566/leaf/log"
)

var Server struct {
	LogLevel                string
	LogPath                 string
	WSAddr                  string
	CertFile                string
	KeyFile                 string
	TCPAddr                 string
	MaxConnNum              int
	ConsolePort             int
	ProfilePath             string
	HttpPort                string
	LocalHost               string
	TexasPokerModuleIsRun  bool
	HttpModuleIsRun        bool
	MySql                   StructMySql
	Redis                   StructRedis
	ConsulServiceMainServer StructConsul
	NatsServer              string
}

type StructMySql struct {
	Host     string
	Port     int
	Username string
	Password string
	Database string
}

type StructRedis struct {
	Address  string
	Password string
	Database int
}

type StructConsul struct {
	ServiceName string
	ServicePort int
	Address     string
}

func init() {
	data, err := os.ReadFile("conf/server.json")

	if err != nil {
		log.Fatal("%v", err)
	}
	
	err = json.Unmarshal(data, &Server)

	if err != nil {
		log.Fatal("%v", err)
	}
}