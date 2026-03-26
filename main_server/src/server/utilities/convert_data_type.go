package utilities

func IntToPointerInt32(i int) *int32 {    // 辅助函数，将 int 转换为 *int32
	var p int32 = int32(i)

	return &p
}

func Int32PointerToInt(i *int32) int {
	return int(*i)
}

// 处理GORM指针空数据
func PtrValue[T any](ptr *T, defaultVal T) T {
    if ptr == nil {
        return defaultVal
    }
    return *ptr
}
// PtrValueOrZero 安全解引用指针，如果为 nil 则返回零值
func PtrValueOrZero[T any](ptr *T) T {
    if ptr == nil {
        var zero T
        return zero
    }
    return *ptr
}