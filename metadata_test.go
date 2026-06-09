package jianying

import (
	"slices"
	"testing"
)

// =============================================================================
// Metadata Tests - Filter Types
// =============================================================================

func TestFilterTypesExist(t *testing.T) {
	// Test that essential filters exist
	// Note: GetFilterByName uses map key, not Name field
	essentialFilterKeys := []string{
		"original", // key "original" has Name "原生"
		"亮肤",
		"冷白",
		"暖食",
		"初恋",
		"暗夜",
	}

	for _, key := range essentialFilterKeys {
		t.Run(key, func(t *testing.T) {
			ft := GetFilterByName(key)
			if ft == nil {
				t.Errorf("Filter %q not found", key)
			}
		})
	}
}

func TestGetFilterByName(t *testing.T) {
	// Test getting filter by key
	ft := GetFilterByName("初恋")
	if ft == nil {
		t.Fatal("GetFilterByName returned nil")
	}
	if ft.Name != "初恋" {
		t.Errorf("Expected name 初恋, got %s", ft.Name)
	}
	if ft.ResourceID != "7195812984306814267" {
		t.Errorf("Unexpected ResourceID: %s", ft.ResourceID)
	}
}

func TestGetFilterByEffectID(t *testing.T) {
	ft := GetFilterByEffectID("7127655008715230495")
	if ft == nil {
		t.Fatal("GetFilterByEffectID returned nil")
	}
	if ft.Name != "亮肤" {
		t.Errorf("Expected name 亮肤, got %s", ft.Name)
	}
}

func TestGetFilterDefault(t *testing.T) {
	// Test that non-existent filter returns original
	ft := GetFilterByName("nonexistent_filter")
	if ft == nil {
		t.Fatal("GetFilterByName should return original for non-existent filters")
	}
	if ft.Name != "原生" {
		t.Errorf("Expected default filter 原生, got %s", ft.Name)
	}
}

func TestListFilterNames(t *testing.T) {
	names := ListFilterNames()
	if len(names) == 0 {
		t.Error("ListFilterNames returned empty list")
	}

	// Check that essential filters are in the list
	if !slices.Contains(names, "original") {
		t.Error("ListFilterNames should contain 'original'")
	}

	t.Logf("Total filters: %d", len(names))
}

// =============================================================================
// Metadata Tests - Transition Types
// =============================================================================

func TestTransitionTypesExist(t *testing.T) {
	essentialTransitions := []string{
		"dissolve",
		"fade_black",
		"fade_white",
	}

	for _, name := range essentialTransitions {
		t.Run(name, func(t *testing.T) {
			tt := GetTransitionByName(name)
			if tt == nil {
				t.Errorf("Transition %q not found", name)
			}
		})
	}
}

func TestGetTransitionByName(t *testing.T) {
	tt := GetTransitionByName("dissolve")
	if tt == nil {
		t.Fatal("GetTransitionByName returned nil")
	}
	if tt.Name != "叠化" {
		t.Errorf("Expected name 叠化, got %s", tt.Name)
	}
	if tt.DefaultDuration != 1000000 {
		t.Errorf("Expected DefaultDuration 1000000, got %d", tt.DefaultDuration)
	}
	if !tt.IsOverlap {
		t.Error("Expected dissolve to be an overlap transition")
	}
}

func TestListTransitionNames(t *testing.T) {
	names := ListTransitionNames()
	if len(names) == 0 {
		t.Error("ListTransitionNames returned empty list")
	}
	t.Logf("Total transitions: %d", len(names))
}

// =============================================================================
// Metadata Tests - Mask Types
// =============================================================================

func TestMaskTypesExist(t *testing.T) {
	essentialMasks := []string{
		"circle",
		"rectangle",
		"linear",
		"heart",
	}

	for _, name := range essentialMasks {
		t.Run(name, func(t *testing.T) {
			mt := GetMaskByName(name)
			if mt == nil {
				t.Errorf("Mask %q not found", name)
			}
		})
	}
}

func TestGetMaskByName(t *testing.T) {
	mt := GetMaskByName("circle")
	if mt == nil {
		t.Fatal("GetMaskByName returned nil")
	}
	if mt.Name != "圆形" {
		t.Errorf("Expected name 圆形, got %s", mt.Name)
	}
	if mt.ResourceType != "ellipse" {
		t.Errorf("Expected ResourceType ellipse, got %s", mt.ResourceType)
	}
}

func TestListMaskNames(t *testing.T) {
	names := ListMaskNames()
	if len(names) == 0 {
		t.Error("ListMaskNames returned empty list")
	}
	t.Logf("Total masks: %d", len(names))
}

// =============================================================================
// Metadata Tests - Mix Mode Types
// =============================================================================

func TestMixModeTypesExist(t *testing.T) {
	essentialMixModes := []string{
		"normal",
		"multiply",
		"screen",
		"overlay",
	}

	for _, name := range essentialMixModes {
		t.Run(name, func(t *testing.T) {
			mmt := GetMixModeByName(name)
			if mmt == nil {
				t.Errorf("MixMode %q not found", name)
			}
		})
	}
}

func TestGetMixModeByName(t *testing.T) {
	mmt := GetMixModeByName("multiply")
	if mmt == nil {
		t.Fatal("GetMixModeByName returned nil")
	}
	if mmt.Name != "正片叠底" {
		t.Errorf("Expected name 正片叠底, got %s", mmt.Name)
	}
	if mmt.EffectID != "multiply" {
		t.Errorf("Expected EffectID multiply, got %s", mmt.EffectID)
	}
}

func TestListMixModeNames(t *testing.T) {
	names := ListMixModeNames()
	if len(names) == 0 {
		t.Error("ListMixModeNames returned empty list")
	}
	t.Logf("Total mix modes: %d", len(names))
}

// =============================================================================
// Type Definitions Tests
// =============================================================================

func TestTrackTypeConstants(t *testing.T) {
	tests := []struct {
		tt       TrackType
		expected string
	}{
		{TrackTypeVideo, "video"},
		{TrackTypeAudio, "audio"},
		{TrackTypeText, "text"},
		{TrackTypeEffect, "effect"},
		{TrackTypeFilter, "filter"},
		{TrackTypeSticker, "sticker"},
	}

	for _, tt := range tests {
		if string(tt.tt) != tt.expected {
			t.Errorf("TrackType %v = %q, expected %q", tt.tt, string(tt.tt), tt.expected)
		}
	}
}

func TestGetTrackMeta(t *testing.T) {
	tests := []struct {
		tt               TrackType
		expectedIndex    int
		expectedAllow    bool
	}{
		{TrackTypeVideo, 0, true},
		{TrackTypeAudio, 0, true},
		{TrackTypeEffect, 10000, false},
		{TrackTypeFilter, 11000, false},
		{TrackTypeSticker, 14000, false},
		{TrackTypeText, 15000, true},
	}

	for _, tt := range tests {
		meta := GetTrackMeta(tt.tt)
		if meta.RenderIndex != tt.expectedIndex {
			t.Errorf("GetTrackMeta(%v).RenderIndex = %d, expected %d",
				tt.tt, meta.RenderIndex, tt.expectedIndex)
		}
		if meta.AllowModify != tt.expectedAllow {
			t.Errorf("GetTrackMeta(%v).AllowModify = %v, expected %v",
				tt.tt, meta.AllowModify, tt.expectedAllow)
		}
	}
}

func TestMaterialTypeConstants(t *testing.T) {
	if string(MaterialTypeVideo) != "video" {
		t.Errorf("MaterialTypeVideo = %q, expected video", MaterialTypeVideo)
	}
	if string(MaterialTypePhoto) != "photo" {
		t.Errorf("MaterialTypePhoto = %q, expected photo", MaterialTypePhoto)
	}
}

// =============================================================================
// CropSettings Tests
// =============================================================================

func TestNewDefaultCropSettings(t *testing.T) {
	cs := NewDefaultCropSettings()
	if cs.UpperLeftX != 0.0 {
		t.Errorf("UpperLeftX = %v, expected 0.0", cs.UpperLeftX)
	}
	if cs.UpperRightX != 1.0 {
		t.Errorf("UpperRightX = %v, expected 1.0", cs.UpperRightX)
	}
}

func TestCropSettingsExportJSON(t *testing.T) {
	cs := NewDefaultCropSettings()
	json := cs.ExportJSON()

	if json["upper_left_x"] != 0.0 {
		t.Errorf("upper_left_x = %v, expected 0.0", json["upper_left_x"])
	}
	if json["lower_right_x"] != 1.0 {
		t.Errorf("lower_right_x = %v, expected 1.0", json["lower_right_x"])
	}
}

// =============================================================================
// ClipSettings Tests
// =============================================================================

func TestNewDefaultClipSettings(t *testing.T) {
	cs := NewDefaultClipSettings()
	if cs.Alpha != 1.0 {
		t.Errorf("Alpha = %v, expected 1.0", cs.Alpha)
	}
	if cs.FlipHorizontal {
		t.Error("FlipHorizontal should be false by default")
	}
	if cs.Rotation != 0.0 {
		t.Errorf("Rotation = %v, expected 0.0", cs.Rotation)
	}
	if cs.ScaleX != 1.0 {
		t.Errorf("ScaleX = %v, expected 1.0", cs.ScaleX)
	}
}

func TestClipSettingsExportJSON(t *testing.T) {
	cs := NewDefaultClipSettings()
	json := cs.ExportJSON()

	if json["alpha"] != 1.0 {
		t.Errorf("alpha = %v, expected 1.0", json["alpha"])
	}

	flip := json["flip"].(map[string]interface{})
	if flip["horizontal"] != false {
		t.Error("flip.horizontal should be false")
	}

	scale := json["scale"].(map[string]interface{})
	if scale["x"] != 1.0 {
		t.Errorf("scale.x = %v, expected 1.0", scale["x"])
	}
}

// =============================================================================
// Speed Tests
// =============================================================================

func TestNewSpeed(t *testing.T) {
	speed := NewSpeed("speed_1x", 1.0)
	if speed.ID != "speed_1x" {
		t.Errorf("ID = %q, expected speed_1x", speed.ID)
	}
	if speed.Speed != 1.0 {
		t.Errorf("Speed = %v, expected 1.0", speed.Speed)
	}
}

func TestSpeedExportJSON(t *testing.T) {
	speed := NewSpeed("speed_2x", 2.0)
	json := speed.ExportJSON()

	if json["id"] != "speed_2x" {
		t.Errorf("id = %v, expected speed_2x", json["id"])
	}
	if json["speed"] != 2.0 {
		t.Errorf("speed = %v, expected 2.0", json["speed"])
	}
	if json["type"] != "speed" {
		t.Errorf("type = %v, expected speed", json["type"])
	}
}
