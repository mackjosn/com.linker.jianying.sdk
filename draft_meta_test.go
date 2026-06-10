package jianying

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildDraftMaterials(t *testing.T) {
	dir := t.TempDir()
	videoPath := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(videoPath, []byte("fake-video"), 0644); err != nil {
		t.Fatal(err)
	}
	audioPath := filepath.Join(dir, "bgm.mp3")
	if err := os.WriteFile(audioPath, []byte("fake-audio"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewScriptMaterial()
	m.PanelVideos = append(m.PanelVideos, map[string]interface{}{
		"id":       "vid-1",
		"path":     videoPath,
		"duration": int64(5_000_000),
		"width":    1920,
		"height":   1080,
		"type":     "video",
	})
	m.PanelAudios = append(m.PanelAudios, map[string]interface{}{
		"id":       "aud-1",
		"path":     audioPath,
		"duration": int64(3_000_000),
	})

	list, totalSize, err := buildDraftMaterials(m)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 materials, got %d", len(list))
	}
	if totalSize != int64(len("fake-video")+len("fake-audio")) {
		t.Fatalf("unexpected total size: %d", totalSize)
	}

	foundVideo := false
	for _, item := range list {
		if item["metetype"] == "video" {
			foundVideo = true
			if item["file_Path"] != videoPath {
				t.Fatalf("unexpected video path: %v", item["file_Path"])
			}
		}
	}
	if !foundVideo {
		t.Fatal("video material not found in draft_materials")
	}
	if md5, _ := list[0]["md5"].(string); md5 == "" {
		t.Fatal("expected non-empty md5 for panel material")
	}
}

func TestFileMD5HexWithRetry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.bin")
	if err := os.WriteFile(path, []byte("retry-md5-test"), 0644); err != nil {
		t.Fatal(err)
	}

	md5Hex, err := fileMD5HexWithRetry(path, 3, md5RetryDelay)
	if err != nil {
		t.Fatalf("md5 retry failed: %v", err)
	}
	if len(md5Hex) != 32 {
		t.Fatalf("expected 32-char md5, got %q", md5Hex)
	}
}

func TestVerifyDraftMetaInfo(t *testing.T) {
	dir := t.TempDir()
	videoPath := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(videoPath, []byte("verify-test-video"), 0644); err != nil {
		t.Fatal(err)
	}

	m := NewScriptMaterial()
	m.PanelVideos = append(m.PanelVideos, map[string]interface{}{
		"id":       "vid-1",
		"path":     videoPath,
		"duration": int64(5_000_000),
		"width":    1920,
		"height":   1080,
		"type":     "video",
	})

	metaPath := filepath.Join(dir, "draft_meta_info.json")
	meta := map[string]interface{}{
		"draft_materials": []interface{}{
			map[string]interface{}{"type": 0, "value": []interface{}{}},
		},
		"tm_duration": int64(5_000_000),
	}
	b, _ := json.Marshal(meta)
	if err := os.WriteFile(metaPath, b, 0644); err != nil {
		t.Fatal(err)
	}

	script := &ScriptFile{Materials: m, SavePath: filepath.Join(dir, "draft_content.json")}
	if err := script.updateDraftMetaInfo(metaPath); err != nil {
		t.Fatal(err)
	}

	report, err := VerifyDraftMetaInfo(metaPath, 1)
	if err != nil {
		t.Fatalf("verify failed: %v", err)
	}
	if report.ExpectedCount != 1 || report.ActualCount != 1 {
		t.Fatalf("unexpected counts: %+v", report)
	}
	if report.Entries[0].MD5 == "" {
		t.Fatal("expected non-empty md5 in verify report")
	}

	// 空 md5 应自检失败
	badMeta := map[string]interface{}{
		"draft_materials": []interface{}{
			map[string]interface{}{
				"type": float64(0),
				"value": []interface{}{
					map[string]interface{}{
						"id":        "BAD",
						"file_Path": videoPath,
						"md5":       "",
					},
				},
			},
		},
	}
	badJSON, _ := json.Marshal(badMeta)
	badPath := filepath.Join(dir, "bad_meta.json")
	if err := os.WriteFile(badPath, badJSON, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyDraftMetaInfo(badPath, 1); err == nil {
		t.Fatal("expected verify error for empty md5")
	}
}

func TestNewScriptFileUniqueContentID(t *testing.T) {
	a, err := NewScriptFile(720, 1280, 30, false, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewScriptFile(720, 1280, 30, false, "")
	if err != nil {
		t.Fatal(err)
	}
	idA, _ := a.Content["id"].(string)
	idB, _ := b.Content["id"].(string)
	if idA == "" || idB == "" {
		t.Fatalf("content id should not be empty: %q %q", idA, idB)
	}
	if idA == idB {
		t.Fatalf("content ids should be unique, both %q", idA)
	}
	if idA == "91E08AC5-22FB-47e2-9AA0-7DC300FAEA2B" {
		t.Fatal("content id should not use template default")
	}
}

func TestTrackMuteSetsSegmentVolumeZero(t *testing.T) {
	track := NewTrack(TrackTypeAudio, "audio", 0, true, true)
	seg := &AudioSegment{
		BaseSegment: BaseSegment{
			SegmentID:       "seg-1",
			MaterialID:      "mat-1",
			TargetTimerange: NewTimerange(0, 1_000_000),
		},
		SourceTimerange:   NewTimerange(0, 1_000_000),
		Speed:             NewSpeed("speed-1", 1.0),
		Volume:            0.8,
		ExtraMaterialRefs: []string{"speed-1"},
	}
	if err := track.AddSegment(seg); err != nil {
		t.Fatal(err)
	}

	exported := track.ExportJSON()
	segments, ok := exported["segments"].([]map[string]interface{})
	if !ok || len(segments) != 1 {
		t.Fatalf("unexpected segments export: %#v", exported["segments"])
	}
	if vol, _ := segments[0]["volume"].(float64); vol != 0 {
		t.Fatalf("muted track segment volume should be 0, got %v", segments[0]["volume"])
	}
	if attr, _ := exported["attribute"].(int); attr != 1 {
		t.Fatalf("muted track attribute should be 1, got %v", exported["attribute"])
	}
}
