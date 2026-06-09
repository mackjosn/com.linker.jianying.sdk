package jianying

import (
	"github.com/google/uuid"
)

// MaskType 蒙版类型元数据 / Mask type metadata
type MaskType struct {
	Name               string  `json:"name"`
	ResourceType       string  `json:"resource_type"`
	ResourceID         string  `json:"resource_id"`
	EffectID           string  `json:"effect_id"`
	MD5                string  `json:"md5"`
	DefaultAspectRatio float64 `json:"default_aspect_ratio"`
}

// Mask 蒙版素材 / Mask material
type Mask struct {
	GlobalID     string  `json:"id"`
	Name         string  `json:"name"`
	ResourceType string  `json:"resource_type"`
	ResourceID   string  `json:"resource_id"`
	CenterX      float64 `json:"center_x"`
	CenterY      float64 `json:"center_y"`
	Width        float64 `json:"width"`
	Height       float64 `json:"height"`
	AspectRatio  float64 `json:"aspect_ratio"`
	Rotation     float64 `json:"rotation"`
	Invert       bool    `json:"invert"`
	Feather      float64 `json:"feather"`
	RoundCorner  float64 `json:"round_corner"`
}

// MaskOptions 创建蒙版的可选参数 / Optional parameters for creating a mask
type MaskOptions struct {
	CenterX     float64 // 中心X坐标 / Center X
	CenterY     float64 // 中心Y坐标 / Center Y
	Width       float64 // 宽度 / Width
	Height      float64 // 高度 / Height
	Rotation    float64 // 旋转角度 / Rotation
	Invert      bool    // 是否反转 / Invert
	Feather     float64 // 羽化值 / Feather
	RoundCorner float64 // 圆角 / Round corner
}

// NewMask 创建蒙版 / Creates a new Mask
func NewMask(maskType *MaskType, materialWidth, materialHeight int, opts *MaskOptions) *Mask {
	if opts == nil {
		opts = &MaskOptions{
			CenterX:     0.0,
			CenterY:     0.0,
			Width:       0.5 * maskType.DefaultAspectRatio,
			Height:      0.5,
			Rotation:    0.0,
			Invert:      false,
			Feather:     0.0,
			RoundCorner: 0.0,
		}
	}

	return &Mask{
		GlobalID:     uuid.New().String(),
		Name:         maskType.Name,
		ResourceType: maskType.ResourceType,
		ResourceID:   maskType.ResourceID,
		CenterX:      opts.CenterX / (float64(materialWidth) / 2),
		CenterY:      opts.CenterY / (float64(materialHeight) / 2),
		Width:        opts.Width,
		Height:       opts.Height,
		AspectRatio:  maskType.DefaultAspectRatio,
		Rotation:     opts.Rotation,
		Invert:       opts.Invert,
		Feather:      opts.Feather / 100.0,
		RoundCorner:  opts.RoundCorner / 100.0,
	}
}

// ExportJSON 导出蒙版为JSON / Exports the mask as JSON
func (m *Mask) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"config": map[string]interface{}{
			"aspectRatio": m.AspectRatio,
			"centerX":     m.CenterX,
			"centerY":     m.CenterY,
			"feather":     m.Feather,
			"height":      m.Height,
			"invert":      m.Invert,
			"rotation":    m.Rotation,
			"roundCorner": m.RoundCorner,
			"width":       m.Width,
		},
		"id":            m.GlobalID,
		"name":          m.Name,
		"platform":      "all",
		"position_info": "",
		"resource_type": m.ResourceType,
		"resource_id":   m.ResourceID,
		"type":          "mask",
	}
}

// MixModeType 混合模式类型元数据 / Mix/blend mode type metadata
type MixModeType struct {
	Name       string `json:"name"`
	ResourceID string `json:"resource_id"`
	EffectID   string `json:"effect_id"`
	MD5        string `json:"md5"`
	IsVIP      bool   `json:"is_vip"`
}

// MixMode 视频混合/叠加模式 / Video blend/mix mode
type MixMode struct {
	GlobalID    string `json:"id"`
	Name        string `json:"name"`
	EffectID    string `json:"effect_id"`
	ResourceID  string `json:"resource_id"`
	ApplyTarget int    `json:"apply_target_type"`
}

// NewMixMode 创建混合模式 / Creates a new MixMode
func NewMixMode(mixModeType *MixModeType) *MixMode {
	return &MixMode{
		GlobalID:    uuid.New().String(),
		Name:        mixModeType.Name,
		EffectID:    mixModeType.EffectID,
		ResourceID:  mixModeType.ResourceID,
		ApplyTarget: 0,
	}
}

// ExportJSON 导出混合模式为JSON / Exports the mix mode as JSON
func (m *MixMode) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"type":              "mix_mode",
		"name":              m.Name,
		"effect_id":         m.EffectID,
		"resource_id":       m.ResourceID,
		"value":             1.0,
		"apply_target_type": m.ApplyTarget,
		"platform":          "all",
		"source_platform":   0,
		"category_id":       "",
		"category_name":     "",
		"sub_type":          "none",
		"time_range":        nil,
		"id":                m.GlobalID,
	}
}

// BackgroundFilling 视频片段的背景填充 / Background filling for video segments
type BackgroundFilling struct {
	GlobalID string  `json:"id"`
	FillType string  `json:"type"`
	Blur     float64 `json:"blur"`
	Color    string  `json:"color"`
}

// NewBackgroundFilling 创建背景填充 / Creates a new BackgroundFilling
func NewBackgroundFilling(fillType string, blur float64, color string) *BackgroundFilling {
	t := "canvas_blur"
	if fillType == "color" {
		t = "canvas_color"
	}
	return &BackgroundFilling{
		GlobalID: uuid.New().String(),
		FillType: t,
		Blur:     blur,
		Color:    color,
	}
}

// ExportJSON 导出背景填充为JSON / Exports the background filling as JSON
func (b *BackgroundFilling) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"id":               b.GlobalID,
		"type":             b.FillType,
		"blur":             b.Blur,
		"color":            b.Color,
		"source_platform":  0,
	}
}
