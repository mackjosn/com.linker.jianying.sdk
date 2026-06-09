package jianying

import (
	"github.com/google/uuid"
)

// EffectParam 特效参数 / Effect parameter
type EffectParam struct {
	Name         string  `json:"name"`
	DefaultValue float64 `json:"default_value"`
	MinValue     float64 `json:"min_value"`
	MaxValue     float64 `json:"max_value"`
}

// EffectParamInstance 特效参数实例 / Effect parameter instance
type EffectParamInstance struct {
	Name         string  `json:"name"`
	DefaultValue float64 `json:"default_value"`
	MinValue     float64 `json:"min_value"`
	MaxValue     float64 `json:"max_value"`
	Index        int     `json:"parameterIndex"`
	Value        float64 `json:"value"`
}

// ExportJSON 导出参数实例为JSON / Exports the parameter instance as JSON
func (e *EffectParamInstance) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"default_value":   e.DefaultValue,
		"max_value":      e.MaxValue,
		"min_value":      e.MinValue,
		"name":           e.Name,
		"parameterIndex": e.Index,
		"portIndex":      0,
		"value":          e.Value,
	}
}

// FilterType 滤镜类型元数据 / Filter type metadata
type FilterType struct {
	Name       string  `json:"name"`
	ResourceID string  `json:"resource_id"`
	EffectID   string  `json:"effect_id"`
	MD5        string  `json:"md5"`
	IsVIP      bool    `json:"is_vip"`
}

// Filter 滤镜素材 / Filter material
type Filter struct {
	GlobalID   string  `json:"id"`
	EffectID   string  `json:"effect_id"`
	ResourceID string  `json:"resource_id"`
	Name       string  `json:"name"`
	Intensity  float64 `json:"value"`
}

// NewFilter 创建滤镜 / Creates a new Filter
func NewFilter(filterType *FilterType, intensity float64) *Filter {
	return &Filter{
		GlobalID:   uuid.New().String(),
		EffectID:   filterType.EffectID,
		ResourceID: filterType.ResourceID,
		Name:       filterType.Name,
		Intensity:  intensity,
	}
}

// ExportJSON 导出滤镜为JSON / Exports the filter as JSON
func (f *Filter) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"adjust_params":            []interface{}{},
		"algorithm_artifact_path":  "",
		"apply_target_type":        0,
		"bloom_params":             nil,
		"category_id":             "",
		"category_name":           "",
		"color_match_info": map[string]interface{}{
			"source_feature_path": "",
			"target_feature_path": "",
			"target_image_path":   "",
		},
		"effect_id":                   f.EffectID,
		"enable_skin_tone_correction": false,
		"exclusion_group":         []interface{}{},
		"face_adjust_params":      []interface{}{},
		"formula_id":              "",
		"id":                      f.GlobalID,
		"intensity_key":           "",
		"multi_language_current":   "",
		"name":                    f.Name,
		"panel_id":                "",
		"platform":                "all",
		"resource_id":             f.ResourceID,
		"source_platform":         1,
		"sub_type":                "none",
		"time_range":              nil,
		"type":                    "filter",
		"value":                   f.Intensity,
		"version":                 "",
	}
}

// TransitionType 转场类型元数据 / Transition type metadata
type TransitionType struct {
	Name            string  `json:"name"`
	ResourceID      string  `json:"resource_id"`
	EffectID        string  `json:"effect_id"`
	MD5             string  `json:"md5"`
	IsVIP           bool    `json:"is_vip"`
	DefaultDuration int64   `json:"default_duration"`
	IsOverlap       bool    `json:"is_overlap"`
}

// Transition 转场效果 / Transition effect
type Transition struct {
	GlobalID   string `json:"id"`
	Name       string `json:"name"`
	EffectID   string `json:"effect_id"`
	ResourceID string `json:"resource_id"`
	Duration   int64  `json:"duration"`
	IsOverlap  bool   `json:"is_overlap"`
}

// NewTransition 创建转场 / Creates a new Transition
func NewTransition(transitionType *TransitionType, duration *int64) *Transition {
	dur := transitionType.DefaultDuration
	if duration != nil {
		dur = *duration
	}
	return &Transition{
		GlobalID:   uuid.New().String(),
		Name:       transitionType.Name,
		EffectID:   transitionType.EffectID,
		ResourceID: transitionType.ResourceID,
		Duration:   dur,
		IsOverlap:  transitionType.IsOverlap,
	}
}

// ExportJSON 导出转场为JSON / Exports the transition as JSON
func (t *Transition) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"category_id":   "",
		"category_name": "",
		"duration":      t.Duration,
		"effect_id":     t.EffectID,
		"id":            t.GlobalID,
		"is_overlap":    t.IsOverlap,
		"name":          t.Name,
		"platform":      "all",
		"resource_id":   t.ResourceID,
		"type":          "transition",
	}
}

// VideoSceneEffectType 视频场景特效类型元数据 / Video scene effect type metadata
type VideoSceneEffectType struct {
	Name       string   `json:"name"`
	ResourceID string   `json:"resource_id"`
	EffectID   string   `json:"effect_id"`
	MD5        string   `json:"md5"`
	IsVIP      bool     `json:"is_vip"`
	Params     []EffectParam `json:"params"`
}

// VideoCharacterEffectType 视频人物特效类型元数据 / Video character effect type metadata
type VideoCharacterEffectType struct {
	Name       string   `json:"name"`
	ResourceID string   `json:"resource_id"`
	EffectID   string   `json:"effect_id"`
	MD5        string   `json:"md5"`
	IsVIP      bool     `json:"is_vip"`
	Params     []EffectParam `json:"params"`
}

// VideoEffect 视频特效素材 / Video effect material
type VideoEffect struct {
	GlobalID    string `json:"id"`
	Name        string `json:"name"`
	EffectID    string `json:"effect_id"`
	ResourceID  string `json:"resource_id"`
	EffectType  string `json:"type"`
	ApplyTarget int    `json:"apply_target_type"`
	Params      []map[string]interface{} `json:"adjust_params"`
}

// NewVideoEffect 创建视频特效 / Creates a new VideoEffect
func NewVideoEffect(name, effectID, resourceID, effectType string, applyTarget int) *VideoEffect {
	return &VideoEffect{
		GlobalID:    uuid.New().String(),
		Name:        name,
		EffectID:    effectID,
		ResourceID:  resourceID,
		EffectType:  effectType,
		ApplyTarget: applyTarget,
		Params:      []map[string]interface{}{},
	}
}

// ExportJSON 导出视频特效为JSON / Exports the video effect as JSON
func (v *VideoEffect) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"adjust_params":        v.Params,
		"apply_target_type":    v.ApplyTarget,
		"apply_time_range":     nil,
		"category_id":        "",
		"category_name":      "",
		"common_keyframes":   []interface{}{},
		"disable_effect_faces": []interface{}{},
		"effect_id":           v.EffectID,
		"formula_id":         "",
		"id":                  v.GlobalID,
		"name":                v.Name,
		"platform":            "all",
		"render_index":        11000,
		"resource_id":         v.ResourceID,
		"source_platform":     0,
		"time_range":          nil,
		"track_render_index": 0,
		"type":                v.EffectType,
		"value":               1.0,
		"version":             "",
	}
}

// EffectSegment 特效轨道上的特效片段 / Effect segment on an effect track
type EffectSegment struct {
	BaseSegment
	Effect *VideoEffect `json:"-"`
}

// NewEffectSegment 创建特效片段 / Creates a new EffectSegment
func NewEffectSegment(effect *VideoEffect, timerange *Timerange) *EffectSegment {
	return &EffectSegment{
		BaseSegment: BaseSegment{
			SegmentID:       uuid.New().String(),
			MaterialID:      effect.GlobalID,
			TargetTimerange: timerange,
		},
		Effect: effect,
	}
}

// ExportJSON 导出特效片段为JSON / Exports the effect segment as JSON
func (e *EffectSegment) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"enable_adjust":              true,
		"enable_color_correct_adjust": false,
		"enable_color_curves":        true,
		"enable_color_match_adjust":  false,
		"enable_color_wheels":        true,
		"enable_lut":                true,
		"enable_smart_color_adjust":  false,
		"last_nonzero_volume":       1.0,
		"reverse":                   false,
		"track_attribute":           0,
		"track_render_index":        0,
		"visible":                   true,
		"id":                        e.SegmentID,
		"material_id":               e.MaterialID,
		"target_timerange":           e.TargetTimerange.ExportJSON(),
		"common_keyframes":           []interface{}{},
		"keyframe_refs":             []interface{}{},
	}
}

// End 返回结束时间 / Returns the end time
func (e *EffectSegment) End() int64 {
	return e.TargetTimerange.End()
}

// Overlaps 判断是否与另一个片段重叠 / Checks if this segment overlaps with another
func (e *EffectSegment) Overlaps(other Segment) bool {
	return e.TargetTimerange.Overlaps(other.GetTargetTimerange())
}

// GetTargetTimerange 返回目标时间范围 / Returns the target timerange
func (e *EffectSegment) GetTargetTimerange() *Timerange {
	return e.TargetTimerange
}

// GetMaterialID 返回素材ID / Returns the material ID
func (e *EffectSegment) GetMaterialID() string {
	return e.MaterialID
}

// GetSegmentID 返回片段ID / Returns the segment ID
func (e *EffectSegment) GetSegmentID() string {
	return e.SegmentID
}

// FilterSegment 滤镜轨道上的滤镜片段 / Filter segment on a filter track
type FilterSegment struct {
	BaseSegment
	Filter *Filter `json:"-"`
}

// NewFilterSegment 创建滤镜片段 / Creates a new FilterSegment
func NewFilterSegment(filter *Filter, timerange *Timerange) *FilterSegment {
	return &FilterSegment{
		BaseSegment: BaseSegment{
			SegmentID:       uuid.New().String(),
			MaterialID:      filter.GlobalID,
			TargetTimerange: timerange,
		},
		Filter: filter,
	}
}

// ExportJSON 导出滤镜片段为JSON / Exports the filter segment as JSON
func (f *FilterSegment) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"enable_adjust":              true,
		"enable_color_correct_adjust": false,
		"enable_color_curves":        true,
		"enable_color_match_adjust":  false,
		"enable_color_wheels":        true,
		"enable_lut":                true,
		"enable_smart_color_adjust":  false,
		"last_nonzero_volume":       1.0,
		"reverse":                   false,
		"track_attribute":           0,
		"track_render_index":        0,
		"visible":                   true,
		"id":                        f.SegmentID,
		"material_id":               f.MaterialID,
		"target_timerange":           f.TargetTimerange.ExportJSON(),
		"common_keyframes":           []interface{}{},
		"keyframe_refs":             []interface{}{},
	}
}

// End 返回结束时间 / Returns the end time
func (f *FilterSegment) End() int64 {
	return f.TargetTimerange.End()
}

// Overlaps 判断是否与另一个片段重叠 / Checks if this segment overlaps with another
func (f *FilterSegment) Overlaps(other Segment) bool {
	return f.TargetTimerange.Overlaps(other.GetTargetTimerange())
}

// GetTargetTimerange 返回目标时间范围 / Returns the target timerange
func (f *FilterSegment) GetTargetTimerange() *Timerange {
	return f.TargetTimerange
}

// GetMaterialID 返回素材ID / Returns the material ID
func (f *FilterSegment) GetMaterialID() string {
	return f.MaterialID
}

// GetSegmentID 返回片段ID / Returns the segment ID
func (f *FilterSegment) GetSegmentID() string {
	return f.SegmentID
}
