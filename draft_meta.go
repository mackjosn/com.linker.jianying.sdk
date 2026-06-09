package jianying

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// buildDraftMaterials 构建 draft_meta_info.json 中的 draft_materials 扁平列表，
// 供剪映左侧「导入/素材」面板读取。
func buildDraftMaterials(m *ScriptMaterial) ([]map[string]interface{}, int64) {
	now := time.Now().Unix()
	nowMicro := time.Now().UnixMicro()
	seen := make(map[string]bool)
	list := make([]map[string]interface{}, 0)
	var totalSize int64
	importSeq := 0

	appendEntry := func(id, path, metetype, displayName string, duration int64, width, height int) {
		if path == "" || id == "" || seen[id] {
			return
		}
		seen[id] = true

		fileSize := int64(0)
		if info, err := os.Stat(path); err == nil {
			fileSize = info.Size()
		}
		totalSize += fileSize

		extraInfo := displayName
		if extraInfo == "" {
			extraInfo = filepath.Base(path)
		}

		// 剪映「导入」列表按 import_time_ms 排序；每条递增 1ms 以保持 materials 数组顺序
		importTime := now + int64(importSeq)
		importTimeMs := nowMicro + int64(importSeq)*1000
		importSeq++

		entry := map[string]interface{}{
			"id":             strings.ToUpper(id),
			"file_Path":      path,
			"metetype":       metetype,
			"create_time":    importTime,
			"duration":       duration,
			"extra_info":     extraInfo,
			"file_size":      fileSize,
			"import_time":    importTime,
			"import_time_ms": importTimeMs,
			"item_source":    1,
			"md5":            "",
			"type":           0,
		}
		if width > 0 {
			entry["width"] = width
		}
		if height > 0 {
			entry["height"] = height
		}
		if metetype == "music" {
			entry["width"] = 0
			entry["height"] = 0
			entry["roughcut_time_range"] = map[string]interface{}{"duration": duration, "start": -1}
			entry["sub_time_range"] = map[string]interface{}{"duration": -1, "start": -1}
		}
		list = append(list, entry)
	}

	appendPanelItem := func(item map[string]interface{}, metetypeOverride string) {
		path, _ := item["path"].(string)
		id, _ := item["id"].(string)
		duration := jsonInt64(item["duration"])
		width := jsonInt(item["width"])
		height := jsonInt(item["height"])
		displayName := panelItemDisplayName(item)
		metetype := metetypeOverride
		if metetype == "" {
			metetype = panelItemMetetype(item)
		}
		appendEntry(id, path, metetype, displayName, duration, width, height)
	}

	// 优先按 PanelItems 顺序写入（与 snapshot.materials 导入顺序一致）
	if len(m.PanelItems) > 0 {
		for _, item := range m.PanelItems {
			appendPanelItem(item, "")
		}
		return list, totalSize
	}

	// 兼容旧逻辑：先视频后音频
	for _, v := range m.PanelVideos {
		appendPanelItem(v, "")
	}
	for _, a := range m.PanelAudios {
		appendPanelItem(a, "music")
	}

	return list, totalSize
}

func flatDraftMaterials(flat []map[string]interface{}) []interface{} {
	out := make([]interface{}, len(flat))
	for i, item := range flat {
		out[i] = item
	}
	return out
}

func panelItemDisplayName(item map[string]interface{}) string {
	if name, ok := item["material_name"].(string); ok && name != "" {
		return name
	}
	if name, ok := item["name"].(string); ok && name != "" {
		return name
	}
	return ""
}

func panelItemMetetype(item map[string]interface{}) string {
	itemType, _ := item["type"].(string)
	switch itemType {
	case string(MaterialTypePhoto):
		return "photo"
	case "extract_music":
		return "music"
	default:
		return "video"
	}
}

// buildCategorizedDraftMaterials 剪映 5.9「导入」面板只读 draft_materials[type=0].value。
// 视频(metetype=video/photo)与音频(metetype=music)均需写入 type=0，type=1 保留空数组兼容旧格式。
func buildCategorizedDraftMaterials(flat []map[string]interface{}) []map[string]interface{} {
	imports := make([]interface{}, 0, len(flat))
	photos := make([]interface{}, 0)
	for _, item := range flat {
		if item["metetype"] == "photo" {
			photos = append(photos, item)
		}
		imports = append(imports, item)
	}
	return []map[string]interface{}{
		{"type": 0, "value": imports},
		{"type": 1, "value": []interface{}{}},
		{"type": 2, "value": photos},
		{"type": 3, "value": []interface{}{}},
		{"type": 6, "value": []interface{}{}},
		{"type": 7, "value": []interface{}{}},
		{"type": 8, "value": []interface{}{}},
	}
}

func jsonInt64(v interface{}) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	default:
		return 0
	}
}

func jsonInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

// updateDraftMetaInfo 保存时同步 draft_meta_info.json（时长、素材库、路径等）。
func (s *ScriptFile) updateDraftMetaInfo(metaInfoPath string) error {
	metaJSON, err := os.ReadFile(metaInfoPath)
	if err != nil {
		return fmt.Errorf("failed to read draft_meta_info.json: %w", err)
	}

	var metaInfo map[string]interface{}
	if err := json.Unmarshal(metaJSON, &metaInfo); err != nil {
		return fmt.Errorf("failed to parse draft_meta_info.json: %w", err)
	}

	flat, totalSize := buildDraftMaterials(s.Materials)
	metaInfo["tm_duration"] = s.Duration
	if s.UseFlatDraftMaterials {
		metaInfo["draft_materials"] = flatDraftMaterials(flat)
	} else {
		// 剪映 5.9：素材面板读 draft_materials[type=0].value
		metaInfo["draft_materials"] = buildCategorizedDraftMaterials(flat)
	}
	metaInfo["draft_timeline_materials_size_"] = totalSize
	metaInfo["tm_draft_modified"] = time.Now().UnixMicro()

	if s.SavePath != "" {
		draftDir := filepath.Dir(s.SavePath)
		metaInfo["draft_fold_path"] = draftDir
		metaInfo["draft_name"] = filepath.Base(draftDir)
		metaInfo["draft_root_path"] = filepath.Dir(draftDir)
		if cover := makeDraftCover(draftDir, firstVideoPath(s.Materials)); cover != "" {
			metaInfo["draft_cover"] = cover
		}
	}

	updatedJSON, err := json.MarshalIndent(metaInfo, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal draft_meta_info.json: %w", err)
	}
	if err := os.WriteFile(metaInfoPath, updatedJSON, 0644); err != nil {
		return fmt.Errorf("failed to write draft_meta_info.json: %w", err)
	}

	return nil
}
