package jianying

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yxx1912008/com.linker.jianying.sdk/assets"
)

// DraftFolder 管理剪映工程文件夹
type DraftFolder struct {
	FolderPath  string
	FFprobePath string
}

// DraftFolderOption 配置 DraftFolder 的函数类型
type DraftFolderOption func(*DraftFolder)

// WithFFprobePath 设置 ffprobe 可执行文件路径
func WithFFprobePath(path string) DraftFolderOption {
	return func(d *DraftFolder) {
		d.FFprobePath = path
	}
}

// NewDraftFolder 创建新的工程文件夹管理器
func NewDraftFolder(folderPath string, opts ...DraftFolderOption) (*DraftFolder, error) {
	// 检查文件夹是否存在
	absPath, err := filepath.Abs(folderPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	info, err := os.Stat(absPath)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("folder does not exist: %s", absPath)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to stat folder: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("path is not a directory: %s", absPath)
	}

	df := &DraftFolder{
		FolderPath:  absPath,
		FFprobePath: "ffprobe", // 默认使用 PATH 查找
	}

	// 应用选项
	for _, opt := range opts {
		opt(df)
	}

	return df, nil
}

// ListDrafts 返回文件夹中的工程名称列表
func (d *DraftFolder) ListDrafts() ([]string, error) {
	entries, err := os.ReadDir(d.FolderPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read folder: %w", err)
	}

	drafts := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			drafts = append(drafts, entry.Name())
		}
	}

	return drafts, nil
}

// HasDraft 检查指定名称的工程是否存在
func (d *DraftFolder) HasDraft(draftName string) bool {
	draftPath := filepath.Join(d.FolderPath, draftName)
	info, err := os.Stat(draftPath)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// RemoveDraft 根据名称删除工程
func (d *DraftFolder) RemoveDraft(draftName string) error {
	draftPath := filepath.Join(d.FolderPath, draftName)
	if !d.HasDraft(draftName) {
		return fmt.Errorf("draft '%s' does not exist", draftName)
	}

	if err := os.RemoveAll(draftPath); err != nil {
		return fmt.Errorf("failed to remove draft: %w", err)
	}

	return nil
}

// CreateDraftOptions 创建工程的可选参数
type CreateDraftOptions struct {
	FPS             int
	MaintrackAdsorb bool
	AllowReplace    bool
}

// DefaultCreateDraftOptions 返回创建工程的默认选项
func DefaultCreateDraftOptions() *CreateDraftOptions {
	return &CreateDraftOptions{
		FPS:             30,
		MaintrackAdsorb: true,
		AllowReplace:    false,
	}
}

// CreateDraft 创建新工程并返回用于编辑的 ScriptFile
func (d *DraftFolder) CreateDraft(draftName string, width, height int, opts *CreateDraftOptions) (*ScriptFile, error) {
	if opts == nil {
		opts = DefaultCreateDraftOptions()
	}

	draftPath := filepath.Join(d.FolderPath, draftName)

	// 检查工程是否已存在
	if d.HasDraft(draftName) {
		if !opts.AllowReplace {
			return nil, fmt.Errorf("draft '%s' already exists and replacement is not allowed", draftName)
		}
		// 删除已存在的工程
		if err := os.RemoveAll(draftPath); err != nil {
			return nil, fmt.Errorf("failed to remove existing draft: %w", err)
		}
	}

	// 创建工程文件夹
	if err := os.MkdirAll(draftPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create draft folder: %w", err)
	}
	for _, sub := range []string{
		filepath.Join("Resources", "videoAlg"),
		filepath.Join("Resources", "audioAlg"),
	} {
		if err := os.MkdirAll(filepath.Join(draftPath, sub), 0755); err != nil {
			os.RemoveAll(draftPath)
			return nil, fmt.Errorf("failed to create %s: %w", sub, err)
		}
	}

	// 先创建 ScriptFile
	scriptFile, err := NewScriptFile(width, height, opts.FPS, opts.MaintrackAdsorb, d.FFprobePath)
	if err != nil {
		// 错误时清理
		os.RemoveAll(draftPath)
		return nil, fmt.Errorf("failed to create script file: %w", err)
	}

	scriptFile.SavePath = filepath.Join(draftPath, "draft_content.json")

	draftID, _ := scriptFile.Content["id"].(string)
	if draftID == "" {
		draftID = strings.ToUpper(uuid.New().String())
		scriptFile.Content["id"] = draftID
	}

	// 根据操作系统选择不同的方式写入 draft_meta_info.json
	metaInfoPath := filepath.Join(draftPath, "draft_meta_info.json")
	if err := d.writeDraftMetaInfo(metaInfoPath, draftName, scriptFile.Duration, draftID); err != nil {
		os.RemoveAll(draftPath)
		return nil, fmt.Errorf("failed to write draft_meta_info.json: %w", err)
	}

	return scriptFile, nil
}

// writeDraftMetaInfo 根据操作系统写入 draft_meta_info.json
func (d *DraftFolder) writeDraftMetaInfo(metaInfoPath, draftName string, duration int64, draftID string) error {
	if runtime.GOOS == "windows" {
		return d.writeDraftMetaInfoWindows(metaInfoPath, draftName, duration, draftID)
	}
	return d.writeDraftMetaInfoDarwin(metaInfoPath, draftName, duration, draftID)
}

// writeDraftMetaInfoWindows Windows 版本：解析模板并填充工程路径等字段
func (d *DraftFolder) writeDraftMetaInfoWindows(metaInfoPath, draftName string, duration int64, draftID string) error {
	var metaInfo map[string]interface{}
	if err := json.Unmarshal(assets.DraftMetaInfo, &metaInfo); err != nil {
		return fmt.Errorf("failed to parse draft_meta_info template: %w", err)
	}
	metaInfo["draft_root_path"] = d.FolderPath
	metaInfo["draft_fold_path"] = filepath.Join(d.FolderPath, draftName)
	metaInfo["draft_name"] = draftName
	metaInfo["draft_id"] = draftID
	now := time.Now().UnixMicro()
	metaInfo["tm_draft_create"] = now
	metaInfo["tm_draft_modified"] = now
	metaInfo["tm_duration"] = duration

	metaJSON, err := json.MarshalIndent(metaInfo, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal draft_meta_info: %w", err)
	}
	return os.WriteFile(metaInfoPath, metaJSON, 0644)
}

// writeDraftMetaInfoDarwin macOS 版本：动态填充字段
func (d *DraftFolder) writeDraftMetaInfoDarwin(metaInfoPath, draftName string, duration int64, draftID string) error {
	var metaInfo map[string]interface{}
	if err := json.Unmarshal(assets.DraftMetaInfo, &metaInfo); err != nil {
		return fmt.Errorf("failed to parse draft_meta_info template: %w", err)
	}
	metaInfo["draft_root_path"] = d.FolderPath
	metaInfo["draft_fold_path"] = filepath.Join(d.FolderPath, draftName)
	metaInfo["draft_name"] = draftName
	metaInfo["draft_id"] = draftID
	now := time.Now().UnixMicro()
	metaInfo["tm_draft_create"] = now
	metaInfo["tm_draft_modified"] = now
	metaInfo["tm_duration"] = duration

	metaJSON, err := json.MarshalIndent(metaInfo, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal draft_meta_info: %w", err)
	}
	return os.WriteFile(metaInfoPath, metaJSON, 0644)
}

// CreateDraftSimple 是 CreateDraft 的简化版本，使用常用默认值
func (d *DraftFolder) CreateDraftSimple(draftName string, width, height int, allowReplace bool) (*ScriptFile, error) {
	opts := DefaultCreateDraftOptions()
	opts.AllowReplace = allowReplace
	return d.CreateDraft(draftName, width, height, opts)
}

// GetDraftPath 返回工程文件夹的完整路径
func (d *DraftFolder) GetDraftPath(draftName string) string {
	return filepath.Join(d.FolderPath, draftName)
}

// GetDraftContentPath 返回 draft_content.json 文件的路径
func (d *DraftFolder) GetDraftContentPath(draftName string) string {
	return filepath.Join(d.FolderPath, draftName, "draft_content.json")
}
