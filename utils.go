package jianying

import (
	"strconv"
	"strings"
)

// RGBToFloatRGB converts 0-255 RGB values to 0-1 float values
func RGBToFloatRGB(r, g, b int) []float64 {
	return []float64{
		float64(r) / 255.0,
		float64(g) / 255.0,
		float64(b) / 255.0,
	}
}

// HexToRGB 将十六进制颜色（如 "#FF0000"）转换为 RGB 值 (0-255)
func HexToRGB(hex string) (int, int, int, error) {
	hex = strings.TrimPrefix(hex, "#")
	// 支持3位简写（如 #fff → #ffffff）
	if len(hex) == 3 {
		r, _ := strconv.ParseInt(string(hex[0])+string(hex[0]), 16, 64)
		g, _ := strconv.ParseInt(string(hex[1])+string(hex[1]), 16, 64)
		b, _ := strconv.ParseInt(string(hex[2])+string(hex[2]), 16, 64)
		return int(r), int(g), int(b), nil
	}
	if len(hex) == 6 {
		r, _ := strconv.ParseInt(hex[0:2], 16, 64)
		g, _ := strconv.ParseInt(hex[2:4], 16, 64)
		b, _ := strconv.ParseInt(hex[4:6], 16, 64)
		return int(r), int(g), int(b), nil
	}
	if len(hex) == 8 {
		r, _ := strconv.ParseInt(hex[0:2], 16, 64)
		g, _ := strconv.ParseInt(hex[2:4], 16, 64)
		b, _ := strconv.ParseInt(hex[4:6], 16, 64)
		// alpha ignored for now
		return int(r), int(g), int(b), nil
	}
	return 0, 0, 0, nil
}

// HexToFloatRGB 将十六进制颜色转换为浮点 RGB 值 (0-1)
func HexToFloatRGB(hex string) ([]float64, error) {
	r, g, b, err := HexToRGB(hex)
	if err != nil {
		return nil, err
	}
	return RGBToFloatRGB(r, g, b), nil
}

// MinInt 返回两个整数中的最小值
func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MaxInt 返回两个整数中的最大值
func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// MinInt64 returns the minimum of two int64 values
func MinInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// MaxInt64 returns the maximum of two int64 values
func MaxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// ClampFloat64 将 float64 值限制在最小值和最大值之间
func ClampFloat64(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// MapRange maps a value from one range to another
func MapRange(value, inMin, inMax, outMin, outMax float64) float64 {
	return (value-inMin)/(inMax-inMin)*(outMax-outMin) + outMin
}
