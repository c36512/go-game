package utils

import (
	"fmt"
	"sync"
)

// ==========================
// NamedPool
// ==========================
// 1. 按名字管理不同类型对象的池
// 2. 自动初始化
// 3. 并发安全
// 4. 可存任意对象类型
// ==========================

// Factory 定义对象生成函数
type Factory func() any

// NamedPool 管理不同名称的对象池
type NamedPool struct {
	mu        sync.RWMutex
	pools     map[string]*sync.Pool
	factories map[string]Factory
}

var NPool *NamedPool

func init() {
	NPool = newNamedPool()
}

// newNamedPool 创建 NamedPool
func newNamedPool() *NamedPool {
	return &NamedPool{
		pools:     make(map[string]*sync.Pool),
		factories: make(map[string]Factory),
	}
}

// Register 注册对象类型和生成函数
func (np *NamedPool) Register(name string, f Factory) {
	np.mu.Lock()
	defer np.mu.Unlock()

	if _, ok := np.pools[name]; ok {
		panic(fmt.Sprintf("NamedPool: duplicated registration for name %s", name))
	}

	np.factories[name] = f
	np.pools[name] = &sync.Pool{
		New: f,
	}
}

// Get 获取对象，如果池为空则自动生成
func (np *NamedPool) Get(name string) any {
	np.mu.RLock()
	p, ok := np.pools[name]
	np.mu.RUnlock()

	if !ok {
		// 自动初始化
		np.mu.Lock()
		if p2, ok2 := np.pools[name]; ok2 {
			p = p2
		} else {
			factory, ok3 := np.factories[name]
			if !ok3 {
				panic(fmt.Sprintf("NamedPool: no factory registered for name %s", name))
			}
			p = &sync.Pool{New: factory}
			np.pools[name] = p
		}
		np.mu.Unlock()
	}

	return p.Get()
}

// Put 归还对象
func (np *NamedPool) Put(name string, obj any) {
	np.mu.RLock()
	p, ok := np.pools[name]
	np.mu.RUnlock()

	if !ok {
		panic(fmt.Sprintf("NamedPool: no pool found for name %s", name))
	}

	p.Put(obj)
}

// Exists 判断池是否存在
func (np *NamedPool) Exists(name string) bool {
	np.mu.RLock()
	defer np.mu.RUnlock()
	_, ok := np.pools[name]
	return ok
}

// Range 遍历所有池（调试用）
func (np *NamedPool) Range(fn func(name string, pool *sync.Pool) bool) {
	np.mu.RLock()
	defer np.mu.RUnlock()
	for k, v := range np.pools {
		if !fn(k, v) {
			break
		}
	}
}
