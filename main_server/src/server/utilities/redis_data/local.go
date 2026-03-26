package redis_data

import (
	"math/rand"
	"sync"
	"time"
)

var (
	MinCacheTime = 60
	MaxCacheTime = 120
)

// CacheItem 缓存项
type CacheItem struct {
	Data       interface{}
	CachedTime time.Time
	Duration   time.Duration
}

// LocalCache 本地缓存结构
type LocalCache struct {
	sync.RWMutex
	items map[string]map[string]*CacheItem
}

var (
	localCache = &LocalCache{
		items: make(map[string]map[string]*CacheItem),
	}
)

// GetChacheHash 获取本地缓存
func GetChacheHash(key, subKey string) interface{} {
	localCache.RLock()

	if subMap, ok := localCache.items[key]; ok {
		if item, ok := subMap[subKey]; ok {
			if time.Since(item.CachedTime) < item.Duration {
				val := item.Data
				localCache.RUnlock() 
				return val
			}

			localCache.RUnlock()
			localCache.Lock()

			// 检查缓存是否过期,过期删除,释放内存
			if subMap, ok := localCache.items[key]; ok {
				if item, ok := subMap[subKey]; ok {
					if time.Since(item.CachedTime) >= item.Duration {
						delete(subMap, subKey) // 安全删除
						if len(subMap) == 0 {
							delete(localCache.items, key)
						}
					}
				}
			}
			localCache.Unlock()
			return nil
		}
	}
	
	localCache.RUnlock() // 未命中，释放读锁
	return nil
}

// SetChacheHash 设置本地缓存
func SetChacheHash(key, subKey string, data interface{}) {
	localCache.Lock()
	defer localCache.Unlock()

	if _, ok := localCache.items[key]; !ok {
		localCache.items[key] = make(map[string]*CacheItem)
	}

	// 随机时间刷新
	randomSeconds := rand.Intn(MaxCacheTime - MinCacheTime + 1) + MinCacheTime
	duration := time.Duration(randomSeconds) * time.Second

	localCache.items[key][subKey] = &CacheItem{
		Data:       data,
		CachedTime: time.Now(),
		Duration:   duration,
	}
}
