package utils

import "math"

type Float interface {
	~float32 | ~float64
}

// -------- 内部工具 --------

func scale(v float64, n int) (x float64, p float64) {
	p = math.Pow(10, float64(n))
	x = v * p
	return
}

// -------- 舍入算法 --------

// RoundHalfUp 普通四舍五入（5 进 1）
func RoundHalfUp[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	return T(math.Floor(x+0.5) / p)
}

// RoundHalfDown 四舍五舍（5 舍）
func RoundHalfDown[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	return T(math.Ceil(x-0.5) / p)
}

// RoundHalfEven 银行家舍入（5 → 最近的偶数）
func RoundHalfEven[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	return T(math.RoundToEven(x) / p)
}

// RoundHalfAwayFromZero 5 永远远离 0
func RoundHalfAwayFromZero[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	if x >= 0 {
		return T(math.Floor(x+0.5) / p)
	}
	return T(math.Ceil(x-0.5) / p)
}

// RoundHalfTowardZero 5 靠近 0
func RoundHalfTowardZero[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	if x >= 0 {
		return T(math.Ceil(x-0.5) / p)
	}
	return T(math.Floor(x+0.5) / p)
}

// RoundUp 向 +∞ 取整
func RoundUp[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	return T(math.Ceil(x) / p)
}

// RoundDown 向 −∞ 取整
func RoundDown[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	return T(math.Floor(x) / p)
}

// Truncate 直接截断
func Truncate[T Float](v T, n int) T {
	x, p := scale(float64(v), n)
	return T(math.Trunc(x) / p)
}

func RoundN[T Float](v T, n int) T {
	p := math.Pow(10, float64(n))
	return T(math.Round(float64(v)*p) / p)
}

func RoundEvenN[T Float](v T, n int) T {
	p := math.Pow(10, float64(n))
	return T(math.RoundToEven(float64(v)*p) / p)
}
