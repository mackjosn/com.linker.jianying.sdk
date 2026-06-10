package jianying

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// buildDraftMaterials 构建 draft_meta_info.json 中的 draft_materials 扁平列表，
// 供剪映左侧「导入/素材」面板读取。
func buildDraftMaterials(m *ScriptMaterial) ([]map[string]interface{}, int64, error) {
	now := time.Now().Unix()
	nowMicro := time.Now().UnixMicro()
	seen := make(map[string]bool)
	list := make([]map[string]interface{}, 0)
	var totalSize int64
	importSeq := 0

	var buildErr error
	appendEntry := func(id, path, metetype, displayName string, duration int64, width, height int) {
		if path == "" || id == "" || seen[id] {
			return
		}
		if buildErr != nil {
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

		md5Hex, md5Err := fileMD5HexWithRetry(path, md5RetryAttempts, md5RetryDelay)
		if md5Err != nil {
			buildErr = fmt.Errorf("compute md5 for %q: %w", path, md5Err)
			return
		}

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
			"md5":            md5Hex,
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
	} else {
		// 兼容旧逻辑：先视频后音频
		for _, v := range m.PanelVideos {
			appendPanelItem(v, "")
		}
		for _, a := range m.PanelAudios {
			appendPanelItem(a, "music")
		}
	}

	if buildErr != nil {
		return nil, 0, buildErr
	}
	return list, totalSize, nil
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

	flat, totalSize, err := buildDraftMaterials(s.Materials)
	if err != nil {
		return fmt.Errorf("build draft_materials: %w", err)
	}
	metaInfo["tm_duration"] = s.Duration
	if s.UseFlatDraftMaterials {
		metaInfo["draft_materials"] = flatDraftMaterials(flat)
	} else {
		// 剪映 5.9：素材面板读 draft_materials[type=0].value
		metaInfo["draft_materials"] = buildCategorizedDraftMaterials(flat)
	}
	metaInfo["draft_timeline_materials_size_"] = totalSize
	metaInfo["tm_draft_modified"] = time.Now().UnixMicro()

	if draftID, ok := metaInfo["draft_id"].(string); ok && draftID != "" {
		s.Content["id"] = draftID
	}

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

const (
	md5RetryAttempts = 3
	md5RetryDelay    = 100 * time.Millisecond
)

// DraftMetaVerifyEntry 单条 draft_materials 自检结果。
type DraftMetaVerifyEntry struct {
	ID       string
	FilePath string
	MD5      string
	FileSize int64
}

// DraftMetaVerifyResult Save 后 draft_meta_info 自检摘要。
type DraftMetaVerifyResult struct {
	ExpectedCount int
	ActualCount   int
	TMDuration    int64
	Entries       []DraftMetaVerifyEntry
}

// VerifyDraftMetaInfo 读回 draft_meta_info.json，校验素材导入面板条目数、md5 与文件存在性。
func VerifyDraftMetaInfo(metaInfoPath string, expectedPanelCount int) (*DraftMetaVerifyResult, error) {
	metaJSON, err := os.ReadFile(metaInfoPath)
	if err != nil {
		return nil, fmt.Errorf("read draft_meta_info.json: %w", err)
	}

	var metaInfo map[string]interface{}
	if err := json.Unmarshal(metaJSON, &metaInfo); err != nil {
		return nil, fmt.Errorf("parse draft_meta_info.json: %w", err)
	}

	entries, err := extractPanelMaterialEntries(metaInfo)
	if err != nil {
		return nil, err
	}

	result := &DraftMetaVerifyResult{
		ExpectedCount: expectedPanelCount,
		ActualCount:   len(entries),
		TMDuration:    jsonInt64(metaInfo["tm_duration"]),
	}

	for _, item := range entries {
		id, _ := item["id"].(string)
		filePath, _ := item["file_Path"].(string)
		md5Val, _ := item["md5"].(string)
		fileSize := jsonInt64(item["file_size"])

		result.Entries = append(result.Entries, DraftMetaVerifyEntry{
			ID:       id,
			FilePath: filePath,
			MD5:      md5Val,
			FileSize: fileSize,
		})

		if filePath == "" {
			return result, fmt.Errorf("panel material %q has empty file_Path", id)
		}
		if md5Val == "" {
			return result, fmt.Errorf("panel material %q md5 is empty (path=%s)", id, filePath)
		}
		if len(md5Val) != 32 {
			return result, fmt.Errorf("panel material %q md5 invalid length %d (path=%s)", id, len(md5Val), filePath)
		}
		info, statErr := os.Stat(filePath)
		if statErr != nil {
			return result, fmt.Errorf("panel material %q file missing: %s (%w)", id, filePath, statErr)
		}
		if info.Size() == 0 {
			return result, fmt.Errorf("panel material %q file is empty: %s", id, filePath)
		}
	}

	if expectedPanelCount > 0 && len(entries) != expectedPanelCount {
		return result, fmt.Errorf("panel material count mismatch: expected %d, got %d", expectedPanelCount, len(entries))
	}

	return result, nil
}

func extractPanelMaterialEntries(metaInfo map[string]interface{}) ([]map[string]interface{}, error) {
	raw, ok := metaInfo["draft_materials"]
	if !ok {
		return nil, fmt.Errorf("draft_materials missing in meta")
	}

	switch mats := raw.(type) {
	case []interface{}:
		for _, item := range mats {
			bucket, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if t, ok := bucket["type"].(float64); ok && int(t) == 0 {
				if values, ok := bucket["value"].([]interface{}); ok {
					return materialMapsFromInterfaces(values), nil
				}
			}
			// 10.x 扁平格式：元素直接含 file_Path
			if _, hasPath := bucket["file_Path"].(string); hasPath {
				return materialMapsFromInterfaces(mats), nil
			}
		}
	case []map[string]interface{}:
		for _, bucket := range mats {
			if t, ok := bucket["type"].(float64); ok && int(t) == 0 {
				if values, ok := bucket["value"].([]interface{}); ok {
					return materialMapsFromInterfaces(values), nil
				}
			}
		}
	}

	return nil, fmt.Errorf("draft_materials[type=0].value not found")
}

func materialMapsFromInterfaces(values []interface{}) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(values))
	for _, v := range values {
		if m, ok := v.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}
	return out
}

// fileMD5Hex 计算素材文件 MD5（32 位小写 hex），供 10.8 校验 draft_materials 条目。
func fileMD5Hex(path string) string {
	md5Hex, _ := fileMD5HexWithRetry(path, md5RetryAttempts, md5RetryDelay)
	return md5Hex
}

func fileMD5HexWithRetry(path string, attempts int, delay time.Duration) (string, error) {
	if path == "" {
		return "", fmt.Errorf("empty path")
	}
	if attempts < 1 {
		attempts = 1
	}

	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			time.Sleep(delay)
		}
		md5Hex, err := fileMD5HexOnce(path)
		if err == nil && md5Hex != "" {
			return md5Hex, nil
		}
		lastErr = err
		if lastErr == nil {
			lastErr = fmt.Errorf("md5 empty")
		}
	}
	return "", fmt.Errorf("after %d attempts: %w", attempts, lastErr)
}

func fileMD5HexOnce(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
