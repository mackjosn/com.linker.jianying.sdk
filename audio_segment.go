package jianying

import (
	"math"

	"github.com/google/uuid"
)

// AudioSegment 轨道上的音频片段 / Audio segment on a track
type AudioSegment struct {
	BaseSegment
	Material          *AudioMaterial  `json:"-"`
	SourceTimerange   *Timerange      `json:"source_timerange"`
	Speed             *Speed          `json:"-"`
	Volume            float64         `json:"volume"`
	ChangePitch       bool            `json:"is_tone_modify"`
	Fade              *AudioFade      `json:"-"`
	Effects           []*AudioEffect  `json:"-"`
	KeyframeLists     []*KeyframeList `json:"-"`
	ExtraMaterialRefs []string        `json:"extra_material_refs"`
}

// AudioSegmentOptions 创建音频片段的可选参数 / Optional parameters for creating an audio segment
type AudioSegmentOptions struct {
	SourceTimerange *Timerange // 截取的素材片段时间范围 / Source material time range
	Speed           *float64   // 播放速度 / Playback speed
	Volume          float64    // 音量 / Volume
	ChangePitch     bool       // 是否跟随变速改变音调 / Whether to change pitch with speed
}

// DefaultAudioSegmentOptions 返回默认选项 / Returns default options
func DefaultAudioSegmentOptions() *AudioSegmentOptions {
	return &AudioSegmentOptions{
		SourceTimerange: nil,
		Speed:           nil,
		Volume:          1.0,
		ChangePitch:     false,
	}
}

// NewAudioSegment 从素材创建新的音频片段 / Creates a new audio segment from material
func NewAudioSegment(material *AudioMaterial, targetTimerange *Timerange, opts *AudioSegmentOptions) (*AudioSegment, error) {
	if opts == nil {
		opts = DefaultAudioSegmentOptions()
	}

	var sourceTimerange *Timerange
	var speed float64

	if opts.SourceTimerange != nil && opts.Speed != nil {
		// 两者都指定: 源范围优先 / Both specified: source takes precedence
		speed = *opts.Speed
		sourceTimerange = opts.SourceTimerange
		targetTimerange = NewTimerange(targetTimerange.Start, int64(math.Round(float64(sourceTimerange.Duration)/speed)))
	} else if opts.SourceTimerange != nil {
		// 只指定源: 计算速度 / Only source specified: calculate speed
		sourceTimerange = opts.SourceTimerange
		speed = float64(sourceTimerange.Duration) / float64(targetTimerange.Duration)
	} else {
		// 都未指定: 使用速度(默认1.0) / Neither specified: use speed (default 1.0)
		if opts.Speed != nil {
			speed = *opts.Speed
		} else {
			speed = 1.0
		}
		sourceTimerange = NewTimerange(0, int64(math.Round(float64(targetTimerange.Duration)*speed)))
	}

	// 验证并修正源时间范围不超过素材时长 / Validate and fix source timerange
	if !material.IsVideoOriginalSound && sourceTimerange.End() > material.Duration {
		// 自动修正：缩短 sourceTimerange 使其不超出素材时长
		sourceTimerange.Duration = material.Duration - sourceTimerange.Start
		if sourceTimerange.Duration < 0 {
			sourceTimerange = NewTimerange(0, material.Duration)
		}
	}

	speedID := uuid.New().String()
	speedObj := NewSpeed(speedID, speed)

	seg := &AudioSegment{
		BaseSegment: BaseSegment{
			SegmentID:       uuid.New().String(),
			MaterialID:      material.MaterialID,
			TargetTimerange: targetTimerange,
		},
		Material:          material,
		SourceTimerange:   sourceTimerange,
		Speed:             speedObj,
		Volume:            opts.Volume,
		ChangePitch:       opts.ChangePitch,
		Fade:              nil,
		Effects:           []*AudioEffect{},
		KeyframeLists:     []*KeyframeList{},
		ExtraMaterialRefs: []string{speedID},
	}

	return seg, nil
}

// AddFade 添加淡入淡出效果 / Adds fade in/out effect to audio segment
func (a *AudioSegment) AddFade(inDuration, outDuration int64) error {
	if a.Fade != nil {
		return ErrDuplicateFade
	}
	a.Fade = NewAudioFade(inDuration, outDuration)
	a.ExtraMaterialRefs = append(a.ExtraMaterialRefs, a.Fade.FadeID)
	return nil
}

// AddEffect 添加音频特效 / Adds an audio effect to the segment
func (a *AudioSegment) AddEffect(effect *AudioEffect) {
	a.Effects = append(a.Effects, effect)
	a.ExtraMaterialRefs = append(a.ExtraMaterialRefs, effect.EffectID)
}

// ExportJSON 导出音频片段为JSON / Exports audio segment as JSON
func (a *AudioSegment) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		// 通用片段字段 / Common segment fields
		"enable_adjust":               true,
		"enable_color_correct_adjust": false,
		"enable_color_curves":         true,
		"enable_color_match_adjust":   false,
		"enable_color_wheels":         true,
		"enable_lut":                  true,
		"enable_smart_color_adjust":   false,
		"last_nonzero_volume":         1.0,
		"reverse":                     false,
		"track_attribute":             0,
		"track_render_index":          0,
		"visible":                     true,

		// 基础片段字段 / Base segment fields
		"id":               a.SegmentID,
		"material_id":      a.MaterialID,
		"target_timerange": a.TargetTimerange.ExportJSON(),

		// 音频片段字段 / Audio segment fields
		"source_timerange":    a.SourceTimerange.ExportJSON(),
		"speed":               a.Speed.Speed,
		"volume":              a.Volume,
		"extra_material_refs": a.ExtraMaterialRefs,
		"is_tone_modify":      a.ChangePitch,

		// 音频特定字段 / Audio specific fields
		"clip":         nil,
		"hdr_settings": nil,

		// 关键帧 / Keyframes
		"common_keyframes": a.exportKeyframes(),
		"keyframe_refs":    []interface{}{},
	}
}

// AddKeyframe 为音频片段添加音量关键帧 / Adds a volume keyframe to the audio segment
func (a *AudioSegment) AddKeyframe(timeOffset int64, volume float64) {
	for _, kfList := range a.KeyframeLists {
		if kfList.KeyframeProperty == KeyframeVolume {
			kfList.Add(timeOffset, volume)
			return
		}
	}
	kfList := NewKeyframeList(KeyframeVolume)
	kfList.Add(timeOffset, volume)
	a.KeyframeLists = append(a.KeyframeLists, kfList)
	a.ExtraMaterialRefs = append(a.ExtraMaterialRefs, kfList.ListID)
}

// exportKeyframes 导出关键帧列表 / Exports keyframe lists
func (a *AudioSegment) exportKeyframes() []map[string]interface{} {
	if len(a.KeyframeLists) == 0 {
		return []map[string]interface{}{}
	}
	result := make([]map[string]interface{}, len(a.KeyframeLists))
	for i, kfList := range a.KeyframeLists {
		result[i] = kfList.ExportJSON()
	}
	return result
}

// GetSpeed 返回速度值 / Returns the speed value
func (a *AudioSegment) GetSpeed() float64 {
	return a.Speed.Speed
}

// End 返回片段结束时间 / Returns the end time of the segment
func (a *AudioSegment) End() int64 {
	return a.TargetTimerange.End()
}

// Overlaps 判断是否与另一个片段重叠 / Checks if this segment overlaps with another
func (a *AudioSegment) Overlaps(other Segment) bool {
	return a.TargetTimerange.Overlaps(other.GetTargetTimerange())
}

// GetTargetTimerange 返回目标时间范围 / Returns the target timerange
func (a *AudioSegment) GetTargetTimerange() *Timerange {
	return a.TargetTimerange
}

// GetMaterialID 返回素材ID / Returns the material ID
func (a *AudioSegment) GetMaterialID() string {
	return a.MaterialID
}

// GetSegmentID 返回片段ID / Returns the segment ID
func (a *AudioSegment) GetSegmentID() string {
	return a.SegmentID
}
