package utils

import "time"

// DaysDiffCeil 计算两个时间相差的天数，不足一天按一天算
// 如果结束时间早于开始时间，返回 0
func DaysDiffCeil(start, end time.Time) int {
	if end.Before(start) {
		return 0
	}

	duration := end.Sub(start)
	days := int(duration.Hours() / 24)

	if duration.Hours() > float64(days*24) {
		days++ // 不足一天算一天
	}

	if days == 0 {
		days = 1 // 最小值 1 天
	}

	return days
}
