package jianying

import (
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

	list, totalSize := buildDraftMaterials(m)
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
