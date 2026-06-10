package jianying

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// AudioMaterial 音频素材 / Audio material
type AudioMaterial struct {
	MaterialID           string `json:"id"`
	MaterialName         string `json:"name"`
	Path                 string `json:"path"`
	Duration             int64  `json:"duration"`
	MusicID              string `json:"music_id"`
	LocalMaterialID      string `json:"local_material_id"`
	IsVideoOriginalSound bool   `json:"-"`
}

// NewAudioMaterial 从文件路径创建音频素材 / Creates a new AudioMaterial from a file path
func NewAudioMaterial(ffprobePath string, filePath string, materialName string) (*AudioMaterial, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, err
	}

	if materialName == "" {
		materialName = filepath.Base(absPath)
	}

	// 使用ffprobe获取时长 / Get audio duration using ffprobe
	duration, err := getAudioDuration(ffprobePath, absPath)
	if err != nil {
		return nil, err
	}

	mat := &AudioMaterial{
		MaterialID:   newMaterialID(),
		MaterialName: materialName,
		Path:         absPath,
		Duration:     duration,
	}
	finalizeAudioMaterial(mat)
	return mat, nil
}

// NewAudioMaterialWithDuration 创建指定时长的音频素材(不依赖ffprobe) / Creates an AudioMaterial with a given duration (no ffprobe dependency)
func NewAudioMaterialWithDuration(filePath string, duration int64, materialName string) (*AudioMaterial, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, err
	}

	if materialName == "" {
		materialName = filepath.Base(absPath)
	}

	mat := &AudioMaterial{
		MaterialID:   newMaterialID(),
		MaterialName: materialName,
		Path:         absPath,
		Duration:     duration,
	}
	finalizeAudioMaterial(mat)
	return mat, nil
}

// finalizeAudioMaterial 确保 music_id 与 id 一致（分离原声除外）
func finalizeAudioMaterial(a *AudioMaterial) {
	if a.IsVideoOriginalSound {
		return
	}
	if a.MusicID == "" {
		a.MusicID = a.MaterialID
	}
}

// NewVideoOriginalSoundMaterial 创建从视频分离的原声音频素材（type=video_original_sound）。
// localMaterialID 须与源视频的 local_material_id 一致。
func NewVideoOriginalSoundMaterial(videoPath, videoLocalMaterialID string, duration int64, materialName string) (*AudioMaterial, error) {
	absPath, err := filepath.Abs(videoPath)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, err
	}
	if materialName == "" {
		materialName = filepath.Base(absPath)
	}
	localID := videoLocalMaterialID
	if localID == "" {
		localID = newMaterialID()
	}
	return &AudioMaterial{
		MaterialID:           newMaterialID(),
		MaterialName:         materialName,
		Path:                 absPath,
		Duration:             duration,
		LocalMaterialID:      strings.ToUpper(localID),
		IsVideoOriginalSound: true,
		MusicID:              "",
	}, nil
}

// getAudioDuration 使用ffprobe获取音频文件时长 / Gets the duration of an audio file using ffprobe
// 支持纯音频文件(mp3, wav等)和包含音频轨道的视频文件(mp4, mov等)
func getAudioDuration(ffprobePath string, filePath string) (int64, error) {
	// 先检查是否有音频轨道 / First check for audio streams
	cmd := exec.Command(ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_streams",
		"-select_streams", "a",
		filePath,
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe execution failed: %w", err)
	}

	// 解析JSON输出 / Parse JSON output
	var result struct {
		Streams []struct {
			Duration  string `json:"duration"`
			CodecType string `json:"codec_type"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return 0, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	// 验证是否有音频轨道 / Verify audio stream exists
	if len(result.Streams) == 0 {
		return 0, fmt.Errorf("file does not contain an audio stream: %s", filePath)
	}

	// 优先从音频流获取时长 / Prefer duration from audio stream
	durationStr := result.Streams[0].Duration
	if durationStr == "" || durationStr == "N/A" {
		// 回退到从format获取 / Fallback to format duration
		cmd2 := exec.Command(ffprobePath,
			"-v", "quiet",
			"-print_format", "json",
			"-show_format",
			filePath,
		)
		output2, err := cmd2.Output()
		if err != nil {
			return 0, fmt.Errorf("ffprobe execution failed: %w", err)
		}

		var formatResult struct {
			Format struct {
				Duration string `json:"duration"`
			} `json:"format"`
		}
		if err := json.Unmarshal(output2, &formatResult); err != nil {
			return 0, fmt.Errorf("failed to parse ffprobe output: %w", err)
		}
		durationStr = formatResult.Format.Duration
	}

	if durationStr == "" || durationStr == "N/A" {
		return 0, fmt.Errorf("no duration found in audio file")
	}

	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration: %w", err)
	}

	return int64(duration * 1e6), nil // 秒转微秒
}

// ExportTimelineJSON 导出时间轴音频素材（不登记素材库）。
// local_material_id / music_id 留空，避免剪映 10.8+ 打开时写入 draft_virtual_store 并出现在「素材导入」。
func (a *AudioMaterial) ExportTimelineJSON() map[string]interface{} {
	return a.ExportForDraftContent(false)
}

// ExportForDraftContent 按剪映 draft_content 规则导出音频素材。
func (a *AudioMaterial) ExportForDraftContent(syncToLibrary bool) map[string]interface{} {
	if a.IsVideoOriginalSound {
		return a.exportVideoOriginalSoundJSON()
	}
	finalizeAudioMaterial(a)
	j := map[string]interface{}{
		"app_id":               0,
		"category_id":          "",
		"category_name":        "local",
		"check_flag":           3,
		"copyright_limit_type": "none",
		"duration":             a.Duration,
		"effect_id":            "",
		"formula_id":           "",
		"id":                   a.MaterialID,
		"local_material_id":    a.MaterialID,
		"music_id":             a.MusicID,
		"name":                 a.MaterialName,
		"path":                 a.Path,
		"source_platform":      0,
		"type":                 "extract_music",
		"wave_points":          []interface{}{},
	}
	if !syncToLibrary {
		j["local_material_id"] = ""
		j["music_id"] = ""
	}
	return j
}

func (a *AudioMaterial) exportVideoOriginalSoundJSON() map[string]interface{} {
	localID := a.LocalMaterialID
	if localID == "" {
		localID = a.MaterialID
	}
	name := a.MaterialName
	if name == "" {
		name = filepath.Base(a.Path)
	}
	return map[string]interface{}{
		"app_id":               0,
		"category_id":          "",
		"category_name":        "",
		"check_flag":           1,
		"copyright_limit_type": "none",
		"duration":             a.Duration,
		"effect_id":            "",
		"formula_id":           "",
		"id":                   a.MaterialID,
		"local_material_id":    localID,
		"music_id":             "",
		"name":                 name,
		"path":                 a.Path,
		"source_platform":      0,
		"type":                 "video_original_sound",
		"wave_points":          []interface{}{},
	}
}

// ExportJSON 导出音频素材为JSON / Exports the audio material as JSON
func (a *AudioMaterial) ExportJSON() map[string]interface{} {
	return a.ExportForDraftContent(true)
}

// AudioFade 音频淡入淡出效果 / Audio fade in/out effect
type AudioFade struct {
	FadeID      string `json:"id"`
	InDuration  int64  `json:"fade_in_duration"`
	OutDuration int64  `json:"fade_out_duration"`
	FadeType    int    `json:"fade_type"`
}

// NewAudioFade 创建淡入淡出效果 / Creates a new AudioFade
func NewAudioFade(inDuration, outDuration int64) *AudioFade {
	return &AudioFade{
		FadeID:      uuid.New().String(),
		InDuration:  inDuration,
		OutDuration: outDuration,
		FadeType:    0,
	}
}

// ExportJSON 导出淡入淡出为JSON / Exports the audio fade as JSON
func (a *AudioFade) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"id":                a.FadeID,
		"fade_in_duration":  a.InDuration,
		"fade_out_duration": a.OutDuration,
		"fade_type":         a.FadeType,
		"type":              "audio_fade",
	}
}

// AudioEffect 音频特效(场景音) / Audio effect (scene sound)
type AudioEffect struct {
	Name          string                   `json:"name"`
	EffectID      string                   `json:"id"`
	ResourceID    string                   `json:"resource_id"`
	CategoryID    string                   `json:"category_id"`
	CategoryName  string                   `json:"category_name"`
	CategoryIndex int                      `json:"sub_type"`
	Params        []map[string]interface{} `json:"audio_adjust_params"`
}

// NewAudioEffect 创建音频特效 / Creates a new AudioEffect
func NewAudioEffect(name, effectID, resourceID string, categoryIndex int) *AudioEffect {
	return &AudioEffect{
		Name:          name,
		EffectID:      uuid.New().String(),
		ResourceID:    resourceID,
		CategoryID:    "sound_effect",
		CategoryName:  "场景音",
		CategoryIndex: categoryIndex,
		Params:        []map[string]interface{}{},
	}
}

// ExportJSON 导出音频特效为JSON / Exports the audio effect as JSON
func (a *AudioEffect) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"audio_adjust_params": a.Params,
		"category_id":         a.CategoryID,
		"category_name":       a.CategoryName,
		"id":                  a.EffectID,
		"is_ugc":              false,
		"name":                a.Name,
		"production_path":     "",
		"resource_id":         a.ResourceID,
		"speaker_id":          "",
		"sub_type":            a.CategoryIndex,
		"time_range":          map[string]interface{}{"duration": 0, "start": 0},
		"type":                "audio_effect",
	}
}
