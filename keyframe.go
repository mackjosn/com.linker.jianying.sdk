package jianying

import (
	"github.com/google/uuid"
)

// Keyframe 关键帧点 / Keyframe point
type Keyframe struct {
	KFID       string    `json:"id"`
	TimeOffset int64     `json:"time_offset"`
	Values     []float64 `json:"values"`
}

// NewKeyframe 创建关键帧 / Creates a new Keyframe
func NewKeyframe(timeOffset int64, value float64) *Keyframe {
	return &Keyframe{
		KFID:       uuid.New().String(),
		TimeOffset: timeOffset,
		Values:     []float64{value},
	}
}

// ExportJSON 导出关键帧为JSON / Exports the keyframe as JSON
func (k *Keyframe) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"curveType":     "Line",
		"graphID":       "",
		"left_control":  map[string]interface{}{"x": 0.0, "y": 0.0},
		"right_control": map[string]interface{}{"x": 0.0, "y": 0.0},
		"id":            k.KFID,
		"time_offset":   k.TimeOffset,
		"values":        k.Values,
	}
}

// KeyframeProperty 关键帧属性类型 / Property type for keyframes
type KeyframeProperty string

const (
	// 位置关键帧 / Position keyframes
	KeyframePositionX KeyframeProperty = "KFTypePositionX"
	KeyframePositionY KeyframeProperty = "KFTypePositionY"

	// 旋转关键帧 / Rotation keyframes
	KeyframeRotation KeyframeProperty = "KFTypeRotation"

	// 缩放关键帧 / Scale keyframes
	KeyframeScaleX       KeyframeProperty = "KFTypeScaleX"
	KeyframeScaleY       KeyframeProperty = "KFTypeScaleY"
	KeyframeUniformScale KeyframeProperty = "UNIFORM_SCALE"

	// 视觉效果关键帧 / Visual keyframes
	KeyframeAlpha      KeyframeProperty = "KFTypeAlpha"
	KeyframeSaturation KeyframeProperty = "KFTypeSaturation"
	KeyframeContrast   KeyframeProperty = "KFTypeContrast"
	KeyframeBrightness KeyframeProperty = "KFTypeBrightness"

	// 音频关键帧 / Audio keyframes
	KeyframeVolume KeyframeProperty = "KFTypeVolume"
)

// KeyframeList 特定属性的关键帧列表 / List of keyframes for a specific property
type KeyframeList struct {
	ListID           string            `json:"id"`
	KeyframeProperty KeyframeProperty  `json:"property_type"`
	Keyframes        []*Keyframe       `json:"keyframe_list"`
}

// NewKeyframeList 创建关键帧列表 / Creates a new KeyframeList
func NewKeyframeList(property KeyframeProperty) *KeyframeList {
	return &KeyframeList{
		ListID:           uuid.New().String(),
		KeyframeProperty: property,
		Keyframes:        []*Keyframe{},
	}
}

// Add 添加关键帧到列表 / Adds a keyframe to the list
func (k *KeyframeList) Add(timeOffset int64, value float64) {
	kf := NewKeyframe(timeOffset, value)
	k.Keyframes = append(k.Keyframes, kf)

	// 按时间偏移排序 / Sort by time offset
	for i := 0; i < len(k.Keyframes)-1; i++ {
		for j := i + 1; j < len(k.Keyframes); j++ {
			if k.Keyframes[i].TimeOffset > k.Keyframes[j].TimeOffset {
				k.Keyframes[i], k.Keyframes[j] = k.Keyframes[j], k.Keyframes[i]
			}
		}
	}
}

// ExportJSON 导出关键帧列表为JSON / Exports the keyframe list as JSON
func (k *KeyframeList) ExportJSON() map[string]interface{} {
	kfs := make([]map[string]interface{}, len(k.Keyframes))
	for i, kf := range k.Keyframes {
		kfs[i] = kf.ExportJSON()
	}
	return map[string]interface{}{
		"id":            k.ListID,
		"keyframe_list": kfs,
		"material_id":   "",
		"property_type": string(k.KeyframeProperty),
	}
}
