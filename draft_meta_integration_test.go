package jianying

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateDraftMetaInfoWritesFlatMaterials(t *testing.T) {
	dir := t.TempDir()
	draftDir := filepath.Join(dir, "test_draft")
	if err := os.MkdirAll(draftDir, 0755); err != nil {
		t.Fatal(err)
	}

	videoPath := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(videoPath, []byte("fake-video-content"), 0644); err != nil {
		t.Fatal(err)
	}

	metaPath := filepath.Join(draftDir, "draft_meta_info.json")
	meta := map[string]interface{}{
		"draft_materials": []interface{}{
			map[string]interface{}{"type": 0, "value": []interface{}{}},
			map[string]interface{}{"type": 1, "value": []interface{}{}},
		},
		"tm_duration": 0,
	}
	b, _ := json.Marshal(meta)
	if err := os.WriteFile(metaPath, b, 0644); err != nil {
		t.Fatal(err)
	}

	script, err := NewScriptFile(1920, 1080, 30, true, "ffprobe")
	if err != nil {
		t.Fatal(err)
	}
	script.SavePath = filepath.Join(draftDir, "draft_content.json")
	script.Materials.PanelVideos = append(script.Materials.PanelVideos, map[string]interface{}{
		"id":       "vid-1",
		"path":     videoPath,
		"duration": int64(5_000_000),
		"width":    1920,
		"height":   1080,
		"type":     "video",
	})

	if err := script.updateDraftMetaInfo(metaPath); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}

	mats, ok := out["draft_materials"].([]interface{})
	if !ok || len(mats) == 0 {
		t.Fatalf("draft_materials type = %T", out["draft_materials"])
	}
	bucket, ok := mats[0].(map[string]interface{})
	if !ok {
		t.Fatal("expected type 0 bucket")
	}
	if typ, _ := bucket["type"].(float64); typ != 0 {
		t.Fatalf("expected type 0 bucket first, got %v", bucket["type"])
	}
	values, ok := bucket["value"].([]interface{})
	if !ok || len(values) != 1 {
		t.Fatalf("expected 1 video in type 0 bucket, got %v", bucket["value"])
	}
	first, ok := values[0].(map[string]interface{})
	if !ok {
		t.Fatalf("material entry type = %T", values[0])
	}
	if first["metetype"] != "video" {
		t.Fatalf("unexpected metetype: %v", first["metetype"])
	}
}

func TestUpdateDraftMetaInfoPutsAudioInType0Bucket(t *testing.T) {
	dir := t.TempDir()
	draftDir := filepath.Join(dir, "test_draft")
	if err := os.MkdirAll(draftDir, 0755); err != nil {
		t.Fatal(err)
	}

	audioPath := filepath.Join(dir, "bgm.mp3")
	if err := os.WriteFile(audioPath, []byte("fake-audio-content"), 0644); err != nil {
		t.Fatal(err)
	}

	metaPath := filepath.Join(draftDir, "draft_meta_info.json")
	meta := map[string]interface{}{
		"draft_materials": []interface{}{
			map[string]interface{}{"type": 0, "value": []interface{}{}},
			map[string]interface{}{"type": 1, "value": []interface{}{}},
		},
		"tm_duration": 0,
	}
	b, _ := json.Marshal(meta)
	if err := os.WriteFile(metaPath, b, 0644); err != nil {
		t.Fatal(err)
	}

	script, err := NewScriptFile(1920, 1080, 30, true, "ffprobe")
	if err != nil {
		t.Fatal(err)
	}
	script.SavePath = filepath.Join(draftDir, "draft_content.json")
	script.Materials.PanelAudios = append(script.Materials.PanelAudios, map[string]interface{}{
		"id":       "aud-1",
		"path":     audioPath,
		"duration": int64(3_000_000),
		"name":     "测试音频.mp3",
	})

	if err := script.updateDraftMetaInfo(metaPath); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}

	mats, ok := out["draft_materials"].([]interface{})
	if !ok || len(mats) == 0 {
		t.Fatalf("draft_materials type = %T", out["draft_materials"])
	}
	bucket, ok := mats[0].(map[string]interface{})
	if !ok {
		t.Fatal("expected type 0 bucket")
	}
	values, ok := bucket["value"].([]interface{})
	if !ok || len(values) != 1 {
		t.Fatalf("expected 1 audio in type 0 bucket, got %v", bucket["value"])
	}
	first, ok := values[0].(map[string]interface{})
	if !ok {
		t.Fatalf("material entry type = %T", values[0])
	}
	if first["metetype"] != "music" {
		t.Fatalf("unexpected metetype: %v", first["metetype"])
	}
	if first["extra_info"] != "测试音频.mp3" {
		t.Fatalf("unexpected extra_info: %v", first["extra_info"])
	}
	if _, ok := first["roughcut_time_range"]; !ok {
		t.Fatal("music entry should include roughcut_time_range")
	}

	type1, ok := mats[1].(map[string]interface{})
	if !ok {
		t.Fatal("expected type 1 bucket")
	}
	type1Values, ok := type1["value"].([]interface{})
	if !ok || len(type1Values) != 0 {
		t.Fatalf("type 1 bucket should stay empty, got %v", type1["value"])
	}
}

func TestUpdateDraftMetaInfoPreservesPanelImportOrder(t *testing.T) {
	dir := t.TempDir()
	draftDir := filepath.Join(dir, "test_draft")
	if err := os.MkdirAll(draftDir, 0755); err != nil {
		t.Fatal(err)
	}

	videoPath := filepath.Join(dir, "clip.mp4")
	audioPath := filepath.Join(dir, "bgm.mp3")
	if err := os.WriteFile(videoPath, []byte("fake-video"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(audioPath, []byte("fake-audio"), 0644); err != nil {
		t.Fatal(err)
	}

	metaPath := filepath.Join(draftDir, "draft_meta_info.json")
	meta := map[string]interface{}{
		"draft_materials": []interface{}{
			map[string]interface{}{"type": 0, "value": []interface{}{}},
		},
		"tm_duration": 0,
	}
	b, _ := json.Marshal(meta)
	if err := os.WriteFile(metaPath, b, 0644); err != nil {
		t.Fatal(err)
	}

	script, err := NewScriptFile(1920, 1080, 30, true, "ffprobe")
	if err != nil {
		t.Fatal(err)
	}
	script.SavePath = filepath.Join(draftDir, "draft_content.json")

	script.Materials.PanelItems = append(script.Materials.PanelItems, map[string]interface{}{
		"id": "vid-1", "path": videoPath, "duration": int64(5_000_000),
		"type": "video", "material_name": "first.mp4", "width": 720, "height": 1280,
	})
	script.Materials.PanelItems = append(script.Materials.PanelItems, map[string]interface{}{
		"id": "aud-1", "path": audioPath, "duration": int64(3_000_000),
		"type": "extract_music", "name": "second.mp3",
	})
	script.Materials.PanelItems = append(script.Materials.PanelItems, map[string]interface{}{
		"id": "vid-2", "path": videoPath, "duration": int64(4_000_000),
		"type": "video", "material_name": "third.mp4", "width": 720, "height": 1280,
	})

	if err := script.updateDraftMetaInfo(metaPath); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	mats := out["draft_materials"].([]interface{})
	bucket := mats[0].(map[string]interface{})
	values := bucket["value"].([]interface{})
	if len(values) != 3 {
		t.Fatalf("expected 3 imports, got %d", len(values))
	}
	names := []string{
		values[0].(map[string]interface{})["extra_info"].(string),
		values[1].(map[string]interface{})["extra_info"].(string),
		values[2].(map[string]interface{})["extra_info"].(string),
	}
	if names[0] != "first.mp4" || names[1] != "second.mp3" || names[2] != "third.mp4" {
		t.Fatalf("unexpected import order/names: %v", names)
	}
	firstEntry := values[0].(map[string]interface{})
	secondEntry := values[1].(map[string]interface{})
	if jsonInt64(secondEntry["import_time_ms"]) <= jsonInt64(firstEntry["import_time_ms"]) {
		t.Fatalf("import_time_ms should increase with panel order")
	}
}
