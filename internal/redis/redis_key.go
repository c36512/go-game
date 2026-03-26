package redis

import "fmt"

// 获取房间在哪个服务器上
func GetNiuNiuRoomKey(roomId string) string {
	return fmt.Sprintf("game:niuniu:room:%v", roomId)
}
