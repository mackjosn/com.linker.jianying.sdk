package jianying

import (
	"encoding/json"

	"github.com/google/uuid"
)

// TextStyle 字体样式类 / Font style class
type TextStyle struct {
	Size          float64   `json:"size"`
	Bold          bool      `json:"bold"`
	Italic        bool      `json:"italic"`
	Underline     bool      `json:"underline"`
	Color         []float64 `json:"color"`
	Alpha         float64   `json:"alpha"`
	Align         int       `json:"align"`
	Vertical      bool      `json:"vertical"`
	LetterSpacing int       `json:"letter_spacing"`
	LineSpacing   int       `json:"line_spacing"`
	AutoWrapping  bool      `json:"auto_wrapping"`
	MaxLineWidth  float64   `json:"max_line_width"`
}

// NewTextStyle 创建默认字体样式 / Creates default text style
func NewTextStyle() *TextStyle {
	return &TextStyle{
		Size:          8.0,
		Bold:          false,
		Italic:        false,
		Underline:     false,
		Color:         []float64{1.0, 1.0, 1.0},
		Alpha:         1.0,
		Align:         0,
		Vertical:      false,
		LetterSpacing: 0,
		LineSpacing:   0,
		AutoWrapping:  false,
		MaxLineWidth:  0.82,
	}
}

// TextBorder 文本描边参数 / Text stroke/border parameters
type TextBorder struct {
	Alpha float64   `json:"alpha"`
	Color []float64 `json:"color"`
	Width float64   `json:"width"`
}

// NewTextBorder 创建描边参数 / Creates new text border
func NewTextBorder(alpha float64, color []float64, width float64) *TextBorder {
	return &TextBorder{
		Alpha: alpha,
		Color: color,
		Width: width / 100.0 * 0.2,
	}
}

// ExportJSON 导出描边为JSON / Exports text border as JSON
func (t *TextBorder) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"content": map[string]interface{}{
			"solid": map[string]interface{}{
				"alpha": t.Alpha,
				"color": t.Color,
			},
		},
		"width": t.Width,
	}
}

// TextBackground 文本背景参数 / Text background parameters
type TextBackground struct {
	Style            int     `json:"background_style"`
	Alpha            float64 `json:"background_alpha"`
	Color            string  `json:"background_color"`
	RoundRadius      float64 `json:"background_round_radius"`
	Height           float64 `json:"background_height"`
	Width            float64 `json:"background_width"`
	HorizontalOffset float64 `json:"background_horizontal_offset"`
	VerticalOffset   float64 `json:"background_vertical_offset"`
}

// NewTextBackground 创建背景参数 / Creates new text background
func NewTextBackground(color string, style int, alpha, roundRadius, height, width, hOffset, vOffset float64) *TextBackground {
	return &TextBackground{
		Style:            style,
		Alpha:            alpha,
		Color:            color,
		RoundRadius:      roundRadius,
		Height:           height,
		Width:            width,
		HorizontalOffset: hOffset*2 - 1,
		VerticalOffset:   vOffset*2 - 1,
	}
}

// ExportJSON 导出背景为JSON / Exports text background as JSON
func (t *TextBackground) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"background_style":             t.Style,
		"background_color":             t.Color,
		"background_alpha":             t.Alpha,
		"background_round_radius":      t.RoundRadius,
		"background_height":            t.Height,
		"background_width":             t.Width,
		"background_horizontal_offset": t.HorizontalOffset,
		"background_vertical_offset":   t.VerticalOffset,
	}
}

// TextShadow 文本阴影参数 / Text shadow parameters
type TextShadow struct {
	Alpha    float64   `json:"alpha"`
	Color    []float64 `json:"color"`
	Diffuse  float64   `json:"diffuse"`
	Distance float64   `json:"distance"`
	Angle    float64   `json:"angle"`
}

// NewTextShadow 创建阴影参数 / Creates new text shadow
func NewTextShadow(alpha float64, color []float64, diffuse, distance, angle float64) *TextShadow {
	return &TextShadow{
		Alpha:    alpha,
		Color:    color,
		Diffuse:  diffuse / 100.0 / 6,
		Distance: distance,
		Angle:    angle,
	}
}

// ExportJSON 导出阴影为JSON / Exports text shadow as JSON
func (t *TextShadow) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"diffuse":  t.Diffuse,
		"alpha":    t.Alpha,
		"distance": t.Distance,
		"content": map[string]interface{}{
			"solid": map[string]interface{}{
				"color": t.Color,
			},
		},
		"angle": t.Angle,
	}
}

// TextBubble 文本气泡素材 / Text bubble/sticker effect
type TextBubble struct {
	GlobalID   string `json:"id"`
	EffectID   string `json:"effect_id"`
	ResourceID string `json:"resource_id"`
}

// NewTextBubble 创建气泡素材 / Creates a new text bubble
func NewTextBubble(effectID, resourceID string) *TextBubble {
	return &TextBubble{
		GlobalID:   uuid.New().String(),
		EffectID:   effectID,
		ResourceID: resourceID,
	}
}

// ExportJSON 导出气泡为JSON / Exports text bubble as JSON
func (t *TextBubble) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"apply_target_type": 0,
		"effect_id":         t.EffectID,
		"id":                t.GlobalID,
		"resource_id":       t.ResourceID,
		"type":              "text_shape",
		"value":             1.0,
	}
}

// TextEffect 文本花字素材 / Text flower/font effect
type TextEffect struct {
	TextBubble
}

// NewTextEffect 创建花字素材 / Creates a new text effect
func NewTextEffect(effectID string) *TextEffect {
	return &TextEffect{
		TextBubble: TextBubble{
			GlobalID:   uuid.New().String(),
			EffectID:   effectID,
			ResourceID: effectID,
		},
	}
}

// ExportJSON 导出花字为JSON / Exports text effect as JSON
func (t *TextEffect) ExportJSON() map[string]interface{} {
	return map[string]interface{}{
		"apply_target_type": 0,
		"effect_id":         t.EffectID,
		"id":                t.GlobalID,
		"resource_id":       t.ResourceID,
		"type":              "text_effect",
		"value":             1.0,
		"source_platform":   1,
	}
}

// FontType 字体类型元数据 / Font type metadata
type FontType struct {
	Name       string
	ResourceID string
	Path       string
	IsVIP      bool
}

// FontTypes 常用字体类型 / Common font types
var FontTypes = map[string]*FontType{
	"default": {Name: "默认", ResourceID: "", Path: "", IsVIP: false},
}

// GetFontByID 根据资源ID获取字体 / Returns a font by its resource ID
func GetFontByID(resourceID string) *FontType {
	for _, font := range FontTypes {
		if font.ResourceID == resourceID {
			return font
		}
	}
	return FontTypes["default"]
}

// TextSegment 轨道上的文本片段 / Text segment on a track
type TextSegment struct {
	BaseSegment
	Text          string             `json:"text"`
	Font          *FontType          `json:"-"`
	Style         *TextStyle         `json:"-"`
	Border        *TextBorder        `json:"-"`
	Background    *TextBackground    `json:"-"`
	Shadow        *TextShadow        `json:"-"`
	Bubble        *TextBubble        `json:"-"`
	Effect        *TextEffect        `json:"-"`
	Animations    *SegmentAnimations `json:"-"`
	ClipSettings  *ClipSettings      `json:"-"`
	KeyframeLists []*KeyframeList    `json:"-"`
	ExtraRefs     []string           `json:"extra_material_refs"`
}

// TextSegmentOptions 创建文本片段的可选参数 / Optional parameters for creating a text segment
type TextSegmentOptions struct {
	Font         *FontType       // 字体类型 / Font type
	Style        *TextStyle      // 字体样式 / Text style
	Border       *TextBorder     // 描边 / Border
	Background   *TextBackground // 背景 / Background
	Shadow       *TextShadow     // 阴影 / Shadow
	ClipSettings *ClipSettings   // 图像调节设置 / Clip settings
}

// DefaultTextSegmentOptions 返回默认选项 / Returns default options
func DefaultTextSegmentOptions() *TextSegmentOptions {
	return &TextSegmentOptions{
		Font:         nil,
		Style:        NewTextStyle(),
		ClipSettings: nil,
	}
}

// NewTextSegment 创建新的文本片段 / Creates a new text segment
func NewTextSegment(text string, timerange *Timerange, opts *TextSegmentOptions) *TextSegment {
	if opts == nil {
		opts = DefaultTextSegmentOptions()
	}

	style := opts.Style
	if style == nil {
		style = NewTextStyle()
	}

	seg := &TextSegment{
		BaseSegment: BaseSegment{
			SegmentID:       uuid.New().String(),
			MaterialID:      uuid.New().String(),
			TargetTimerange: timerange,
		},
		Text:          text,
		Font:          opts.Font,
		Style:         style,
		Border:        opts.Border,
		Background:    opts.Background,
		Shadow:        opts.Shadow,
		Bubble:        nil,
		Effect:        nil,
		Animations:    nil,
		ClipSettings:  opts.ClipSettings,
		KeyframeLists: []*KeyframeList{},
		ExtraRefs:     []string{},
	}

	return seg
}

// AddBubble 添加气泡效果 / Adds a bubble effect to text segment
func (t *TextSegment) AddBubble(effectID, resourceID string) {
	t.Bubble = NewTextBubble(effectID, resourceID)
	t.ExtraRefs = append(t.ExtraRefs, t.Bubble.GlobalID)
}

// AddEffect 添加花字效果 / Adds a flower/font effect to text segment
func (t *TextSegment) AddEffect(effectID string) {
	t.Effect = NewTextEffect(effectID)
	t.ExtraRefs = append(t.ExtraRefs, t.Effect.GlobalID)
}

// AddAnimation 添加动画效果 / Adds an animation to the text segment
func (t *TextSegment) AddAnimation(animType string, meta *AnimationMeta, duration int64) error {
	var start int64
	var animStr string

	switch animType {
	case "in":
		start = 0
		animStr = "in"
	case "out":
		start = t.TargetTimerange.Duration - duration
		animStr = "out"
	case "loop":
		start = 0
		animStr = "loop"
	default:
		start = 0
		animStr = "in"
	}

	anim := NewTextAnimation(meta, animStr, start, duration)
	if t.Animations == nil {
		t.Animations = NewSegmentAnimations()
	}
	return t.Animations.AddTextAnimation(anim)
}

// ExportMaterial 导出文本素材为JSON / Exports the text material as JSON
func (t *TextSegment) ExportMaterial() map[string]interface{} {
	checkFlag := 7
	if t.Border != nil {
		checkFlag |= 8
	}
	if t.Background != nil {
		checkFlag |= 16
	}
	if t.Shadow != nil {
		checkFlag |= 32
	}

	contentMap := map[string]interface{}{
		"styles": []map[string]interface{}{
			{
				"fill": map[string]interface{}{
					"alpha": 1.0,
					"content": map[string]interface{}{
						"render_type": "solid",
						"solid": map[string]interface{}{
							"alpha": 1.0,
							"color": t.Style.Color,
						},
					},
				},
				"range":     []int{0, len(t.Text)},
				"size":      t.Style.Size,
				"bold":      t.Style.Bold,
				"italic":    t.Style.Italic,
				"underline": t.Style.Underline,
				"strokes":   []interface{}{},
			},
		},
		"text": t.Text,
	}

	if t.Border != nil {
		styles := contentMap["styles"].([]map[string]interface{})
		styles[0]["strokes"] = []interface{}{
			t.Border.ExportJSON(),
		}
	}

	if t.Font != nil && t.Font.ResourceID != "" {
		styles := contentMap["styles"].([]map[string]interface{})
		styles[0]["font"] = map[string]interface{}{
			"id":   t.Font.ResourceID,
			"path": "D:",
		}
	}

	if t.Effect != nil {
		styles := contentMap["styles"].([]map[string]interface{})
		styles[0]["effectStyle"] = map[string]interface{}{
			"id":   t.Effect.EffectID,
			"path": "C:",
		}
	}

	if t.Shadow != nil {
		styles := contentMap["styles"].([]map[string]interface{})
		styles[0]["shadows"] = []interface{}{
			t.Shadow.ExportJSON(),
		}
	}

	contentJSON, _ := json.Marshal(contentMap)

	textType := "text"
	if t.Style.AutoWrapping {
		textType = "subtitle"
	}

	ret := map[string]interface{}{
		"id":                         t.MaterialID,
		"content":                    string(contentJSON),
		"typesetting":                boolToInt(t.Style.Vertical),
		"alignment":                  t.Style.Align,
		"letter_spacing":             float64(t.Style.LetterSpacing) * 0.05,
		"line_spacing":               0.02 + float64(t.Style.LineSpacing)*0.05,
		"line_feed":                  1,
		"line_max_width":             t.Style.MaxLineWidth,
		"force_apply_line_max_width": false,
		"check_flag":                 checkFlag,
		"type":                       textType,
		"global_alpha":               t.Style.Alpha,
	}

	if t.Background != nil {
		for k, v := range t.Background.ExportJSON() {
			ret[k] = v
		}
	}

	return ret
}

// ExportJSON 导出文本片段为JSON / Exports the text segment as JSON
func (t *TextSegment) ExportJSON() map[string]interface{} {
	result := map[string]interface{}{
		// 通用片段字段 / Common segment fields
		"enable_adjust":               true,
		"enable_color_correct_adjust": false,
		"enable_color_curves":         true,
		"enable_color_match_adjust":   false,
		"enable_color_wheels":         true,
		"enable_lut":                  true,
		"enable_smart_color_adjust":   false,
		"last_nonzero_volume":         1.0,
		"reverse":                     false,
		"track_attribute":             0,
		"track_render_index":          0,
		"visible":                     true,

		// 基础片段字段 / Base segment fields
		"id":               t.SegmentID,
		"material_id":      t.MaterialID,
		"target_timerange": t.TargetTimerange.ExportJSON(),

		// 视觉片段字段 / Visual segment fields
		"clip":          t.clipSettingsJSON(),
		"uniform_scale": map[string]interface{}{"on": true, "value": 1.0},

		// 额外引用 / Extra refs
		"extra_material_refs": t.ExtraRefs,

		// 关键帧 / Keyframes
		"common_keyframes": t.exportKeyframes(),
		"keyframe_refs":    []interface{}{},
	}

	// 添加图像调节设置 / Add clip settings if present
	if t.ClipSettings != nil {
		result["clip_settings"] = t.ClipSettings.ExportJSON()
	}

	return result
}

// End 返回片段结束时间 / Returns the end time of the segment
func (t *TextSegment) End() int64 {
	return t.TargetTimerange.End()
}

// Overlaps 判断是否与另一个片段重叠 / Checks if this segment overlaps with another
func (t *TextSegment) Overlaps(other Segment) bool {
	return t.TargetTimerange.Overlaps(other.GetTargetTimerange())
}

// GetTargetTimerange 返回目标时间范围 / Returns the target timerange
func (t *TextSegment) GetTargetTimerange() *Timerange {
	return t.TargetTimerange
}

// GetMaterialID 返回素材ID / Returns the material ID
func (t *TextSegment) GetMaterialID() string {
	return t.MaterialID
}

// GetSegmentID 返回片段ID / Returns the segment ID
func (t *TextSegment) GetSegmentID() string {
	return t.SegmentID
}

// AddKeyframe 为文本片段添加关键帧 / Adds a keyframe to the text segment
func (t *TextSegment) AddKeyframe(property KeyframeProperty, timeOffset int64, value float64) {
	// 查找是否已有该属性的关键帧列表
	for _, kfList := range t.KeyframeLists {
		if kfList.KeyframeProperty == property {
			kfList.Add(timeOffset, value)
			return
		}
	}
	// 创建新的关键帧列表
	kfList := NewKeyframeList(property)
	kfList.Add(timeOffset, value)
	t.KeyframeLists = append(t.KeyframeLists, kfList)
	t.ExtraRefs = append(t.ExtraRefs, kfList.ListID)
}

// exportKeyframes 导出关键帧列表 / Exports keyframe lists
func (t *TextSegment) exportKeyframes() []map[string]interface{} {
	if len(t.KeyframeLists) == 0 {
		return []map[string]interface{}{}
	}
	result := make([]map[string]interface{}, len(t.KeyframeLists))
	for i, kfList := range t.KeyframeLists {
		result[i] = kfList.ExportJSON()
	}
	return result
}

// clipSettingsJSON 返回文本片段的 clip 设置 / Returns clip settings JSON for text segment
func (t *TextSegment) clipSettingsJSON() map[string]interface{} {
	if t.ClipSettings != nil {
		return t.ClipSettings.ExportJSON()
	}
	return NewDefaultClipSettings().ExportJSON()
}

// boolToInt 布尔转整数 / Converts bool to int
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
