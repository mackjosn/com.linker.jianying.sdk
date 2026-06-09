package jianying

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveWritesFlatDraftMaterials(t *testing.T) {
	videoPath := `E:\demo\珀莱雅红宝石水乳面霜.mp4`
	if _, err := os.Stat(videoPath); err != nil {
		t.Skip("demo video not available")
	}

	dir := t.TempDir()
	draftDir := filepath.Join(dir, "draft_test")
	folder := &DraftFolder{FolderPath: dir, FFprobePath: "ffprobe"}

	script, err := folder.CreateDraft("draft_test", 1920, 1080, &CreateDraftOptions{AllowReplace: true})
	if err != nil {
		t.Fatal(err)
	}

	if err := script.AddTrack(TrackTypeVideo, "", WithMute(true)); err != nil {
		t.Fatal(err)
	}

	mat, err := NewVideoMaterial("ffprobe", videoPath, "")
	if err != nil {
		t.Fatal(err)
	}
	seg, err := NewVideoSegment(mat, NewTimerange(0, mat.Duration), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := script.AddVideoSegment(seg, ""); err != nil {
		t.Fatal(err)
	}

	if err := script.Save(); err != nil {
		t.Fatal(err)
	}

	metaPath := filepath.Join(draftDir, "draft_meta_info.json")
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal(err)
	}
	var meta map[string]interface{}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}

	mats, ok := meta["draft_materials"].([]interface{})
	if !ok || len(mats) == 0 {
		t.Fatalf("draft_materials missing or empty: %v", meta["draft_materials"])
	}
	firstBucket, ok := mats[0].(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected entry type: %T", mats[0])
	}
	values, ok := firstBucket["value"].([]interface{})
	if !ok || len(values) == 0 {
		t.Fatalf("type 0 bucket empty: %v", firstBucket)
	}
	first, ok := values[0].(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected entry type: %T", values[0])
	}
	if first["metetype"] != "video" {
		t.Fatalf("expected metetype video, got %v", first["metetype"])
	}
	filePath, _ := first["file_Path"].(string)
	if filePath == "" {
		t.Fatal("file_Path should not be empty")
	}
	if filepath.Base(filePath) == filepath.Base(videoPath) {
		t.Fatalf("expected hashed filename in materials dir, got %s", filePath)
	}
}
