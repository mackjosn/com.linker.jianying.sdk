package jianying

import (
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// newMaterialID 生成与 jianying-importer 一致的大写 UUID
func newMaterialID() string {
	return strings.ToUpper(uuid.New().String())
}

// hashMaterialFileName 生成 ASCII 文件名，避免中文路径导致素材库无法索引
func hashMaterialFileName(src string) string {
	ext := filepath.Ext(src)
	if ext == "" {
		ext = ".bin"
	}
	sum := sha1.Sum([]byte(filepath.Clean(strings.ToLower(src))))
	return fmt.Sprintf("%x%s", sum[:4], ext)
}

// syncMaterialsToLibrary 将本地素材复制到剪映素材库目录，并更新 materials 中的 path。
func (s *ScriptFile) syncMaterialsToLibrary() error {
	if s.SavePath == "" {
		return nil
	}

	paths, err := LoadJianyingPaths()
	if err != nil {
		return fmt.Errorf("load jianying paths: %w", err)
	}
	if paths.MaterialsDir == "" {
		return nil
	}

	destDir := s.MaterialsImportDir
	if destDir == "" {
		stamp := time.Now().Format("20060102_150405")
		destDir = filepath.Join(paths.MaterialsDir, "imported_"+stamp)
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("create materials dir: %w", err)
	}

	pathMap := make(map[string]string)

	copyOne := func(src string) (string, error) {
		if src == "" {
			return "", nil
		}
		if dst, ok := pathMap[src]; ok {
			return dst, nil
		}
		lowerDest := strings.ToLower(destDir)
		if strings.HasPrefix(strings.ToLower(src), lowerDest) {
			pathMap[src] = src
			return src, nil
		}
		if _, err := os.Stat(src); err != nil {
			return "", fmt.Errorf("material file not found: %s", src)
		}
		dst := filepath.Join(destDir, hashMaterialFileName(src))
		if err := copyFile(src, dst); err != nil {
			return "", err
		}
		pathMap[src] = dst
		return dst, nil
	}

	normalizeIDs := func(item map[string]interface{}) {
		if id, ok := item["id"].(string); ok && id != "" {
			nid := strings.ToUpper(id)
			item["id"] = nid
			item["local_material_id"] = nid
			if _, has := item["material_id"]; has {
				item["material_id"] = nid
			}
		}
	}

	normalizeItem := func(item map[string]interface{}, preserveDisplayName bool) error {
		normalizeIDs(item)
		displayName := ""
		if preserveDisplayName {
			displayName = panelItemDisplayName(item)
		} else {
			displayName = timelineItemDisplayName(item)
		}
		src, _ := item["path"].(string)
		if src == "" {
			return nil
		}
		dst, err := copyOne(src)
		if err != nil {
			return err
		}
		item["path"] = dst
		if displayName != "" {
			if _, has := item["material_name"]; has {
				item["material_name"] = displayName
			}
			if _, has := item["name"]; has {
				item["name"] = displayName
			}
		} else {
			base := filepath.Base(dst)
			item["material_name"] = base
			if _, has := item["name"]; has {
				item["name"] = base
			}
		}
		return nil
	}

	copyTimeline := s.SyncTimelineMaterialsToLibrary || s.CopyTimelineMediaToMaterialsDir
	if copyTimeline {
		for i := range s.Materials.Videos {
			if err := normalizeItem(s.Materials.Videos[i], false); err != nil {
				return err
			}
		}
		for i := range s.Materials.Audios {
			if isVideoOriginalSoundMaterial(s.Materials.Audios[i]) {
				if err := syncVideoOriginalSoundPath(s.Materials.Audios[i], copyOne); err != nil {
					return err
				}
				continue
			}
			if err := normalizeItem(s.Materials.Audios[i], false); err != nil {
				return err
			}
		}
	} else {
		for i := range s.Materials.Videos {
			normalizeIDs(s.Materials.Videos[i])
		}
		for i := range s.Materials.Audios {
			if isVideoOriginalSoundMaterial(s.Materials.Audios[i]) {
				if id, ok := s.Materials.Audios[i]["id"].(string); ok && id != "" {
					s.Materials.Audios[i]["id"] = strings.ToUpper(id)
				}
				continue
			}
			normalizeIDs(s.Materials.Audios[i])
		}
	}
	if !s.SyncTimelineMaterialsToLibrary {
		for i := range s.Materials.Audios {
			if isVideoOriginalSoundMaterial(s.Materials.Audios[i]) {
				continue
			}
			// 时间轴音频不登记素材库：保持 library 关联字段为空
			s.Materials.Audios[i]["local_material_id"] = ""
			s.Materials.Audios[i]["music_id"] = ""
		}
	}
	for i := range s.Materials.PanelVideos {
		if err := normalizeItem(s.Materials.PanelVideos[i], true); err != nil {
			return err
		}
	}
	for i := range s.Materials.PanelAudios {
		if err := normalizeItem(s.Materials.PanelAudios[i], true); err != nil {
			return err
		}
	}

	for _, track := range s.Tracks {
		for _, seg := range track.Segments {
			switch v := seg.(type) {
			case *VideoSegment:
				if v.Material != nil {
					v.Material.MaterialID = strings.ToUpper(v.Material.MaterialID)
					v.Material.LocalMaterialID = v.Material.MaterialID
					if copyTimeline {
						if dst, ok := pathMap[v.Material.Path]; ok {
							v.Material.Path = dst
						}
					}
					v.MaterialID = v.Material.MaterialID
				}
			case *AudioSegment:
				if v.Material != nil {
					v.Material.MaterialID = strings.ToUpper(v.Material.MaterialID)
					if copyTimeline {
						if dst, ok := pathMap[v.Material.Path]; ok {
							v.Material.Path = dst
						}
					}
					if v.Material.IsVideoOriginalSound {
						v.Material.MusicID = ""
					} else if s.SyncTimelineMaterialsToLibrary {
						v.Material.MusicID = v.Material.MaterialID
					} else {
						v.Material.MusicID = ""
					}
					v.MaterialID = v.Material.MaterialID
				}
			}
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func isVideoOriginalSoundMaterial(item map[string]interface{}) bool {
	t, _ := item["type"].(string)
	return t == "video_original_sound"
}

// timelineItemDisplayName 读取时间轴素材已有展示名（来自 clip.Name）。
func timelineItemDisplayName(item map[string]interface{}) string {
	if n, ok := item["material_name"].(string); ok && n != "" {
		return n
	}
	if n, ok := item["name"].(string); ok && n != "" {
		return n
	}
	return ""
}

func syncVideoOriginalSoundPath(item map[string]interface{}, copyOne func(string) (string, error)) error {
	if id, ok := item["id"].(string); ok && id != "" {
		item["id"] = strings.ToUpper(id)
	}
	if localID, ok := item["local_material_id"].(string); ok && localID != "" {
		item["local_material_id"] = strings.ToUpper(localID)
	}
	item["music_id"] = ""
	src, _ := item["path"].(string)
	if src == "" {
		return nil
	}
	dst, err := copyOne(src)
	if err != nil {
		return err
	}
	item["path"] = dst
	return nil
}
