package redis_data

import (
	"context"
	"fmt"
	"server/utilities"
	"time"

	"github.com/name5566/leaf/log"
)

// GetPayDomainName 获取支付域名 / IM App Key
// 对应 Lua: function RedisCahche.GetPayDomainName(sSubKey)
func GetPayDomainName(subKey string) string {
	key := "IMAppWebKey"

	// 从本地缓存获取
	if cacheVal := GetChacheHash(key, subKey); cacheVal != nil {
		if s, ok := cacheVal.(string); ok {
			log.Debug("GetPayDomainName 命中本地缓存: %s", s)
			return s
		}
	}

	client := utilities.SingletonRedis()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	//  查询 Redis
	val, err := client.HGet(ctx, key, subKey).Result()
	if err != nil {
		log.Debug("My: GetPayDomainName Redis IMAppWebKey ->%s ERROR: %v", subKey, err)
		return ""
	}

	// 保存到本地缓存
	SetChacheHash(key, subKey, val)

	return val
}

// GetHelpUI 获取帮助界面内容
func GetHelpUI(groupId int) (string, error) {
	client := utilities.SingletonRedis()

	// 构造 Redis Key
	key := fmt.Sprintf("HelpUI:Group_%d", groupId)
	defaultKey := "HelpUI:Default"

	// 1. 尝试从本地缓存获取
	// 使用空字符串作为 subKey 来模拟简单 Key-Value 缓存
	if cacheVal := GetChacheHash(key, ""); cacheVal != nil {
		if s, ok := cacheVal.(string); ok {
			return s, nil
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 2. 查询 Redis (尝试获取特定群组的 UI)
	val, err := client.Get(ctx, key).Result()
	
	// 如果特定 key 不存在或出错，尝试获取默认 key
	// 注意：Redis Get 返回 redis.Nil 表示 key 不存在
	if err != nil || val == "" {
		// log.Debug("My: GetHelpUI Key %s not found or error, trying default...", key)
		val, err = client.Get(ctx, defaultKey).Result()
		if err != nil {
			log.Debug("My: GetHelpUI Default Key %s Error: %v", defaultKey, err)
			return "", err
		}
	}

	// 3. 保存到本地缓存
	// 无论获取的是特定值还是默认值，都缓存在请求的 key 下
	SetChacheHash(key, "", val)

	return val, nil
}

// GetExtraConfigureInfo 获取后台配置(金币是否带单位)
func GetExtraConfigureInfo(groupId int) string {
	key := "ExtraConfigureInfo"
	subKey := fmt.Sprintf("nGroupId_%d", groupId)

	// 从本地缓存获取
	if cacheVal := GetChacheHash(key, subKey); cacheVal != nil {
		if s, ok := cacheVal.(string); ok {
			log.Debug("GetExtraConfigureInfo 命中本地缓存: %s", s)
			return s
		}
	}

	client := utilities.SingletonRedis()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 查询 Redis
	val, err := client.HGet(ctx, key, subKey).Result()
	if err != nil {
		log.Debug("My: GetExtraConfigureInfo ExtraConfigureInfo -> nGroupId_%d ERROR: %v", groupId, err)
		return ""
	}

	// 保存到本地缓存
	SetChacheHash(key, subKey, val)

	return val
}
