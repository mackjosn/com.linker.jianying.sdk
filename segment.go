package jianying

import (
	"fmt"
	"math"

	"github.com/google/uuid"
)

// Segment 所有片段类型的接口 / Interface for all segment types
type Segment interface {
	GetSegmentID() string
	GetMaterialID() string
	GetTargetTimerange() *Timerange
	End() int64
	Overlaps(other Segment) bool
	ExportJSON() map[string]interface{}
}

// BaseSegment 所有片段的公共字段 / Common fields for all segments
type BaseSegment struct {
	SegmentID       string     `json:"id"`
	MaterialID      string     `json:"material_id"`
	TargetTimerange *Timerange `json:"target_timerange"`
}

// GetSegmentID 返回片段ID / Returns the segment ID
func (b *BaseSegment) GetSegmentID() string {
	return b.SegmentID
}

// GetMaterialID 返回素材ID / Returns the material ID
func (b *BaseSegment) GetMaterialID() string {
	return b.MaterialID
}

// GetTargetTimerange 返回目标时间范围 / Returns the target timerange
func (b *BaseSegment) GetTargetTimerange() *Timerange {
	return b.TargetTimerange
}

// End 返回结束时间(微秒) / Returns the end time in microseconds
func (b *BaseSegment) End() int64 {
	return b.TargetTimerange.End()
}

// Overlaps 判断是否与另一个片段重叠 / Checks if this segment overlaps with another
func (b *BaseSegment) Overlaps(other Segment) bool {
	return b.TargetTimerange.Overlaps(other.GetTargetTimerange())
}

// ClipSettings 素材片段的图像调节设置 / Image adjustment settings for material clip
type ClipSettings struct {
	Alpha          float64 `json:"alpha"`
	FlipHorizontal bool    `json:"flip_horizontal"`
	FlipVertical   bool    `json:"flip_vertical"`
	Rotation       float64 `json:"rotation"`
	ScaleX         float64 `json:"scale_x"`
	ScaleY         float64 `json:"scale_y"`
	TransformX     float64 `json:"transform_x"`
	TransformY     float64 `json:"transform_y"`
}

// NewClipSettings 创建图像调节设置 / Creates new clip settings
func NewClipSettings(alpha float64, flipH, flipV bool, rotation, scaleX, scaleY, transformX, transformY float64) *ClipSettings {
	return &ClipSettings{
		Alpha:          alpha,
		FlipHorizontal: flipH,
		FlipVertical:   flipV,
		Rotation:       rotation,
		ScaleX:         scaleX,
		ScaleY:         scaleY,
		TransformX:     transformX,
		TransformY:     transformY,
	}
}

// NewDefaultClipSettings 创建默认图像调节设置(不进行任何变换) / Creates default clip settings (no transformation)
func NewDefaultClipSettings() *ClipSettings {
	return &ClipSettings{
		Alpha:          1.0,
		FlipHorizontal: false,
		FlipVertical:   false,
		Rotation:       0.0,
		ScaleX:         1.0,
		ScaleY:         1.0,
		TransformX:     0.0,
		TransformY:     0.0,
	}
}

// ExportJSON 导出为JSON / Exports to JSON
func (c *ClipSettings) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"alpha": c.Alpha,
		"flip": map[string]interface{}{
			"horizontal": c.FlipHorizontal,
			"vertical":   c.FlipVertical,
		},
		"rotation": c.Rotation,
		"scale": map[string]interface{}{
			"x": c.ScaleX,
			"y": c.ScaleY,
		},
		"transform": map[string]interface{}{
			"x": c.TransformX,
			"y": c.TransformY,
		},
	}
}

// VideoSegment 轨道上的视频/图像片段 / Video or image segment on a track
type VideoSegment struct {
	BaseSegment
	Material           *VideoMaterial     `json:"-"`
	SourceTimerange    *Timerange         `json:"source_timerange"`
	Speed              *Speed             `json:"-"`
	Volume             float64            `json:"volume"`
	ChangePitch        bool               `json:"is_tone_modify"`
	ClipSettings       *ClipSettings      `json:"-"`
	Fade               *AudioFade         `json:"-"`
	Effects            []*VideoEffect     `json:"-"`
	Filters            []*Filter          `json:"-"`
	MixModes           []*MixMode         `json:"-"`
	Mask               *Mask              `json:"-"`
	Transition         *Transition        `json:"-"`
	BackgroundFilling  *BackgroundFilling `json:"-"`
	AnimationsInstance *SegmentAnimations `json:"-"`
	KeyframeLists      []*KeyframeList    `json:"-"`
	UniformScale       bool               `json:"-"`
	ExtraMaterialRefs  []string           `json:"extra_material_refs"`
}

// VideoSegmentOptions 创建视频片段的可选参数 / Optional parameters for creating a video segment
type VideoSegmentOptions struct {
	SourceTimerange *Timerange    // 截取的素材片段时间范围 / Source material time range
	Speed           *float64      // 播放速度 / Playback speed
	Volume          float64       // 音量 / Volume
	ChangePitch     bool          // 是否跟随变速改变音调 / Whether to change pitch with speed
	ClipSettings    *ClipSettings // 图像调节设置 / Clip settings
}

// DefaultVideoSegmentOptions 返回默认选项 / Returns default options
func DefaultVideoSegmentOptions() *VideoSegmentOptions {
	return &VideoSegmentOptions{
		SourceTimerange: nil,
		Speed:           nil,
		Volume:          1.0,
		ChangePitch:     false,
		ClipSettings:    nil,
	}
}

// NewVideoSegment 从素材和时间范围创建新的视频片段 / Creates a new video segment from material and timerange
func NewVideoSegment(material *VideoMaterial, targetTimerange *Timerange, opts *VideoSegmentOptions) (*VideoSegment, error) {
	if opts == nil {
		opts = DefaultVideoSegmentOptions()
	}

	var sourceTimerange *Timerange
	var speed float64

	if opts.SourceTimerange != nil && opts.Speed != nil {
		// 两者都指定: 源范围优先，重新计算目标时长 / Both specified: source takes precedence
		speed = *opts.Speed
		sourceTimerange = opts.SourceTimerange
		targetTimerange = NewTimerange(targetTimerange.Start, int64(math.Round(float64(sourceTimerange.Duration)/speed)))
	} else if opts.SourceTimerange != nil {
		// 只指定源: 计算速度 / Only source specified: calculate speed
		sourceTimerange = opts.SourceTimerange
		speed = float64(sourceTimerange.Duration) / float64(targetTimerange.Duration)
	} else {
		// 都未指定: 使用速度(默认1.0)并计算源 / Neither specified: use speed (default 1.0)
		if opts.Speed != nil {
			speed = *opts.Speed
		} else {
			speed = 1.0
		}
		sourceTimerange = NewTimerange(0, int64(math.Round(float64(targetTimerange.Duration)*speed)))
	}

	// 验证并修正源时间范围不超过素材时长 / Validate and fix source timerange
	if sourceTimerange.End() > material.Duration {
		sourceTimerange.Duration = material.Duration - sourceTimerange.Start
		if sourceTimerange.Duration < 0 {
			sourceTimerange = NewTimerange(0, material.Duration)
		}
	}

	speedID := uuid.New().String()
	speedObj := NewSpeed(speedID, speed)

	clipSettings := opts.ClipSettings
	if clipSettings == nil {
		clipSettings = NewDefaultClipSettings()
	}

	seg := &VideoSegment{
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
		ClipSettings:      clipSettings,
		KeyframeLists:     []*KeyframeList{},
		UniformScale:      true,
		ExtraMaterialRefs: []string{speedID},
	}

	return seg, nil
}

// ExportJSON 导出视频片段为JSON / Exports video segment as JSON
func (v *VideoSegment) ExportJSON() map[string]interface{} {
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
		"id":               v.SegmentID,
		"material_id":      v.MaterialID,
		"target_timerange": v.TargetTimerange.ExportJSON(),

		// 媒体片段字段 / Media segment fields
		"source_timerange":    v.SourceTimerange.ExportJSON(),
		"speed":               v.Speed.Speed,
		"volume":              v.Volume,
		"extra_material_refs": v.ExtraMaterialRefs,
		"is_tone_modify":      v.ChangePitch,

		// 视觉片段字段 / Visual segment fields
		"clip":          v.ClipSettings.ExportJSON(),
		"uniform_scale": map[string]interface{}{"on": v.UniformScale, "value": 1.0},

		// 视频特定字段 / Video specific fields
		"hdr_settings": map[string]interface{}{"intensity": 1.0, "mode": 1, "nits": 1000},

		// 关键帧 / Keyframes
		"common_keyframes": v.exportKeyframes(),
		"keyframe_refs":    []interface{}{},
	}
}

// GetSpeed 返回速度值 / Returns the speed value
func (v *VideoSegment) GetSpeed() float64 {
	return v.Speed.Speed
}

// GetSpeedID 返回速度对象ID / Returns the speed object ID
func (v *VideoSegment) GetSpeedID() string {
	return v.Speed.ID
}

// AddFade 添加音频淡入淡出效果 / Adds audio fade in/out effect to video segment
func (v *VideoSegment) AddFade(inDuration, outDuration int64) error {
	if v.Fade != nil {
		return fmt.Errorf("video segment already has fade effect")
	}
	v.Fade = NewAudioFade(inDuration, outDuration)
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, v.Fade.FadeID)
	return nil
}

// AddEffect 添加视频特效 / Adds a video effect to the segment
func (v *VideoSegment) AddEffect(effect *VideoEffect) {
	v.Effects = append(v.Effects, effect)
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, effect.GlobalID)
}

// AddFilter 添加滤镜 / Adds a filter to the segment
func (v *VideoSegment) AddFilter(filter *Filter) {
	v.Filters = append(v.Filters, filter)
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, filter.GlobalID)
}

// SetMixMode 设置混合模式 / Sets the blend mode for the segment
func (v *VideoSegment) SetMixMode(mixMode *MixMode) {
	v.MixModes = append(v.MixModes, mixMode)
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, mixMode.GlobalID)
}

// AddMask 添加蒙版 / Adds a mask to the segment
func (v *VideoSegment) AddMask(mask *Mask) error {
	if v.Mask != nil {
		return fmt.Errorf("video segment already has mask")
	}
	v.Mask = mask
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, mask.GlobalID)
	return nil
}

// SetTransition 设置转场 / Sets a transition from this segment to the next
func (v *VideoSegment) SetTransition(transition *Transition) error {
	if v.Transition != nil {
		return fmt.Errorf("video segment already has transition")
	}
	v.Transition = transition
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, transition.GlobalID)
	return nil
}

// SetBackgroundFilling 设置背景填充 / Sets a background filling for the segment
func (v *VideoSegment) SetBackgroundFilling(filling *BackgroundFilling) error {
	if v.BackgroundFilling != nil {
		return fmt.Errorf("video segment already has background filling")
	}
	v.BackgroundFilling = filling
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, filling.GlobalID)
	return nil
}

// AddAnimation 添加视频动画 / Adds a video animation to the segment
func (v *VideoSegment) AddAnimation(animType string, meta *AnimationMeta, duration int64) error {
	var start int64
	var animStr string

	switch animType {
	case "in":
		start = 0
		animStr = "in"
	case "out":
		start = v.TargetTimerange.Duration - duration
		animStr = "out"
	case "group":
		start = 0
		animStr = "group"
	default:
		start = 0
		animStr = "in"
	}

	anim := NewVideoAnimation(meta, animStr, start, duration)
	if v.AnimationsInstance == nil {
		v.AnimationsInstance = NewSegmentAnimations()
	}
	err := v.AnimationsInstance.AddVideoAnimation(anim)
	if err == nil {
		v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, v.AnimationsInstance.AnimationID)
	}
	return err
}

// AddKeyframe 为视频片段添加关键帧 / Adds a keyframe to the video segment
func (v *VideoSegment) AddKeyframe(property KeyframeProperty, timeOffset int64, value float64) error {
	// uniform_scale 与 scale_x/scale_y 互斥检查
	if (property == KeyframeScaleX || property == KeyframeScaleY) && v.UniformScale {
		v.UniformScale = false
	} else if property == KeyframeUniformScale {
		if !v.UniformScale {
			return fmt.Errorf("cannot set uniform_scale when scale_x or scale_y is already set")
		}
		property = KeyframeScaleX
	}

	for _, kfList := range v.KeyframeLists {
		if kfList.KeyframeProperty == property {
			kfList.Add(timeOffset, value)
			return nil
		}
	}
	kfList := NewKeyframeList(property)
	kfList.Add(timeOffset, value)
	v.KeyframeLists = append(v.KeyframeLists, kfList)
	v.ExtraMaterialRefs = append(v.ExtraMaterialRefs, kfList.ListID)
	return nil
}

// exportKeyframes 导出关键帧列表 / Exports keyframe lists
func (v *VideoSegment) exportKeyframes() []map[string]interface{} {
	if len(v.KeyframeLists) == 0 {
		return []map[string]interface{}{}
	}
	result := make([]map[string]interface{}, len(v.KeyframeLists))
	for i, kfList := range v.KeyframeLists {
		result[i] = kfList.ExportJSON()
	}
	return result
}
