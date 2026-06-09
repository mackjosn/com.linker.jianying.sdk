package jianying

import (
	"fmt"

	"github.com/google/uuid"
)

// Track 时间线上的轨道 / Track in the timeline
type Track struct {
	TrackType   TrackType `json:"type"`
	Name        string    `json:"name"`
	TrackID     string    `json:"id"`
	RenderIndex int       `json:"render_index"`
	Mute        bool      `json:"-"`
	Visible     bool      `json:"-"`
	Segments    []Segment `json:"-"`
}

// NewTrack 创建新的轨道 / Creates a new track
func NewTrack(trackType TrackType, name string, renderIndex int, mute, visible bool) *Track {
	return &Track{
		TrackType:   trackType,
		Name:        name,
		TrackID:     uuid.New().String(),
		RenderIndex: renderIndex,
		Mute:        mute,
		Visible:     visible,
		Segments:    make([]Segment, 0),
	}
}

// EndTime 返回轨道结束时间(微秒) / Returns the end time of the track in microseconds
func (t *Track) EndTime() int64 {
	if len(t.Segments) == 0 {
		return 0
	}
	maxEnd := int64(0)
	for _, seg := range t.Segments {
		if seg.End() > maxEnd {
			maxEnd = seg.End()
		}
	}
	return maxEnd
}

// AddSegment 添加片段到轨道 / Adds a segment to the track
func (t *Track) AddSegment(seg Segment) error {
	// 校验片段类型与轨道类型匹配 / Validate segment type matches track type
	if err := t.validateSegmentType(seg); err != nil {
		return err
	}

	// 检查是否与现有片段重叠 / Check for overlaps with existing segments
	for _, existingSeg := range t.Segments {
		if existingSeg.Overlaps(seg) {
			return fmt.Errorf("segment overlaps with existing segment [start: %d, end: %d]",
				seg.GetTargetTimerange().Start, seg.End())
		}
	}

	t.Segments = append(t.Segments, seg)
	return nil
}

// validateSegmentType 校验片段类型与轨道类型是否匹配 / Validates segment type matches track type
func (t *Track) validateSegmentType(seg Segment) error {
	switch t.TrackType {
	case TrackTypeVideo:
		if _, ok := seg.(*VideoSegment); !ok {
			return fmt.Errorf("cannot add %T to video track, expected *VideoSegment", seg)
		}
	case TrackTypeAudio:
		if _, ok := seg.(*AudioSegment); !ok {
			return fmt.Errorf("cannot add %T to audio track, expected *AudioSegment", seg)
		}
	case TrackTypeText:
		if _, ok := seg.(*TextSegment); !ok {
			return fmt.Errorf("cannot add %T to text track, expected *TextSegment", seg)
		}
	case TrackTypeEffect:
		if _, ok := seg.(*EffectSegment); !ok {
			return fmt.Errorf("cannot add %T to effect track, expected *EffectSegment", seg)
		}
	case TrackTypeFilter:
		if _, ok := seg.(*FilterSegment); !ok {
			return fmt.Errorf("cannot add %T to filter track, expected *FilterSegment", seg)
		}
	case TrackTypeSticker:
		if _, ok := seg.(*StickerSegment); !ok {
			return fmt.Errorf("cannot add %T to sticker track, expected *StickerSegment", seg)
		}
	}
	return nil
}

// ExportJSON 导出轨道为JSON / Exports the track as JSON
func (t *Track) ExportJSON() map[string]interface{} {
	segmentExports := make([]map[string]interface{}, len(t.Segments))
	for i, seg := range t.Segments {
		segJSON := seg.ExportJSON()
		segJSON["render_index"] = t.RenderIndex
		if t.Mute {
			segJSON["volume"] = 0.0
		}
		// 轨道的可见性不应传递到片段级别
		// 片段的 visible 状态应由片段自身控制
		segmentExports[i] = segJSON
	}

	// 剪映 5.9 (pyJianYingDraft): tracks[].attribute 0=正常 1=静音 2=隐藏 3=静音+隐藏
	attribute := 0
	if t.Mute {
		attribute |= 1
	}
	if !t.Visible {
		attribute |= 2
	}

	isDefaultName := t.Name == ""

	return map[string]interface{}{
		"attribute":       attribute,
		"flag":            0,
		"id":              t.TrackID,
		"is_default_name": isDefaultName,
		"name":            t.Name,
		"segments":        segmentExports,
		"type":            string(t.TrackType),
	}
}

// SegmentCount 返回轨道中的片段数量 / Returns the number of segments in the track
func (t *Track) SegmentCount() int {
	return len(t.Segments)
}
