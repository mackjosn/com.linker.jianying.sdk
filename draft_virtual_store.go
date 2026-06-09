package jianying

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// writeDraftVirtualStore 写入 draft_virtual_store.json。
// 顶层 draft_materials 与 type=1 child_id 仅含素材面板(Panel*)，避免 10.8+ 将时间轴 audios 当作导入素材。
func (s *ScriptFile) writeDraftVirtualStore(draftDir string) error {
	childIDs := collectPanelMaterialIDs(s.Materials)
	entries := make([]map[string]interface{}, 0, len(childIDs))
	for _, id := range childIDs {
		entries = append(entries, map[string]interface{}{
			"child_id":  id,
			"parent_id": "",
		})
	}

	store := map[string]interface{}{
		"draft_materials": []interface{}{},
		"draft_virtual_store": []map[string]interface{}{
			{
				"type": 0,
				"value": []map[string]interface{}{
					{
						"creation_time":        0,
						"display_name":         "",
						"filter_type":          0,
						"id":                   "",
						"import_time":          0,
						"import_time_us":       0,
						"sort_sub_type":        0,
						"sort_type":            0,
						"subdraft_filter_type": 0,
					},
				},
			},
			{
				"type":  1,
				"value": entries,
			},
			{
				"type":  2,
				"value": []interface{}{},
			},
		},
	}

	data, err := json.Marshal(store)
	if err != nil {
		return fmt.Errorf("marshal draft_virtual_store: %w", err)
	}

	path := filepath.Join(draftDir, "draft_virtual_store.json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write draft_virtual_store.json: %w", err)
	}
	return nil
}

func collectPanelMaterialIDs(m *ScriptMaterial) []string {
	if m == nil {
		return nil
	}
	seen := make(map[string]bool)
	ids := make([]string, 0)

	addID := func(id string) {
		id = strings.ToUpper(strings.TrimSpace(id))
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		ids = append(ids, id)
	}

	if len(m.PanelItems) > 0 {
		for _, item := range m.PanelItems {
			if id, ok := item["id"].(string); ok {
				addID(id)
			}
		}
		return ids
	}

	for _, item := range m.PanelVideos {
		if id, ok := item["id"].(string); ok {
			addID(id)
		}
	}
	for _, item := range m.PanelAudios {
		if id, ok := item["id"].(string); ok {
			addID(id)
		}
	}
	return ids
}
