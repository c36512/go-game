package network

import (
	"sync"
	"time"

	"github.com/spf13/viper"
)

/*
	IP 级限流：
	- 用于挡脚本 / 扫接口
	- 只在 WS 建连阶段使用
*/

type ipLimiter struct {
	rate   int
	burst  int
	tokens int
	last   time.Time
}

func NewIPLimiter(rate, burst int) *ipLimiter {
	return &ipLimiter{
		rate:   rate,
		burst:  burst,
		tokens: burst,
		last:   time.Now(),
	}
}

func (l *ipLimiter) allow() bool {
	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()

	l.tokens += int(elapsed * float64(l.rate))
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	l.last = now

	if l.tokens > 0 {
		l.tokens--
		return true
	}
	return false
}

// 全局 IP -> limiter
var ipLimiters sync.Map // map[string]*ipLimiter

// AllowIP 对外导出的唯一接口
func AllowIP(ip string) bool {
	lim, _ := ipLimiters.LoadOrStore(ip, NewIPLimiter(viper.GetInt("ip_limiter.rate"), viper.GetInt("ip_limiter.burst")))
	return lim.(*ipLimiter).allow()
}
