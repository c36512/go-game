package im

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/spf13/viper"
)

// 复用一个 HTTP 客户端，避免每次请求都重新创建连接池。
var httpClient = resty.New()

// getServiceBaseURL 读取 IM 服务基础地址，优先使用 base_url，兼容旧的 host 配置。
func getServiceBaseURL() string {
	baseURL := strings.TrimSpace(viper.GetString("im_service.base_url"))
	if baseURL == "" {
		baseURL = strings.TrimSpace(viper.GetString("im_service.host"))
	}
	if baseURL == "" {
		return ""
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	return strings.TrimRight(baseURL, "/")
}

// getServiceTimeout 读取 IM 服务超时时间，未配置时走默认值。
func getServiceTimeout() time.Duration {
	timeoutMS := viper.GetInt("im_service.timeout_ms")
	if timeoutMS <= 0 {
		timeoutMS = defaultServiceTimeoutMilli
	}
	return time.Duration(timeoutMS) * time.Millisecond
}

// getServiceEndpoint 拼接 IM 服务完整接口地址。
func getServiceEndpoint(path string) (string, error) {
	baseURL := getServiceBaseURL()
	if baseURL == "" {
		return "", errors.New("im service base url not configured")
	}
	return baseURL + "/api/IMServer/" + strings.TrimLeft(path, "/"), nil
}

// doGet 统一封装对 NewPlatform IM 服务的 GET 请求。
func doGet(ctx context.Context, path string, queryParams map[string]string, out any) error {
	endpoint, err := getServiceEndpoint(path)
	if err != nil {
		return err
	}

	if ctx == nil {
		ctx = context.Background()
	}

	// 使用配置中的超时时间包一层 context，避免接口长时间阻塞。
	timeout := getServiceTimeout()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	req := httpClient.R().SetContext(ctx)
	if len(queryParams) > 0 {
		req.SetQueryParams(queryParams)
	}

	resp, err := req.Get(endpoint)
	if err != nil {
		return err
	}
	if resp.IsError() {
		return fmt.Errorf("im service request failed, status=%d, body=%s", resp.StatusCode(), string(resp.Body()))
	}
	if err := json.Unmarshal(resp.Body(), out); err != nil {
		return fmt.Errorf("decode im service response failed: %w", err)
	}
	return nil
}

// CreateRoom 请求 NewPlatform 创建 IM 房。
func CreateRoom(ctx context.Context, creatorUID int64, roomName string) (int64, error) {
	if creatorUID <= 0 {
		return 0, errors.New("invalid creator uid")
	}
	if strings.TrimSpace(roomName) == "" {
		return 0, errors.New("room name is empty")
	}

	var rsp CreateRoomResponse
	err := doGet(ctx, "CreateVoiceVideoRoom", map[string]string{
		"uid":   fmt.Sprintf("%d", creatorUID),
		"tname": roomName,
	}, &rsp)
	if err != nil {
		return 0, err
	}
	if rsp.Code != 200 || rsp.Cid == 0 {
		return 0, fmt.Errorf("create im room failed, code=%d, msg=%s", rsp.Code, rsp.Msg)
	}
	return rsp.Cid, nil
}

// GetRoomToken 请求 NewPlatform 获取 IM 房 token。
func GetRoomToken(ctx context.Context, uid int64, roomName string) (string, error) {
	if uid <= 0 {
		return "", errors.New("invalid uid")
	}
	if strings.TrimSpace(roomName) == "" {
		return "", errors.New("room name is empty")
	}

	var rsp GetRoomTokenResponse
	err := doGet(ctx, "GetVoiceVideoRoomToken", map[string]string{
		"uid":   fmt.Sprintf("%d", uid),
		"tname": roomName,
	}, &rsp)
	if err != nil {
		return "", err
	}
	if rsp.Code != 200 || rsp.Token == "" {
		return "", fmt.Errorf("get im room token failed, code=%d, msg=%s", rsp.Code, rsp.Msg)
	}
	return rsp.Token, nil
}
