package jianying

import (
	"os"
	"os/exec"
	"path/filepath"
)

func firstVideoPath(m *ScriptMaterial) string {
	for _, v := range m.PanelVideos {
		if p, _ := v["path"].(string); p != "" {
			return p
		}
	}
	for _, v := range m.Videos {
		if p, _ := v["path"].(string); p != "" {
			return p
		}
	}
	return ""
}

// makeDraftCover 用 ffmpeg 从首个视频截取封面，与 jianying-importer 一致。
func makeDraftCover(draftDir, videoPath string) string {
	if videoPath == "" {
		return ""
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return ""
	}
	coverPath := filepath.Join(draftDir, "draft_cover.jpg")
	cmd := exec.Command("ffmpeg", "-y", "-ss", "0", "-i", videoPath,
		"-frames:v", "1", "-vf", "scale=480:-1", "-q:v", "3", coverPath)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(coverPath)
		return ""
	}
	if info, err := os.Stat(coverPath); err != nil || info.Size() == 0 {
		_ = os.Remove(coverPath)
		return ""
	}
	return "draft_cover.jpg"
}
