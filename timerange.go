package jianying

import (
	"strconv"
	"strings"
)

// SEC 一秒的微秒数 / One second in microseconds
const SEC int64 = 1000000

// Timerange 时间范围，包含起始时间和时长(微秒) / Time range with start time and duration in microseconds
type Timerange struct {
	Start    int64 `json:"start"`
	Duration int64 `json:"duration"`
}

// NewTimerange 创建新的时间范围 / Creates a new Timerange
func NewTimerange(start, duration int64) *Timerange {
	return &Timerange{
		Start:    start,
		Duration: duration,
	}
}

// End 返回结束时间(微秒) / Returns the end time in microseconds
func (t *Timerange) End() int64 {
	return t.Start + t.Duration
}

// Overlaps 判断是否与另一个时间范围重叠 / Checks if this timerange overlaps with another
func (t *Timerange) Overlaps(other *Timerange) bool {
	return !(t.End() <= other.Start || other.End() <= t.Start)
}

// ExportJSON 导出为JSON / Exports the timerange as JSON
func (t *Timerange) ExportJSON() map[string]int64 {
	return map[string]int64{
		"start":    t.Start,
		"duration": t.Duration,
	}
}

// Tim 将时间字符串转换为微秒 / Converts a time string to microseconds
// 支持格式: "1h52m3s", "0.15s", "-1.5s" 等 / Supports formats like "1h52m3s", "0.15s", "-1.5s"
// 也接受int64或float64值 / Also accepts int64 or float64 values directly
func Tim(input interface{}) int64 {
	switch v := input.(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case string:
		return parseTimeString(v)
	default:
		return 0
	}
}

// parseTimeString 解析时间字符串(如"1h52m3s")为微秒 / Parses a time string like "1h52m3s" to microseconds
func parseTimeString(s string) int64 {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0
	}

	sign := int64(1)
	if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	}

	var total float64

	// 解析小时 / Parse hours
	if idx := strings.Index(s, "h"); idx != -1 {
		val, _ := strconv.ParseFloat(s[:idx], 64)
		total += val * float64(3600*SEC)
		s = s[idx+1:]
	}

	// 解析分钟 / Parse minutes
	if idx := strings.Index(s, "m"); idx != -1 {
		val, _ := strconv.ParseFloat(s[:idx], 64)
		total += val * float64(60*SEC)
		s = s[idx+1:]
	}

	// 解析秒 / Parse seconds
	if idx := strings.Index(s, "s"); idx != -1 {
		val, _ := strconv.ParseFloat(s[:idx], 64)
		total += val * float64(SEC)
	}

	return int64(total) * sign
}

// Trange 便捷函数，从时间字符串或int64值创建Timerange / Convenience function to create a Timerange from time strings or int64 values
// 注意: duration是长度，不是结束时间 / Note: duration is the length, not the end time
func Trange(start, duration interface{}) *Timerange {
	return NewTimerange(Tim(start), Tim(duration))
}

// ParseSRTTimestamp 解析SRT时间戳字符串为微秒 / Parses an SRT timestamp string to microseconds
// 格式: "00:00:00,000" / Format: "00:00:00,000"
func ParseSRTTimestamp(timestamp string) int64 {
	// 按毫秒分隔符拆分 / Split by comma for milliseconds
	parts := strings.Split(timestamp, ",")
	if len(parts) != 2 {
		return 0
	}

	msStr := parts[1]
	timeParts := strings.Split(parts[0], ":")
	if len(timeParts) != 3 {
		return 0
	}

	hours, _ := strconv.ParseInt(timeParts[0], 10, 64)
	minutes, _ := strconv.ParseInt(timeParts[1], 10, 64)
	seconds, _ := strconv.ParseInt(timeParts[2], 10, 64)
	ms, _ := strconv.ParseInt(msStr, 10, 64)

	return hours*3600*SEC + minutes*60*SEC + seconds*SEC + ms*1000
}

// FormatDuration 将微秒格式化为可读时长字符串 / Formats microseconds to a human-readable duration string
func FormatDuration(us int64) string {
	seconds := float64(us) / float64(SEC)
	if seconds < 60 {
		return strconv.FormatFloat(seconds, 'f', 2, 64) + "s"
	}
	minutes := int(seconds) / 60
	secs := seconds - float64(minutes*60)
	if minutes < 60 {
		return strconv.Itoa(minutes) + "m" + strconv.FormatFloat(secs, 'f', 2, 64) + "s"
	}
	hours := minutes / 60
	mins := minutes % 60
	return strconv.Itoa(hours) + "h" + strconv.Itoa(mins) + "m" + strconv.FormatFloat(secs, 'f', 2, 64) + "s"
}
