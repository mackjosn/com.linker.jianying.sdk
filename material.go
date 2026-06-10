package jianying

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// FFprobeConfig ffprobe配置 / FFprobe configuration
type FFprobeConfig struct {
	Path string // ffprobe可执行文件路径 / Path to ffprobe executable
}

// DefaultFFprobeConfig 返回使用PATH的默认配置 / Returns default ffprobe config using PATH
func DefaultFFprobeConfig() *FFprobeConfig {
	return &FFprobeConfig{
		Path: "ffprobe", // 假设ffprobe在PATH中 / Assumes ffprobe is in PATH
	}
}

// MediaInfo 从ffprobe提取的媒体信息 / Media information extracted from ffprobe
type MediaInfo struct {
	Duration     int64        // 时长(微秒) / Duration in microseconds
	Width        int          // 宽度(像素) / Width in pixels
	Height       int          // 高度(像素) / Height in pixels
	MaterialType MaterialType // video 或 photo / video or photo
}

// ffprobeOutput ffprobe的JSON输出 / JSON output from ffprobe
type ffprobeOutput struct {
	Streams []ffprobeStream `json:"streams"`
	Format  ffprobeFormat   `json:"format"`
}

type ffprobeStream struct {
	CodecType string `json:"codec_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Duration  string `json:"duration"`
}

type ffprobeFormat struct {
	Duration string `json:"duration"`
	Filename string `json:"filename"`
}

// GetMediaInfo 使用ffprobe获取媒体文件信息 / Uses ffprobe to get media information from a file
func GetMediaInfo(ffprobePath, filePath string) (*MediaInfo, error) {
	// 检查文件是否存在 / Check if file exists
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", absPath)
	}

	// 运行ffprobe命令 / Run ffprobe command
	cmd := exec.Command(ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		absPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe execution failed: %w", err)
	}

	// 解析JSON输出 / Parse JSON output
	var probeResult ffprobeOutput
	if err := json.Unmarshal(output, &probeResult); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	info := &MediaInfo{}

	// 查找视频流 / Find video stream
	var videoStream *ffprobeStream
	for i := range probeResult.Streams {
		if probeResult.Streams[i].CodecType == "video" {
			videoStream = &probeResult.Streams[i]
			break
		}
	}

	if videoStream != nil {
		info.Width = videoStream.Width
		info.Height = videoStream.Height
		info.MaterialType = MaterialTypeVideo

		// 从流或格式中解析时长 / Parse duration from stream or format
		durationStr := videoStream.Duration
		if durationStr == "" || durationStr == "N/A" {
			durationStr = probeResult.Format.Duration
		}

		if durationStr != "" && durationStr != "N/A" {
			duration, err := strconv.ParseFloat(durationStr, 64)
			if err == nil {
				info.Duration = int64(duration * 1e6) // 秒转微秒 / Convert seconds to microseconds
			}
		}
	} else {
		// 检查是否为图片 / Check for image
		ext := strings.ToLower(filepath.Ext(filePath))
		imageExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".bmp": true, ".gif": true, ".webp": true}
		if imageExts[ext] {
			info.MaterialType = MaterialTypePhoto
			info.Duration = 10800000000 // 图片默认3小时 / 3 hours default for images

			// 尝试从第一个流获取尺寸 / Try to get dimensions from first stream
			if len(probeResult.Streams) > 0 {
				info.Width = probeResult.Streams[0].Width
				info.Height = probeResult.Streams[0].Height
			}
		} else {
			return nil, fmt.Errorf("no video stream found in file: %s", filePath)
		}
	}

	return info, nil
}

// VideoMaterial 视频或图像素材 / Video or image material
type VideoMaterial struct {
	MaterialID      string        `json:"id"`
	LocalMaterialID string        `json:"local_material_id"`
	MaterialName    string        `json:"material_name"`
	Path            string        `json:"path"`
	Duration        int64         `json:"duration"`
	Width           int           `json:"width"`
	Height          int           `json:"height"`
	MaterialType    MaterialType  `json:"type"`
	CropSettings    *CropSettings `json:"-"`
	HasAudio        bool          `json:"-"`
	CheckFlag       int           `json:"-"`
	ExtraTypeOption int           `json:"-"` // 1 表示已从视频分离原声
}

// CropSettings 裁剪设置 / Crop settings
type CropSettings struct {
	UpperLeftX  float64 `json:"upper_left_x"`
	UpperLeftY  float64 `json:"upper_left_y"`
	UpperRightX float64 `json:"upper_right_x"`
	UpperRightY float64 `json:"upper_right_y"`
	LowerLeftX  float64 `json:"lower_left_x"`
	LowerLeftY  float64 `json:"lower_left_y"`
	LowerRightX float64 `json:"lower_right_x"`
	LowerRightY float64 `json:"lower_right_y"`
}

// NewDefaultCropSettings 创建默认裁剪设置(无裁剪) / Creates default crop settings (no crop)
func NewDefaultCropSettings() *CropSettings {
	return &CropSettings{
		UpperLeftX:  0.0,
		UpperLeftY:  0.0,
		UpperRightX: 1.0,
		UpperRightY: 0.0,
		LowerLeftX:  0.0,
		LowerLeftY:  1.0,
		LowerRightX: 1.0,
		LowerRightY: 1.0,
	}
}

// ExportJSON 导出裁剪设置 / Exports crop settings
func (c *CropSettings) ExportJSON() map[string]float64 {
	return map[string]float64{
		"upper_left_x":  c.UpperLeftX,
		"upper_left_y":  c.UpperLeftY,
		"upper_right_x": c.UpperRightX,
		"upper_right_y": c.UpperRightY,
		"lower_left_x":  c.LowerLeftX,
		"lower_left_y":  c.LowerLeftY,
		"lower_right_x": c.LowerRightX,
		"lower_right_y": c.LowerRightY,
	}
}

// NewVideoMaterial 从文件路径创建新的视频素材 / Creates a new video material from a file path
func NewVideoMaterial(ffprobePath, filePath string, materialName string) (*VideoMaterial, error) {
	return NewVideoMaterialWithOptions(filePath, materialName,
		VideoMaterialFFprobePath(ffprobePath),
	)
}

// VideoMaterialOption 是用于配置 VideoMaterial 的选项类型
type VideoMaterialOption func(*VideoMaterialConfig)

// VideoMaterialConfig 包含创建 VideoMaterial 的所有配置参数
type VideoMaterialConfig struct {
	FFprobePath     string
	MaterialID      string
	LocalMaterialID string
	Duration        int64
	Width           int
	Height          int
	MaterialType    MaterialType
	CropSettings    *CropSettings
	HasAudio        bool
	CheckFlag       int
}

// VideoMaterialFFprobePath 设置 ffprobe 路径 / Sets ffprobe path
func VideoMaterialFFprobePath(path string) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.FFprobePath = path
	}
}

// VideoMaterialID 设置自定义素材ID / Sets custom material ID
func VideoMaterialID(id string) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.MaterialID = id
	}
}

// VideoMaterialLocalID 设置本地素材ID / Sets local material ID
func VideoMaterialLocalID(id string) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.LocalMaterialID = id
	}
}

// VideoMaterialDuration 设置素材时长(微秒) / Sets duration in microseconds
func VideoMaterialDuration(duration int64) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.Duration = duration
	}
}

// VideoMaterialDimensions 设置素材尺寸 / Sets width and height
func VideoMaterialDimensions(width, height int) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.Width = width
		c.Height = height
	}
}

// VideoMaterialType 设置素材类型 / Sets material type
func VideoMaterialType(mt MaterialType) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.MaterialType = mt
	}
}

// VideoMaterialCropSettings 设置裁剪设置 / Sets crop settings
func VideoMaterialCropSettings(crop *CropSettings) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.CropSettings = crop
	}
}

// VideoMaterialHasAudio 设置是否有音频 / Sets has_audio flag
func VideoMaterialHasAudio(hasAudio bool) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.HasAudio = hasAudio
	}
}

// VideoMaterialCheckFlag 设置检查标志 / Sets check flag
func VideoMaterialCheckFlag(flag int) VideoMaterialOption {
	return func(c *VideoMaterialConfig) {
		c.CheckFlag = flag
	}
}

// NewVideoMaterialWithOptions 使用自定义选项创建视频素材
// Creates a new video material with custom options
// filePath: 素材文件路径 / Material file path
// materialName: 素材名称，为空时使用文件名 / Material name, uses filename if empty
// opts: 可选配置参数 / Optional configuration parameters
func NewVideoMaterialWithOptions(filePath string, materialName string, opts ...VideoMaterialOption) (*VideoMaterial, error) {
	// 设置默认配置
	config := &VideoMaterialConfig{
		FFprobePath:  "ffprobe",
		CheckFlag:    63487,
		HasAudio:     true,
		MaterialType: MaterialTypeVideo,
	}

	// 应用用户选项
	for _, opt := range opts {
		opt(config)
	}

	// 获取绝对路径
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	// 如果用户没有提供足够的媒体信息，尝试使用 ffprobe 获取
	needProbe := config.Width == 0 || config.Height == 0 || config.Duration == 0 || config.MaterialType == ""
	if needProbe && config.FFprobePath != "" {
		info, err := GetMediaInfo(config.FFprobePath, absPath)
		if err != nil {
			return nil, err
		}
		if config.Width == 0 {
			config.Width = info.Width
		}
		if config.Height == 0 {
			config.Height = info.Height
		}
		if config.Duration == 0 {
			config.Duration = info.Duration
		}
		if config.MaterialType == "" {
			config.MaterialType = info.MaterialType
		}
	}

	// 设置默认素材名称
	if materialName == "" {
		materialName = filepath.Base(absPath)
	}

	// 生成或使用自定义 MaterialID
	materialID := config.MaterialID
	if materialID == "" {
		materialID = newMaterialID()
	}

	// 设置默认本地素材ID
	localMaterialID := config.LocalMaterialID
	if localMaterialID == "" {
		localMaterialID = materialID
	}

	// 设置默认裁剪设置
	cropSettings := config.CropSettings
	if cropSettings == nil {
		cropSettings = NewDefaultCropSettings()
	}

	return &VideoMaterial{
		MaterialID:      materialID,
		LocalMaterialID: localMaterialID,
		MaterialName:    materialName,
		Path:            absPath,
		Duration:        config.Duration,
		Width:           config.Width,
		Height:          config.Height,
		MaterialType:    config.MaterialType,
		CropSettings:    cropSettings,
		HasAudio:        config.HasAudio,
		CheckFlag:       config.CheckFlag,
	}, nil
}

// ExportJSON 导出视频素材为JSON / Exports video material as JSON
func (v *VideoMaterial) ExportJSON() map[string]interface{} {
	localID := v.LocalMaterialID
	if localID == "" {
		localID = v.MaterialID
	}

	checkFlag := v.CheckFlag
	if checkFlag == 0 {
		checkFlag = 63487
	}

	return map[string]interface{}{
		"audio_fade":        nil,
		"category_id":       "",
		"category_name":     "local",
		"check_flag":        checkFlag,
		"crop":              v.CropSettings.ExportJSON(),
		"crop_ratio":        "free",
		"crop_scale":        1.0,
		"duration":          v.Duration,
		"extra_type_option": v.ExtraTypeOption,
		"has_audio":         v.HasAudio,
		"height":            v.Height,
		"id":                v.MaterialID,
		"local_material_id": localID,
		"material_id":       v.MaterialID,
		"material_name":     v.MaterialName,
		"media_path":        "",
		"path":              v.Path,
		"type":              string(v.MaterialType),
		"width":             v.Width,
	}
}
