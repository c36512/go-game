package internal

import (
	"github.com/name5566/leaf/log"
	"net/http"
	"github.com/gin-gonic/gin"
	"server/conf"
	"server/msg"
)

func Index() {
	HttpPort := conf.Server.HttpPort

	// 创建 Gin 路由引擎
	r := gin.Default()

	// 首页路由
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "欢迎使用 Gin Web 应用",
			"version": "1.0.0",
		})
	})

	// 大厅的路由
	r.GET("/lobby", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": &msg.LogonRsp{
				NResult: int_to_int32_pointer(1),
				NLastClubId: int_to_int32_pointer(123),
				TExtraConfigureInfo: string_pointer(`{"金币":100}`),
			},
		})
	})

	log.Debug("My: 启动 HTTP 服务")

	// 启动 HTTP 服务
	r.Run(":" + HttpPort)
}

// 辅助函数，将 int 转换为 *int32
func int_to_int32_pointer(i int) *int32 {
	var p int32 = int32(i)

	return &p
}

// 辅助函数，将 string 转换为 *string
func string_pointer(s string) *string {
    return &s
}