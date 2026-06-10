package jianying

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/google/uuid"
	"github.com/yxx1912008/com.linker.jianying.sdk/assets"
)

// ScriptMaterial holds all materials in the draft
type ScriptMaterial struct {
	Videos             []map[string]interface{} // 时间轴素材（draft_content.json）
	Audios             []map[string]interface{}
	PanelVideos        []map[string]interface{} // 素材面板专用（draft_meta_info.json draft_materials）
	PanelAudios        []map[string]interface{}
	PanelItems         []map[string]interface{} // 素材面板写入顺序（与导入顺序一致）
	Texts              []map[string]interface{}
	Speeds             []map[string]interface{}
	AudioFades         []map[string]interface{}
	VideoEffects       []map[string]interface{} // video_effects: 视频特效
	Filters            []map[string]interface{} // effects: 滤镜
	Transitions        []map[string]interface{}
	Masks              []map[string]interface{}
	MixModes           []map[string]interface{} // effects: 混合模式
	Animations         []map[string]interface{}
	Stickers           []map[string]interface{}
	AudioEffects       []map[string]interface{}
	BackgroundFillings []map[string]interface{}
	Bubbles            []map[string]interface{} // effects: 气泡
	TextEffects        []map[string]interface{} // effects: 花字
}

// NewScriptMaterial creates a new ScriptMaterial
func NewScriptMaterial() *ScriptMaterial {
	return &ScriptMaterial{
		Videos:             make([]map[string]interface{}, 0),
		Audios:             make([]map[string]interface{}, 0),
		PanelVideos:        make([]map[string]interface{}, 0),
		PanelAudios:        make([]map[string]interface{}, 0),
		PanelItems:         make([]map[string]interface{}, 0),
		Texts:              make([]map[string]interface{}, 0),
		Speeds:             make([]map[string]interface{}, 0),
		AudioFades:         make([]map[string]interface{}, 0),
		VideoEffects:       make([]map[string]interface{}, 0),
		Filters:            make([]map[string]interface{}, 0),
		Transitions:        make([]map[string]interface{}, 0),
		Masks:              make([]map[string]interface{}, 0),
		MixModes:           make([]map[string]interface{}, 0),
		Animations:         make([]map[string]interface{}, 0),
		Stickers:           make([]map[string]interface{}, 0),
		AudioEffects:       make([]map[string]interface{}, 0),
		BackgroundFillings: make([]map[string]interface{}, 0),
		Bubbles:            make([]map[string]interface{}, 0),
		TextEffects:        make([]map[string]interface{}, 0),
	}
}

// ExportJSON exports all materials as a map
func (m *ScriptMaterial) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"ai_translates":          []interface{}{},
		"audio_balances":         []interface{}{},
		"audio_effects":          m.AudioEffects,
		"audio_fades":            m.AudioFades,
		"audio_track_indexes":    []interface{}{},
		"audios":                 m.Audios,
		"beats":                  []interface{}{},
		"canvases":               m.BackgroundFillings,
		"chromas":                []interface{}{},
		"color_curves":           []interface{}{},
		"digital_humans":         []interface{}{},
		"drafts":                 []interface{}{},
		"effects":                append(append(append(m.Filters, m.MixModes...), m.Bubbles...), m.TextEffects...),
		"flowers":                []interface{}{},
		"green_screens":          []interface{}{},
		"handwrites":             []interface{}{},
		"hsl":                    []interface{}{},
		"images":                 []interface{}{},
		"log_color_wheels":       []interface{}{},
		"loudnesses":             []interface{}{},
		"manual_deformations":    []interface{}{},
		"masks":                  m.Masks,
		"material_animations":    m.Animations,
		"material_colors":        []interface{}{},
		"multi_language_refs":    []interface{}{},
		"placeholders":           []interface{}{},
		"plugin_effects":         []interface{}{},
		"primary_color_wheels":   []interface{}{},
		"realtime_denoises":      []interface{}{},
		"shapes":                 []interface{}{},
		"smart_crops":            []interface{}{},
		"smart_relights":         []interface{}{},
		"sound_channel_mappings": []interface{}{},
		"speeds":                 m.Speeds,
		"stickers":               m.Stickers,
		"tail_leaders":           []interface{}{},
		"text_templates":         []interface{}{},
		"texts":                  m.Texts,
		"time_marks":             []interface{}{},
		"transitions":            m.Transitions,
		"video_effects":          m.VideoEffects,
		"video_trackings":        []interface{}{},
		"videos":                 m.Videos,
		"vocal_beautifys":        []interface{}{},
		"vocal_separations":      []interface{}{},
		"bubbles":                m.Bubbles,
		"canvas_blur_color":      m.BackgroundFillings,
	}
}

// ContainsVideoMaterial checks if a video material already exists
func (m *ScriptMaterial) ContainsVideoMaterial(materialID string) bool {
	for _, v := range m.Videos {
		if id, ok := v["id"].(string); ok && id == materialID {
			return true
		}
	}
	return false
}

// ContainsAudioMaterial checks if an audio material already exists
func (m *ScriptMaterial) ContainsAudioMaterial(materialID string) bool {
	for _, a := range m.Audios {
		if id, ok := a["id"].(string); ok && id == materialID {
			return true
		}
	}
	return false
}

// ContainsPanelVideoMaterial checks if a panel video material already exists
func (m *ScriptMaterial) ContainsPanelVideoMaterial(materialID string) bool {
	for _, v := range m.PanelVideos {
		if id, ok := v["id"].(string); ok && id == materialID {
			return true
		}
	}
	return false
}

// ContainsPanelAudioMaterial checks if a panel audio material already exists
func (m *ScriptMaterial) ContainsPanelAudioMaterial(materialID string) bool {
	for _, a := range m.PanelAudios {
		if id, ok := a["id"].(string); ok && id == materialID {
			return true
		}
	}
	return false
}

// AddPanelVideoMaterial 添加素材面板视频素材（不写入时间轴 materials.videos）
func (m *ScriptMaterial) AddPanelVideoMaterial(material *VideoMaterial) {
	if material == nil || m.ContainsPanelVideoMaterial(material.MaterialID) {
		return
	}
	item := material.ExportJSON()
	m.PanelVideos = append(m.PanelVideos, item)
	m.PanelItems = append(m.PanelItems, item)
}

// AddPanelAudioMaterial 添加素材面板音频素材（不写入时间轴 materials.audios）
func (m *ScriptMaterial) AddPanelAudioMaterial(material *AudioMaterial) {
	if material == nil || m.ContainsPanelAudioMaterial(material.MaterialID) {
		return
	}
	item := material.ExportJSON()
	m.PanelAudios = append(m.PanelAudios, item)
	m.PanelItems = append(m.PanelItems, item)
}

// PanelMaterialEntryCount 返回将写入 draft_materials 面板的面板素材条数。
func (m *ScriptMaterial) PanelMaterialEntryCount() int {
	if m == nil {
		return 0
	}
	flat, _, err := buildDraftMaterials(m)
	if err != nil {
		return 0
	}
	return len(flat)
}

// ContainsTextMaterial checks if a text material already exists
func (m *ScriptMaterial) ContainsTextMaterial(materialID string) bool {
	for _, t := range m.Texts {
		if id, ok := t["id"].(string); ok && id == materialID {
			return true
		}
	}
	return false
}

// ContainsSpeed checks if a speed material already exists
func (m *ScriptMaterial) ContainsSpeed(speedID string) bool {
	for _, s := range m.Speeds {
		if id, ok := s["id"].(string); ok && id == speedID {
			return true
		}
	}
	return false
}

// containsVideoEffect checks if a video effect already exists
func (m *ScriptMaterial) containsVideoEffect(globalID string) bool {
	for _, e := range m.VideoEffects {
		if id, ok := e["id"].(string); ok && id == globalID {
			return true
		}
	}
	return false
}

// containsFilter checks if a filter already exists
func (m *ScriptMaterial) containsFilter(globalID string) bool {
	for _, f := range m.Filters {
		if id, ok := f["id"].(string); ok && id == globalID {
			return true
		}
	}
	return false
}

// containsMixMode checks if a mix mode already exists
func (m *ScriptMaterial) containsMixMode(globalID string) bool {
	for _, mm := range m.MixModes {
		if id, ok := mm["id"].(string); ok && id == globalID {
			return true
		}
	}
	return false
}

// containsAudioFade checks if an audio fade already exists
func (m *ScriptMaterial) containsAudioFade(fadeID string) bool {
	for _, f := range m.AudioFades {
		if id, ok := f["id"].(string); ok && id == fadeID {
			return true
		}
	}
	return false
}

// containsTransition checks if a transition already exists
func (m *ScriptMaterial) containsTransition(globalID string) bool {
	for _, t := range m.Transitions {
		if id, ok := t["id"].(string); ok && id == globalID {
			return true
		}
	}
	return false
}

// containsAnimation checks if an animation already exists
func (m *ScriptMaterial) containsAnimation(animationID string) bool {
	for _, a := range m.Animations {
		if id, ok := a["id"].(string); ok && id == animationID {
			return true
		}
	}
	return false
}

// containsAudioEffect checks if an audio effect already exists
func (m *ScriptMaterial) containsAudioEffect(effectID string) bool {
	for _, e := range m.AudioEffects {
		if id, ok := e["id"].(string); ok && id == effectID {
			return true
		}
	}
	return false
}

// containsBubble checks if a bubble already exists
func (m *ScriptMaterial) containsBubble(globalID string) bool {
	for _, b := range m.Bubbles {
		if id, ok := b["id"].(string); ok && id == globalID {
			return true
		}
	}
	return false
}

// containsTextEffect checks if a text effect already exists
func (m *ScriptMaterial) containsTextEffect(globalID string) bool {
	for _, te := range m.TextEffects {
		if id, ok := te["id"].(string); ok && id == globalID {
			return true
		}
	}
	return false
}

// ScriptFile represents a JianYing draft file
type ScriptFile struct {
	SavePath        string
	Content         map[string]interface{}
	Width           int
	Height          int
	FPS             int
	Duration        int64
	MaintrackAdsorb bool
	Materials       *ScriptMaterial
	Tracks          map[string]*Track
	FFprobePath     string
	// SyncTimelineMaterialsToLibrary 为 true 时，时间轴音频写入 music_id（会进入剪映素材库索引）。
	// 为 false 时，时间轴音频保持 local_material_id / music_id 为空。
	SyncTimelineMaterialsToLibrary bool
	// CopyTimelineMediaToMaterialsDir 为 true 时，Save 将时间轴 videos/audios 复制到剪映素材库
	// imported_* 并更新 draft_content 中的 path，但不写入 draft_materials 面板列表。
	CopyTimelineMediaToMaterialsDir bool
	// MaterialsImportDir 非空时，Save 使用该目录作为 imported_* 目标（与 ExportV2 预分配目录一致）。
	MaterialsImportDir string
	// WritePanelOnlyVirtualStore 为 true 时，Save 写入 draft_virtual_store.json，
	// type=1 仅含素材面板 child_id，避免剪映 10.8+ 将时间轴 audios 索引进「素材导入」。
	WritePanelOnlyVirtualStore bool
	// UseFlatDraftMaterials 为 true 时，draft_meta_info.json 使用 10.x 扁平 draft_materials 格式。
	UseFlatDraftMaterials bool
	// LastSaveMetaVerify Save 成功后最近一次 draft_meta 自检结果（无面板素材时为 nil）。
	LastSaveMetaVerify *DraftMetaVerifyResult
	// OriginalSoundCount 本次 Save 新增的 video_original_sound 素材数。
	OriginalSoundCount int
}

// NewScriptFile creates a new ScriptFile
func NewScriptFile(width, height, fps int, maintrackAdsorb bool, ffprobePath string) (*ScriptFile, error) {
	// Load template
	var content map[string]interface{}
	if err := json.Unmarshal(assets.DraftContentTemplate, &content); err != nil {
		return nil, fmt.Errorf("failed to parse draft content template: %w", err)
	}
	// 每个草稿唯一 ID，避免 10.8 因固定模板 ID 误判为同一工程并清空 draft_materials
	content["id"] = strings.ToUpper(uuid.New().String())

	return &ScriptFile{
		SavePath:        "",
		Content:         content,
		Width:           width,
		Height:          height,
		FPS:             fps,
		Duration:        0,
		MaintrackAdsorb: maintrackAdsorb,
		Materials:       NewScriptMaterial(),
		Tracks:          make(map[string]*Track),
		FFprobePath:     ffprobePath,
	}, nil
}

// AddTrack adds a new track to the script file
func (s *ScriptFile) AddTrack(trackType TrackType, trackName string, opts ...TrackOption) error {
	// Apply options
	trackOpts := &TrackOptions{
		Mute:          false,
		Visible:       true,
		RelativeIndex: 0,
	}
	for _, opt := range opts {
		opt(trackOpts)
	}

	// Generate track name if not provided
	if trackName == "" {
		// Check if a track of this type already exists
		for _, track := range s.Tracks {
			if track.TrackType == trackType {
				return fmt.Errorf("track of type '%s' already exists, please specify a name for the new track", trackType)
			}
		}
		trackName = string(trackType)
	}

	// Check for duplicate names
	if _, exists := s.Tracks[trackName]; exists {
		return fmt.Errorf("track with name '%s' already exists", trackName)
	}

	meta := GetTrackMeta(trackType)
	renderIndex := meta.RenderIndex + trackOpts.RelativeIndex

	track := NewTrack(trackType, trackName, renderIndex, trackOpts.Mute, trackOpts.Visible)
	s.Tracks[trackName] = track

	return nil
}

// TrackOptions holds optional parameters for creating a track
type TrackOptions struct {
	Mute          bool
	Visible       bool
	RelativeIndex int
}

// TrackOption is a function that modifies TrackOptions
type TrackOption func(*TrackOptions)

// WithMute sets the track to mute
func WithMute(mute bool) TrackOption {
	return func(o *TrackOptions) {
		o.Mute = mute
	}
}

// WithVisible sets the track visibility
func WithVisible(visible bool) TrackOption {
	return func(o *TrackOptions) {
		o.Visible = visible
	}
}

// WithRelativeIndex sets the relative render index
func WithRelativeIndex(index int) TrackOption {
	return func(o *TrackOptions) {
		o.RelativeIndex = index
	}
}

// GetTrack 根据名称或类型查找轨道
func (s *ScriptFile) GetTrack(trackName string, trackType TrackType) (*Track, error) {
	if trackName != "" {
		track, exists := s.Tracks[trackName]
		if !exists {
			return nil, fmt.Errorf("track with name '%s' not found", trackName)
		}
		return track, nil
	}

	// Find the only track of this type
	var found *Track
	count := 0
	for _, track := range s.Tracks {
		if track.TrackType == trackType {
			found = track
			count++
		}
	}

	if count == 0 {
		return nil, fmt.Errorf("no track of type '%s' found", trackType)
	}
	if count > 1 {
		return nil, fmt.Errorf("multiple tracks of type '%s' found, please specify a track name", trackType)
	}

	return found, nil
}

// AddSegment 向草稿文件中添加一个片段, 根据片段类型自动分发到对应的轨道和方法 / Adds a segment, auto-dispatching by type
func (s *ScriptFile) AddSegment(seg Segment, trackName string) error {
	switch v := seg.(type) {
	case *VideoSegment:
		return s.AddVideoSegment(v, trackName)
	case *AudioSegment:
		return s.AddAudioSegment(v, trackName)
	case *TextSegment:
		return s.AddTextSegment(v, trackName)
	case *EffectSegment:
		return s.AddEffectSegment(v, trackName)
	case *FilterSegment:
		return s.AddFilterSegment(v, trackName)
	case *StickerSegment:
		return s.AddStickerSegment(v, trackName)
	default:
		return fmt.Errorf("unsupported segment type: %T", seg)
	}
}

// AddVideoSegment 添加视频片段到轨道
func (s *ScriptFile) AddVideoSegment(seg *VideoSegment, trackName string) error {
	track, err := s.GetTrack(trackName, TrackTypeVideo)
	if err != nil {
		return err
	}

	// Add segment to track
	if err := track.AddSegment(seg); err != nil {
		return err
	}

	// Update duration
	if seg.End() > s.Duration {
		s.Duration = seg.End()
	}

	// Add material if not already present
	if !s.Materials.ContainsVideoMaterial(seg.Material.MaterialID) {
		s.Materials.Videos = append(s.Materials.Videos, seg.Material.ExportJSON())
	}

	// Add speed material
	if !s.Materials.ContainsSpeed(seg.Speed.ID) {
		s.Materials.Speeds = append(s.Materials.Speeds, seg.Speed.ExportJSON())
	}

	// Add fade if present (deduplicated)
	if seg.Fade != nil && !s.Materials.containsAudioFade(seg.Fade.FadeID) {
		s.Materials.AudioFades = append(s.Materials.AudioFades, seg.Fade.ExportJSON())
	}

	// Add effects (deduplicated)
	for _, effect := range seg.Effects {
		if !s.Materials.containsVideoEffect(effect.GlobalID) {
			s.Materials.VideoEffects = append(s.Materials.VideoEffects, effect.ExportJSON())
		}
	}

	// Add filters (deduplicated)
	for _, filter := range seg.Filters {
		if !s.Materials.containsFilter(filter.GlobalID) {
			s.Materials.Filters = append(s.Materials.Filters, filter.ExportJSON())
		}
	}

	// Add mix modes (deduplicated)
	for _, mixMode := range seg.MixModes {
		if !s.Materials.containsMixMode(mixMode.GlobalID) {
			s.Materials.MixModes = append(s.Materials.MixModes, mixMode.ExportJSON())
		}
	}

	// Add mask
	if seg.Mask != nil {
		s.Materials.Masks = append(s.Materials.Masks, seg.Mask.ExportJSON())
	}

	// Add transition (deduplicated)
	if seg.Transition != nil && !s.Materials.containsTransition(seg.Transition.GlobalID) {
		s.Materials.Transitions = append(s.Materials.Transitions, seg.Transition.ExportJSON())
	}

	// Add background filling
	if seg.BackgroundFilling != nil {
		s.Materials.BackgroundFillings = append(s.Materials.BackgroundFillings, seg.BackgroundFilling.ExportJSON())
	}

	// Add animations (deduplicated)
	if seg.AnimationsInstance != nil && !s.Materials.containsAnimation(seg.AnimationsInstance.AnimationID) {
		s.Materials.Animations = append(s.Materials.Animations, seg.AnimationsInstance.ExportJSON())
	}

	// Add keyframe lists to extra_material_refs
	for _, kfList := range seg.KeyframeLists {
		found := false
		for _, ref := range seg.ExtraMaterialRefs {
			if ref == kfList.ListID {
				found = true
				break
			}
		}
		if !found {
			seg.ExtraMaterialRefs = append(seg.ExtraMaterialRefs, kfList.ListID)
		}
	}

	return nil
}

// AddAudioSegment adds an audio segment to a track
func (s *ScriptFile) AddAudioSegment(seg *AudioSegment, trackName string) error {
	track, err := s.GetTrack(trackName, TrackTypeAudio)
	if err != nil {
		return err
	}

	// Add segment to track
	if err := track.AddSegment(seg); err != nil {
		return err
	}

	// Update duration
	if seg.End() > s.Duration {
		s.Duration = seg.End()
	}

	// Add material if not already present
	if !s.Materials.ContainsAudioMaterial(seg.Material.MaterialID) {
		s.Materials.Audios = append(s.Materials.Audios, seg.Material.ExportForDraftContent(s.SyncTimelineMaterialsToLibrary))
	}
	if seg.Material.IsVideoOriginalSound {
		s.OriginalSoundCount++
	}

	// Add speed material
	if !s.Materials.ContainsSpeed(seg.Speed.ID) {
		s.Materials.Speeds = append(s.Materials.Speeds, seg.Speed.ExportJSON())
	}

	// Add fade if present (deduplicated)
	if seg.Fade != nil && !s.Materials.containsAudioFade(seg.Fade.FadeID) {
		s.Materials.AudioFades = append(s.Materials.AudioFades, seg.Fade.ExportJSON())
	}

	// Add audio effects (deduplicated)
	for _, effect := range seg.Effects {
		if !s.Materials.containsAudioEffect(effect.EffectID) {
			s.Materials.AudioEffects = append(s.Materials.AudioEffects, effect.ExportJSON())
		}
	}

	// Add keyframe lists to extra_material_refs
	for _, kfList := range seg.KeyframeLists {
		found := false
		for _, ref := range seg.ExtraMaterialRefs {
			if ref == kfList.ListID {
				found = true
				break
			}
		}
		if !found {
			seg.ExtraMaterialRefs = append(seg.ExtraMaterialRefs, kfList.ListID)
		}
	}

	return nil
}

// AddTextSegment adds a text segment to a track
func (s *ScriptFile) AddTextSegment(seg *TextSegment, trackName string) error {
	track, err := s.GetTrack(trackName, TrackTypeText)
	if err != nil {
		return err
	}

	// Add segment to track
	if err := track.AddSegment(seg); err != nil {
		return err
	}

	// Update duration
	if seg.End() > s.Duration {
		s.Duration = seg.End()
	}

	// Add text material
	if !s.Materials.ContainsTextMaterial(seg.MaterialID) {
		s.Materials.Texts = append(s.Materials.Texts, seg.ExportMaterial())
	}

	// Add bubble if present (deduplicated)
	if seg.Bubble != nil && !s.Materials.containsBubble(seg.Bubble.GlobalID) {
		s.Materials.Bubbles = append(s.Materials.Bubbles, seg.Bubble.ExportJSON())
	}

	// Add text effect if present (deduplicated)
	if seg.Effect != nil && !s.Materials.containsTextEffect(seg.Effect.GlobalID) {
		s.Materials.TextEffects = append(s.Materials.TextEffects, seg.Effect.ExportJSON())
	}

	// Add animations (deduplicated)
	if seg.Animations != nil && !s.Materials.containsAnimation(seg.Animations.AnimationID) {
		s.Materials.Animations = append(s.Materials.Animations, seg.Animations.ExportJSON())
	}

	// Add keyframe lists to extra_material_refs
	for _, kfList := range seg.KeyframeLists {
		found := false
		for _, ref := range seg.ExtraRefs {
			if ref == kfList.ListID {
				found = true
				break
			}
		}
		if !found {
			seg.ExtraRefs = append(seg.ExtraRefs, kfList.ListID)
		}
	}

	return nil
}

// AddEffectSegment adds an effect segment to an effect track
func (s *ScriptFile) AddEffectSegment(seg *EffectSegment, trackName string) error {
	track, err := s.GetTrack(trackName, TrackTypeEffect)
	if err != nil {
		return err
	}

	// Add segment to track
	if err := track.AddSegment(seg); err != nil {
		return err
	}

	// Add effect material (deduplicated)
	if !s.Materials.containsVideoEffect(seg.Effect.GlobalID) {
		s.Materials.VideoEffects = append(s.Materials.VideoEffects, seg.Effect.ExportJSON())
	}

	// Update duration
	if seg.End() > s.Duration {
		s.Duration = seg.End()
	}

	return nil
}

// AddFilterSegment adds a filter segment to a filter track
func (s *ScriptFile) AddFilterSegment(seg *FilterSegment, trackName string) error {
	track, err := s.GetTrack(trackName, TrackTypeFilter)
	if err != nil {
		return err
	}

	// Add segment to track
	if err := track.AddSegment(seg); err != nil {
		return err
	}

	// Add filter material (deduplicated)
	if !s.Materials.containsFilter(seg.Filter.GlobalID) {
		s.Materials.Filters = append(s.Materials.Filters, seg.Filter.ExportJSON())
	}

	// Update duration
	if seg.End() > s.Duration {
		s.Duration = seg.End()
	}

	return nil
}

// AddStickerSegment adds a sticker segment to a sticker track
func (s *ScriptFile) AddStickerSegment(seg *StickerSegment, trackName string) error {
	track, err := s.GetTrack(trackName, TrackTypeSticker)
	if err != nil {
		return err
	}

	// Add segment to track
	if err := track.AddSegment(seg); err != nil {
		return err
	}

	// Add sticker material
	s.Materials.Stickers = append(s.Materials.Stickers, seg.ExportMaterial())

	return nil
}

// AddVideoFile is a convenience function to add a video file to the timeline
func (s *ScriptFile) AddVideoFile(filePath string, targetTimerange *Timerange, trackName string, opts *VideoSegmentOptions) (*VideoSegment, error) {
	// Create material
	material, err := NewVideoMaterial(s.FFprobePath, filePath, "")
	if err != nil {
		return nil, fmt.Errorf("failed to create video material: %w", err)
	}

	// Create segment
	seg, err := NewVideoSegment(material, targetTimerange, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create video segment: %w", err)
	}

	// Add to track
	if err := s.AddVideoSegment(seg, trackName); err != nil {
		return nil, err
	}

	return seg, nil
}

// AddAudioFile is a convenience function to add an audio file to the timeline
func (s *ScriptFile) AddAudioFile(filePath string, targetTimerange *Timerange, trackName string, opts *AudioSegmentOptions) (*AudioSegment, error) {
	// Create material
	material, err := NewAudioMaterial(s.FFprobePath, filePath, "")
	if err != nil {
		return nil, fmt.Errorf("failed to create audio material: %w", err)
	}

	// Create segment
	seg, err := NewAudioSegment(material, targetTimerange, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create audio segment: %w", err)
	}

	// Add to track
	if err := s.AddAudioSegment(seg, trackName); err != nil {
		return nil, err
	}

	return seg, nil
}

// AddText is a convenience function to add a text segment
func (s *ScriptFile) AddText(text string, timerange *Timerange, trackName string, opts *TextSegmentOptions) (*TextSegment, error) {
	// Create segment
	seg := NewTextSegment(text, timerange, opts)

	// Add to track
	if err := s.AddTextSegment(seg, trackName); err != nil {
		return nil, err
	}

	return seg, nil
}

// SRTImportOptions SRT字幕导入的可选参数 / Optional parameters for SRT import
type SRTImportOptions struct {
	TextStyle     *TextStyle    // 字幕样式, 默认模拟剪映导入字幕时的样式
	ClipSettings  *ClipSettings // 图像调节设置, 默认模拟剪映导入字幕时的设置(底部偏移)
	RelativeIndex int           // 轨道相对层级, 默认为0
}

// DefaultSRTImportOptions 返回SRT导入默认选项 / Returns default SRT import options
func DefaultSRTImportOptions() *SRTImportOptions {
	return &SRTImportOptions{
		TextStyle: &TextStyle{
			Size:         5.0,
			Align:        1, // 居中
			AutoWrapping: true,
			MaxLineWidth: 0.82,
			Color:        []float64{1.0, 1.0, 1.0},
		},
		ClipSettings:  NewClipSettings(1.0, false, false, 0.0, 1.0, 1.0, 0.0, -0.8), // 底部偏移
		RelativeIndex: 0,
	}
}

// ImportSRT imports subtitles from an SRT file
func (s *ScriptFile) ImportSRT(filePath string, trackName string, timeOffset int64, opts ...*SRTImportOptions) error {
	srtOpts := DefaultSRTImportOptions()
	if len(opts) > 0 && opts[0] != nil {
		srtOpts = opts[0]
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read SRT file: %w", err)
	}

	// Parse SRT content
	entries := parseSRT(string(content))

	// Ensure text track exists
	trackExists := true
	if _, err := s.GetTrack(trackName, TrackTypeText); err != nil {
		trackExists = false
	}
	if !trackExists {
		if err := s.AddTrack(TrackTypeText, trackName, WithRelativeIndex(srtOpts.RelativeIndex)); err != nil {
			return err
		}
	}

	// Add each subtitle as a text segment
	for _, entry := range entries {
		startTime := entry.StartTime + timeOffset
		endTime := entry.EndTime + timeOffset
		duration := endTime - startTime

		seg := NewTextSegment(entry.Text, NewTimerange(startTime, duration), &TextSegmentOptions{
			Style:        srtOpts.TextStyle,
			ClipSettings: srtOpts.ClipSettings,
		})

		if err := s.AddTextSegment(seg, trackName); err != nil {
			return err
		}
	}

	return nil
}

// SRTEntry represents a single subtitle entry
type SRTEntry struct {
	Index     int
	StartTime int64
	EndTime   int64
	Text      string
}

// parseSRT parses SRT content into entries
func parseSRT(content string) []SRTEntry {
	entries := []SRTEntry{}

	// Split by double newlines
	blocks := strings.Split(strings.TrimSpace(content), "\n\n")

	srtPattern := regexp.MustCompile(`(\d{2}):(\d{2}):(\d{2}),(\d{3})`)

	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 3 {
			continue
		}

		// Find timestamp line
		var timestampLine string
		var textLines []string
		for i, line := range lines {
			if srtPattern.MatchString(line) {
				timestampLine = line
				textLines = lines[i+1:]
				break
			}
		}

		if timestampLine == "" {
			continue
		}

		// Parse timestamps
		times := srtPattern.FindAllString(timestampLine, 2)
		if len(times) < 2 {
			continue
		}

		startTime := parseSRTTime(times[0])
		endTime := parseSRTTime(times[1])

		entries = append(entries, SRTEntry{
			StartTime: startTime,
			EndTime:   endTime,
			Text:      strings.Join(textLines, "\n"),
		})
	}

	return entries
}

// parseSRTTime parses SRT timestamp to microseconds
func parseSRTTime(timeStr string) int64 {
	// Format: 00:00:00,000
	timeStr = strings.Replace(timeStr, ",", ":", 1)
	parts := strings.Split(timeStr, ":")
	if len(parts) != 4 {
		return 0
	}

	hours := int64(0)
	minutes := int64(0)
	seconds := int64(0)
	ms := int64(0)

	fmt.Sscanf(parts[0], "%d", &hours)
	fmt.Sscanf(parts[1], "%d", &minutes)
	fmt.Sscanf(parts[2], "%d", &seconds)
	fmt.Sscanf(parts[3], "%d", &ms)

	return hours*3600*SEC + minutes*60*SEC + seconds*SEC + ms*1000
}

// Dumps exports the script file content as a JSON String
func (s *ScriptFile) Dumps() (string, error) {
	// Update content with current values
	s.Content["fps"] = float64(s.FPS)
	s.Content["duration"] = s.Duration

	// Update platform info based on current OS
	osName := "windows"
	if runtime.GOOS == "darwin" {
		osName = "mac"
	} else if runtime.GOOS == "linux" {
		osName = "linux"
	}
	if platform, ok := s.Content["platform"].(map[string]interface{}); ok {
		platform["os"] = osName
	}
	if lmp, ok := s.Content["last_modified_platform"].(map[string]interface{}); ok {
		lmp["os"] = osName
	}

	// Update config
	if config, ok := s.Content["config"].(map[string]interface{}); ok {
		config["maintrack_adsorb"] = s.MaintrackAdsorb
		if s.OriginalSoundCount > 0 {
			base := jsonInt(config["original_sound_last_index"])
			if base < 1 {
				base = 1
			}
			config["original_sound_last_index"] = base + s.OriginalSoundCount
		}
	}

	// Update canvas config
	s.Content["canvas_config"] = map[string]interface{}{
		"width":  s.Width,
		"height": s.Height,
		"ratio":  "original",
	}

	// Update materials
	s.Content["materials"] = s.Materials.ExportJSON()

	// Export tracks (sorted by render_index)
	tracks := make([]*Track, 0, len(s.Tracks))
	for _, track := range s.Tracks {
		tracks = append(tracks, track)
	}

	// Sort tracks by render_index (稳定排序: 值越小越靠前)
	sortTracks := func(i, j int) bool {
		a, b := tracks[i], tracks[j]
		if a.RenderIndex != b.RenderIndex {
			return a.RenderIndex < b.RenderIndex
		}
		// render_index 相等时, 保持原顺序 (返回 true, 不交换)
		return true
	}

	// 简单的冒泡排序
	for i := 0; i < len(tracks)-1; i++ {
		for j := i + 1; j < len(tracks); j++ {
			if !sortTracks(i, j) {
				tracks[i], tracks[j] = tracks[j], tracks[i]
			}
		}
	}

	trackExports := make([]map[string]interface{}, len(tracks))
	for i, track := range tracks {
		trackExports[i] = track.ExportJSON()
	}
	s.Content["tracks"] = trackExports

	// Marshal to JSON
	jsonBytes, err := json.MarshalIndent(s.Content, "", "    ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal content to JSON: %w", err)
	}

	return string(jsonBytes), nil
}

// Dump writes the script file content to a file
func (s *ScriptFile) Dump(filePath string) error {
	content, err := s.Dumps()
	if err != nil {
		return err
	}

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Save saves the script file to the path set during creation
func (s *ScriptFile) Save() error {
	if s.SavePath == "" {
		return fmt.Errorf("save path not set")
	}

	// 复制素材到剪映素材库，并更新 path（素材面板依赖此路径）
	if err := s.syncMaterialsToLibrary(); err != nil {
		return fmt.Errorf("sync materials to library: %w", err)
	}

	if err := s.Dump(s.SavePath); err != nil {
		return err
	}

	// macOS requires both draft_content.json and draft_info.json
	// draft_info.json is an identical copy of draft_content.json
	if runtime.GOOS == "darwin" {
		draftInfoPath := filepath.Join(filepath.Dir(s.SavePath), "draft_info.json")
		if err := s.Dump(draftInfoPath); err != nil {
			return fmt.Errorf("failed to write draft_info.json: %w", err)
		}
	}

	// 同步 draft_meta_info.json（时长、素材库等）
	metaInfoPath := filepath.Join(filepath.Dir(s.SavePath), "draft_meta_info.json")
	if err := s.updateDraftMetaInfo(metaInfoPath); err != nil {
		return fmt.Errorf("failed to update draft_meta_info.json: %w", err)
	}

	s.LastSaveMetaVerify = nil
	expectedPanel := s.Materials.PanelMaterialEntryCount()
	if expectedPanel > 0 {
		report, err := VerifyDraftMetaInfo(metaInfoPath, expectedPanel)
		if err != nil {
			return fmt.Errorf("draft meta self-check failed: %w", err)
		}
		s.LastSaveMetaVerify = report
	}

	if s.WritePanelOnlyVirtualStore {
		if err := s.writeDraftVirtualStore(filepath.Dir(s.SavePath)); err != nil {
			return fmt.Errorf("failed to write draft_virtual_store.json: %w", err)
		}
	}

	return nil
}

// GetDuration returns the current duration of the script
func (s *ScriptFile) GetDuration() int64 {
	return s.Duration
}

// GetTrackCount returns the number of tracks
func (s *ScriptFile) GetTrackCount() int {
	return len(s.Tracks)
}

// StickerSegment represents a sticker segment on a track
type StickerSegment struct {
	BaseSegment
	ResourceID      string             `json:"resource_id"`
	SourceTimerange *Timerange         `json:"-"`
	Speed           *Speed             `json:"-"`
	Volume          float64            `json:"volume"`
	ClipSettings    *ClipSettings      `json:"-"`
	Animations      *SegmentAnimations `json:"-"`
	KeyframeLists   []*KeyframeList    `json:"-"`
	UniformScale    bool               `json:"-"`
	ExtraRefs       []string           `json:"extra_material_refs"`
}

// NewStickerSegment creates a new StickerSegment
func NewStickerSegment(resourceID string, timerange *Timerange) *StickerSegment {
	speedID := uuid.New().String()
	return &StickerSegment{
		BaseSegment: BaseSegment{
			SegmentID:       uuid.New().String(),
			MaterialID:      uuid.New().String(),
			TargetTimerange: timerange,
		},
		ResourceID:      resourceID,
		SourceTimerange: nil,
		Speed:           NewSpeed(speedID, 1.0),
		Volume:          1.0,
		ClipSettings:    NewDefaultClipSettings(),
		Animations:      nil,
		KeyframeLists:   []*KeyframeList{},
		UniformScale:    true,
		ExtraRefs:       []string{speedID},
	}
}

// ExportMaterial exports the sticker material as a map
func (s *StickerSegment) ExportMaterial() map[string]interface{} {
	return map[string]interface{}{
		"id":              s.MaterialID,
		"resource_id":     s.ResourceID,
		"sticker_id":      s.ResourceID,
		"source_platform": 1,
		"type":            "sticker",
	}
}

// ExportJSON exports the sticker segment as a map
func (s *StickerSegment) ExportJSON() map[string]interface{} {
	result := map[string]interface{}{
		// 通用片段字段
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
		"id":                          s.SegmentID,
		"material_id":                 s.MaterialID,
		"target_timerange":            s.TargetTimerange.ExportJSON(),

		// 媒体片段字段
		"source_timerange":    nil,
		"speed":               s.Speed.Speed,
		"volume":              s.Volume,
		"extra_material_refs": s.ExtraRefs,
		"is_tone_modify":      false,

		// 视觉片段字段
		"clip":          s.ClipSettings.ExportJSON(),
		"uniform_scale": map[string]interface{}{"on": s.UniformScale, "value": 1.0},

		// 关键帧
		"common_keyframes": s.exportKeyframes(),
		"keyframe_refs":    []interface{}{},
	}

	return result
}

// AddKeyframe 为贴纸片段添加关键帧 / Adds a keyframe to the sticker segment
func (s *StickerSegment) AddKeyframe(property KeyframeProperty, timeOffset int64, value float64) error {
	if (property == KeyframeScaleX || property == KeyframeScaleY) && s.UniformScale {
		s.UniformScale = false
	} else if property == KeyframeUniformScale {
		if !s.UniformScale {
			return fmt.Errorf("cannot set uniform_scale when scale_x or scale_y is already set")
		}
		property = KeyframeScaleX
	}

	for _, kfList := range s.KeyframeLists {
		if kfList.KeyframeProperty == property {
			kfList.Add(timeOffset, value)
			return nil
		}
	}
	kfList := NewKeyframeList(property)
	kfList.Add(timeOffset, value)
	s.KeyframeLists = append(s.KeyframeLists, kfList)
	s.ExtraRefs = append(s.ExtraRefs, kfList.ListID)
	return nil
}

// exportKeyframes 导出关键帧列表 / Exports keyframe lists
func (s *StickerSegment) exportKeyframes() []map[string]interface{} {
	if len(s.KeyframeLists) == 0 {
		return []map[string]interface{}{}
	}
	result := make([]map[string]interface{}, len(s.KeyframeLists))
	for i, kfList := range s.KeyframeLists {
		result[i] = kfList.ExportJSON()
	}
	return result
}

// End returns the end time
func (s *StickerSegment) End() int64 {
	return s.TargetTimerange.End()
}

// Overlaps checks if this segment overlaps with another
func (s *StickerSegment) Overlaps(other Segment) bool {
	return s.TargetTimerange.Overlaps(other.GetTargetTimerange())
}

// GetTargetTimerange returns the target timerange
func (s *StickerSegment) GetTargetTimerange() *Timerange {
	return s.TargetTimerange
}

// GetMaterialID returns the material ID
func (s *StickerSegment) GetMaterialID() string {
	return s.MaterialID
}

// GetSegmentID returns the segment ID
func (s *StickerSegment) GetSegmentID() string {
	return s.SegmentID
}
