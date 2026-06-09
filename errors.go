package jianying

import "errors"

// Draft folder errors / Draft工程夹错误
var (
	// ErrFolderNotFound 草稿夹不存在 / Draft folder does not exist
	ErrFolderNotFound = errors.New("draft folder not found")

	// ErrFolderNotWritable 草稿夹不可写 / Draft folder is not writable
	ErrFolderNotWritable = errors.New("draft folder is not writable")
)

// Draft errors / Draft工程错误
var (
	// ErrDraftExists 同名工程已存在 / Draft with the same name already exists
	ErrDraftExists = errors.New("draft with this name already exists")

	// ErrDraftNotFound 工程不存在 / Draft does not exist
	ErrDraftNotFound = errors.New("draft not found")

	// ErrDraftInvalid 工程数据无效 / Draft data is invalid
	ErrDraftInvalid = errors.New("invalid draft data")
)

// Track errors / 轨道错误
var (
	// ErrTrackNotFound 轨道不存在 / Track does not exist
	ErrTrackNotFound = errors.New("track not found")

	// ErrTrackExists 同名轨道已存在 / Track with the same name already exists
	ErrTrackExists = errors.New("track already exists")

	// ErrInvalidTrackType 无效的轨道类型 / Invalid track type
	ErrInvalidTrackType = errors.New("invalid track type")
)

// Segment errors / 片段错误
var (
	// ErrSegmentExists 同时间范围内已存在片段 / Segment already exists at the same time range
	ErrSegmentExists = errors.New("segment already exists at this time range")

	// ErrSegmentNotFound 片段不存在 / Segment does not exist
	ErrSegmentNotFound = errors.New("segment not found")

	// ErrSegmentOverlap 片段与现有片段重叠 / Segment overlaps with existing segment
	ErrSegmentOverlap = errors.New("segment overlaps with existing segment")

	// ErrInvalidTimerange 无效的时间范围(起始时间为负或时长为0) / Invalid time range: start time is negative or duration is zero
	ErrInvalidTimerange = errors.New("invalid timerange: start time is negative or duration is zero")

	// ErrTimerangeOverflow 时间范围超出最大边界 / Time range exceeds maximum bounds
	ErrTimerangeOverflow = errors.New("timerange exceeds maximum bounds")
)

// Material errors / 素材错误
var (
	// ErrMaterialNotFound 素材文件不存在 / Material file does not exist
	ErrMaterialNotFound = errors.New("material file not found")

	// ErrMaterialReadFailed 读取素材文件失败 / Failed to read material file
	ErrMaterialReadFailed = errors.New("failed to read material file")

	// ErrMaterialTypeInvalid 无效的素材类型 / Invalid material type
	ErrMaterialTypeInvalid = errors.New("invalid material type")

	// ErrMaterialDurationInvalid 素材时长无效 / Material has invalid duration
	ErrMaterialDurationInvalid = errors.New("material has invalid duration")

	// ErrFFprobeNotFound ffprobe可执行文件未找到 / FFprobe executable not found
	ErrFFprobeNotFound = errors.New("ffprobe executable not found")

	// ErrFFprobeFailed ffprobe命令执行失败 / FFprobe command execution failed
	ErrFFprobeFailed = errors.New("ffprobe command execution failed")
)

// Effect/Film errors / 特效/影片错误
var (
	// ErrEffectNotFound 特效类型不存在 / Effect type not found
	ErrEffectNotFound = errors.New("effect type not found")

	// ErrFilterNotFound 滤镜类型不存在 / Filter type not found
	ErrFilterNotFound = errors.New("filter type not found")

	// ErrTransitionNotFound 转场类型不存在 / Transition type not found
	ErrTransitionNotFound = errors.New("transition type not found")

	// ErrDuplicateFade 淡入淡出已设置 / Fade is already set
	ErrDuplicateFade = errors.New("fade already set for this segment")

	// ErrDuplicateMask 蒙版已设置 / Mask is already set
	ErrDuplicateMask = errors.New("mask already set for this segment")

	// ErrDuplicateFilter 滤镜已设置 / Filter is already set
	ErrDuplicateFilter = errors.New("filter already set for this segment")

	// ErrDuplicateTransition 转场已设置 / Transition is already set
	ErrDuplicateTransition = errors.New("transition already set")

	// ErrDuplicateAnimation 动画已设置 / Animation is already set
	ErrDuplicateAnimation = errors.New("animation already set for this segment")
)

// Audio errors / 音频错误
var (
	// ErrAudioFadeInvalid 无效的淡入淡出参数 / Invalid fade parameters
	ErrAudioFadeInvalid = errors.New("invalid audio fade parameters")
)

// Text errors / 文本错误
var (
	// ErrTextEmpty 文本内容为空 / Text content is empty
	ErrTextEmpty = errors.New("text content cannot be empty")

	// ErrTextStyleInvalid 无效的文本样式参数 / Invalid text style parameters
	ErrTextStyleInvalid = errors.New("invalid text style parameters")
)

// SRT errors / SRT字幕错误
var (
	// ErrSRTFileNotFound SRT文件不存在 / SRT file does not exist
	ErrSRTFileNotFound = errors.New("SRT file not found")

	// ErrSRTParseFailed 解析SRT文件失败 / Failed to parse SRT file
	ErrSRTParseFailed = errors.New("failed to parse SRT file")

	// ErrSRTFormatInvalid 无效的SRT格式 / Invalid SRT format
	ErrSRTFormatInvalid = errors.New("invalid SRT format")
)

// Export/Save errors / 导出/保存错误
var (
	// ErrSaveFailed 保存工程失败 / Failed to save draft
	ErrSaveFailed = errors.New("failed to save draft")

	// ErrExportFailed 导出工程失败 / Failed to export draft
	ErrExportFailed = errors.New("failed to export draft")

	// ErrJSONMarshalFailed JSON序列化失败 / Failed to marshal data to JSON
	ErrJSONMarshalFailed = errors.New("failed to marshal data to JSON")

	// ErrJSONUnmarshalFailed JSON反序列化失败 / Failed to unmarshal JSON data
	ErrJSONUnmarshalFailed = errors.New("failed to unmarshal JSON data")
)

// NewDraftError 创建带有上下文的工程错误 / Creates a new draft error with context
func NewDraftError(err error, context string) error {
	if err == nil {
		return nil
	}
	return &DraftError{
		Err:     err,
		Context: context,
	}
}

// DraftError 带上下文的错误 / Error with context
type DraftError struct {
	Err     error  // 底层错误 / underlying error
	Context string // 上下文描述 / context description
}

func (e *DraftError) Error() string {
	if e.Context != "" {
		return e.Context + ": " + e.Err.Error()
	}
	return e.Err.Error()
}

func (e *DraftError) Unwrap() error {
	return e.Err
}

// Is 检查目标错误是否匹配此错误 / Checks if the target error matches this error
func (e *DraftError) Is(target error) bool {
	return e.Err == target
}
