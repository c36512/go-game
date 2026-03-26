package im

const (
	// defaultServiceTimeoutMilli 是 IM 服务 HTTP 请求默认超时时间，单位毫秒。
	defaultServiceTimeoutMilli = 3000
)

// CreateRoomResponse 对应 NewPlatform 创建 IM 房接口的返回。
type CreateRoomResponse struct {
	// NewPlatform 返回码，约定 200 为成功。
	Code int `json:"code"`
	// NewPlatform 生成的 IM 房 cid。
	Cid int64 `json:"cid"`
	// NewPlatform 返回的提示信息。
	Msg string `json:"msg"`
}

// GetRoomTokenResponse 对应 NewPlatform 获取 IM token 接口的返回。
type GetRoomTokenResponse struct {
	// NewPlatform 返回码，约定 200 为成功。
	Code int `json:"code"`
	// 玩家进入 IM 房时使用的 token。
	Token string `json:"token"`
	// NewPlatform 返回的提示信息。
	Msg string `json:"msg"`
}
