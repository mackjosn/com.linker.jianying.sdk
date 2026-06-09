package jianying

import (
	"github.com/google/uuid"
)

// AnimationMeta 动画元数据 / Animation metadata
type AnimationMeta struct {
	Title      string `json:"title"`
	IsVIP      bool   `json:"is_vip"`
	Duration   int64  `json:"duration"`
	ResourceID string `json:"resource_id"`
	EffectID   string `json:"effect_id"`
	MD5        string `json:"md5"`
}

// Animation 视频或文本动画 / Video or text animation
type Animation struct {
	Name          string `json:"name"`
	EffectID      string `json:"id"`
	ResourceID    string `json:"resource_id"`
	AnimationType string `json:"type"`
	Start         int64  `json:"start"`
	Duration      int64  `json:"duration"`
	IsVideo       bool   `json:"-"`
}

// NewVideoAnimation 创建视频动画 / Creates a new video animation
func NewVideoAnimation(meta *AnimationMeta, animType string, start, duration int64) *Animation {
	return &Animation{
		Name:          meta.Title,
		EffectID:      meta.EffectID,
		ResourceID:    meta.ResourceID,
		AnimationType: animType,
		Start:         start,
		Duration:      duration,
		IsVideo:       true,
	}
}

// NewTextAnimation 创建文本动画 / Creates a new text animation
func NewTextAnimation(meta *AnimationMeta, animType string, start, duration int64) *Animation {
	return &Animation{
		Name:          meta.Title,
		EffectID:      meta.EffectID,
		ResourceID:    meta.ResourceID,
		AnimationType: animType,
		Start:         start,
		Duration:      duration,
		IsVideo:       false,
	}
}

// ExportJSON 导出动画为JSON / Exports the animation as JSON
func (a *Animation) ExportJSON() map[string]interface{} {
	panel := "video"
	if !a.IsVideo {
		panel = ""
	}
	materialType := "video"
	if !a.IsVideo {
		materialType = "sticker"
	}
	return map[string]interface{}{
		"anim_adjust_params": nil,
		"platform":           "all",
		"panel":              panel,
		"material_type":      materialType,
		"name":               a.Name,
		"id":                 a.EffectID,
		"type":               a.AnimationType,
		"resource_id":        a.ResourceID,
		"start":              a.Start,
		"duration":           a.Duration,
	}
}

// SegmentAnimations 片段的动画集合 / Collection of animations for a segment
type SegmentAnimations struct {
	AnimationID string       `json:"id"`
	Animations  []*Animation `json:"animations"`
}

// NewSegmentAnimations 创建片段动画集合 / Creates a new SegmentAnimations
func NewSegmentAnimations() *SegmentAnimations {
	return &SegmentAnimations{
		AnimationID: uuid.New().String(),
		Animations:  []*Animation{},
	}
}

// AddVideoAnimation 添加视频动画 / Adds a video animation
func (s *SegmentAnimations) AddVideoAnimation(anim *Animation) error {
	// 检查重复动画类型 / Check for duplicate animation types
	for _, a := range s.Animations {
		if a.AnimationType == anim.AnimationType {
			return ErrDuplicateAnimation
		}
		// 不允许与其他动画同时使用组动画 / Don't allow group animation with other animations
		if a.AnimationType == "group" || anim.AnimationType == "group" {
			if len(s.Animations) > 0 {
				return ErrDuplicateAnimation
			}
		}
	}
	s.Animations = append(s.Animations, anim)
	return nil
}

// AddTextAnimation 添加文本动画 / Adds a text animation
func (s *SegmentAnimations) AddTextAnimation(anim *Animation) error {
	// 不允许重复循环动画 / Don't allow duplicate loop animations
	if anim.AnimationType == "loop" {
		for _, a := range s.Animations {
			if a.AnimationType == "loop" {
				return ErrDuplicateAnimation
			}
		}
	}
	s.Animations = append(s.Animations, anim)
	return nil
}

// ExportJSON 导出片段动画为JSON / Exports the segment animations as JSON
func (s *SegmentAnimations) ExportJSON() map[string]interface{} {
	anims := make([]map[string]interface{}, len(s.Animations))
	for i, a := range s.Animations {
		anims[i] = a.ExportJSON()
	}
	return map[string]interface{}{
		"id":                     s.AnimationID,
		"type":                   "sticker_animation",
		"multi_language_current": "none",
		"animations":             anims,
	}
}

// IntroType 视频入场动画类型 / Video intro animation type
type IntroType struct {
	AnimationMeta
}

// OutroType 视频出场动画类型 / Video outro animation type
type OutroType struct {
	AnimationMeta
}

// GroupAnimationType 视频组动画类型 / Video group animation type
type GroupAnimationType struct {
	AnimationMeta
}

// TextIntro 文本入场动画类型 / Text intro animation type
type TextIntro struct {
	AnimationMeta
}

// TextOutro 文本出场动画类型 / Text outro animation type
type TextOutro struct {
	AnimationMeta
}

// TextLoopAnim 文本循环动画类型 / Text loop animation type
type TextLoopAnim struct {
	AnimationMeta
}

// AddAnimationToVideoSegment 添加动画到视频片段的辅助函数 / Helper to add animation to video segment
func AddAnimationToVideoSegment(seg *VideoSegment, animType string, meta *AnimationMeta, duration int64) error {
	var start int64
	var animStr string

	switch animType {
	case "in":
		start = 0
		animStr = "in"
	case "out":
		start = seg.TargetTimerange.Duration - duration
		animStr = "out"
	case "group":
		start = 0
		animStr = "group"
	default:
		start = 0
		animStr = "in"
	}

	anim := NewVideoAnimation(meta, animStr, start, duration)
	if seg.AnimationsInstance == nil {
		seg.AnimationsInstance = NewSegmentAnimations()
	}
	return seg.AnimationsInstance.AddVideoAnimation(anim)
}

// AddAnimationToTextSegment 添加动画到文本片段的辅助函数 / Helper to add animation to text segment
func AddAnimationToTextSegment(seg *TextSegment, animType string, meta *AnimationMeta, duration int64) error {
	var start int64
	var animStr string

	switch animType {
	case "in":
		start = 0
		animStr = "in"
	case "out":
		start = seg.TargetTimerange.Duration - duration
		animStr = "out"
	case "loop":
		// 循环动画在入场动画之后开始 / Loop starts after intro if present
		start = 0
		animStr = "loop"
	default:
		start = 0
		animStr = "in"
	}

	anim := NewTextAnimation(meta, animStr, start, duration)
	if seg.Animations == nil {
		seg.Animations = NewSegmentAnimations()
	}
	return seg.Animations.AddTextAnimation(anim)
}
