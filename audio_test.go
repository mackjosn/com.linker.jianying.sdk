package jianying

import (
	"testing"
)

// TestNewAudioMaterial 测试创建音频素材
func TestNewAudioMaterial(t *testing.T) {
	// 这个测试需要实际的音频文件
	// 由于测试环境可能没有音频文件，这里只测试错误情况

	// 测试不存在的文件
	_, err := NewAudioMaterial("ffprobe", "nonexistent.mp3", "")
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

// TestAudioMaterialTypes 测试不同音频类型的支持
func TestAudioMaterialTypes(t *testing.T) {
	// 列出支持的音频格式
	supportedFormats := []string{
		".mp3",  // MPEG audio layer 3
		".wav",  // Waveform Audio File
		".m4a",  // MPEG-4 audio
		".aac",  // Advanced Audio Coding
		".flac", // Free Lossless Audio Codec
		".ogg",  // Ogg Vorbis
		".mp4",  // MP4 container with audio track
		".mov",  // QuickTime container with audio track
		".avi",  // AVI container with audio track
	}

	t.Logf("支持的音频格式: %v", supportedFormats)

	// 注意: 这里只是记录支持的格式，实际测试需要真实文件
	// MP4/MOV/AVI 等容器格式需要包含音频轨道才能被识别为音频素材
}

// TestAudioMaterialExportJSON 测试音频素材导出
func TestAudioMaterialExportJSON(t *testing.T) {
	material := &AudioMaterial{
		MaterialID:   "test-id-123",
		MaterialName: "测试音频",
		Path:         "/path/to/audio.mp3",
		Duration:     5000000, // 5秒
		MusicID:      "music-id-456",
	}

	json := material.ExportJSON()

	// 验证导出字段
	if json["id"] != material.MaterialID {
		t.Errorf("expected id %s, got %s", material.MaterialID, json["id"])
	}
	if json["name"] != material.MaterialName {
		t.Errorf("expected name %s, got %s", material.MaterialName, json["name"])
	}
	if json["type"] != "extract_music" {
		t.Errorf("expected type extract_music, got %s", json["type"])
	}
	if json["duration"] != material.Duration {
		t.Errorf("expected duration %d, got %v", material.Duration, json["duration"])
	}
}

func TestVideoOriginalSoundMaterialExport(t *testing.T) {
	material := &AudioMaterial{
		MaterialID:           "AUDIO-MAT-ID",
		MaterialName:           "2",
		Path:                   "/path/to/video.mp4",
		Duration:               242466666,
		LocalMaterialID:        "87713322-C3CC-4570-AE5D-1BFD062BC0FE",
		IsVideoOriginalSound:   true,
	}

	j := material.ExportForDraftContent(false)
	if j["type"] != "video_original_sound" {
		t.Fatalf("expected video_original_sound, got %v", j["type"])
	}
	if j["local_material_id"] != material.LocalMaterialID {
		t.Fatalf("expected shared local_material_id, got %v", j["local_material_id"])
	}
	if j["music_id"] != "" {
		t.Fatalf("expected empty music_id, got %v", j["music_id"])
	}
	if j["path"] != material.Path {
		t.Fatalf("expected video path preserved, got %v", j["path"])
	}
}

func TestAudioMaterialExportTimelineJSON(t *testing.T) {
	material := &AudioMaterial{
		MaterialID:   "test-id-123",
		MaterialName: "配音",
		Path:         "/path/to/audio.wav",
		Duration:     5000000,
		MusicID:      "music-id-456",
	}

	json := material.ExportTimelineJSON()
	if json["local_material_id"] != "" {
		t.Errorf("expected empty local_material_id, got %v", json["local_material_id"])
	}
	if json["music_id"] != "" {
		t.Errorf("expected empty music_id, got %v", json["music_id"])
	}
	if json["path"] != material.Path {
		t.Errorf("expected path preserved, got %v", json["path"])
	}
}
