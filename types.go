package jianying

// TrackType 轨道类型
type TrackType string

const (
	TrackTypeVideo   TrackType = "video"   // 视频轨道
	TrackTypeAudio   TrackType = "audio"   // 音频轨道
	TrackTypeEffect  TrackType = "effect"  // 特效轨道
	TrackTypeFilter  TrackType = "filter"  // 滤镜轨道
	TrackTypeSticker TrackType = "sticker" // 贴纸轨道
	TrackTypeText    TrackType = "text"    // 文本轨道
)

// TrackMeta 轨道元数据
type TrackMeta struct {
	RenderIndex int  // 渲染索引
	AllowModify bool // 是否允许修改
}

// GetTrackMeta 返回轨道类型的元数据
func GetTrackMeta(t TrackType) TrackMeta {
	switch t {
	case TrackTypeVideo:
		return TrackMeta{RenderIndex: 0, AllowModify: true}
	case TrackTypeAudio:
		return TrackMeta{RenderIndex: 0, AllowModify: true}
	case TrackTypeEffect:
		return TrackMeta{RenderIndex: 10000, AllowModify: false}
	case TrackTypeFilter:
		return TrackMeta{RenderIndex: 11000, AllowModify: false}
	case TrackTypeSticker:
		return TrackMeta{RenderIndex: 14000, AllowModify: false}
	case TrackTypeText:
		return TrackMeta{RenderIndex: 15000, AllowModify: true}
	default:
		return TrackMeta{RenderIndex: 0, AllowModify: false}
	}
}

// MaterialType 素材类型 (video 或 photo)
type MaterialType string

const (
	MaterialTypeVideo MaterialType = "video" // 视频
	MaterialTypePhoto MaterialType = "photo" // 图片
)

// Speed 播放速度设置
type Speed struct {
	ID    string  `json:"id"`
	Speed float64 `json:"speed"`
}

// NewSpeed 创建速度设置
func NewSpeed(id string, speed float64) *Speed {
	return &Speed{
		ID:    id,
		Speed: speed,
	}
}

// ExportJSON 导出速度设置为 JSON
func (s *Speed) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"curve_speed": nil,
		"id":          s.ID,
		"mode":        0,
		"speed":       s.Speed,
		"type":        "speed",
	}
}
