# Changelog

所有重要的版本变更都会记录在此文档。

---

## [Unreleased]

### 新增

- **素材面板（剪映 5.9）**: `Save()` 复制素材到素材库并写入 `draft_materials[type=0].value`
- **路径读取**: `paths.go` 从剪映 `globalSetting` 读取草稿/素材库目录
- **草稿封面**: `draft_cover.go` 使用 ffmpeg 生成 `draft_cover.jpg`
- **轨道静音**: `WithMute(true)` → `attribute=1` 且片段 `volume=0`

### 改进

- `material_store.go`: 素材复制到 `imported_时间戳/`，ASCII 哈希文件名，大写 UUID
- `draft_meta.go`: 同步 `tm_duration`、`draft_timeline_materials_size_`、工程路径
- 示例 `example/01_basic`: 素材导入 + 静音演示

### 新增（历史）
- **单元测试**: 新增 44 个单元测试 (timerange_test.go, metadata_test.go, errors_test.go)
- **滤镜扩展**: 从 1 个扩展到 106 个滤镜类型
- **转场扩展**: 从 3 个扩展到 13 个转场类型
- **蒙版类型**: 新增 6 种蒙版类型 (圆形、矩形、线性、爱心、星形、菱形)
- **混合模式**: 新增 13 种混合模式类型

### 改进

- `GetFilterByName()` / `GetFilterByEffectID()` - 支持按名称或ID查找滤镜
- `GetTransitionByName()` - 支持按名称查找转场
- `GetMaskByName()` - 支持按名称查找蒙版
- `GetMixModeByName()` - 支持按名称查找混合模式
- `ListFilterNames()` / `ListTransitionNames()` / `ListMaskNames()` / `ListMixModeNames()` - 列出所有可用类型

---

## [v0.1.0] - 初始版本

### 新增

- 草稿文件夹管理 (`DraftFolder`)
- 草稿创建和保存 (`ScriptFile`)
- 视频/音频/图片素材
- 视频片段和音频片段
- 视频变速和时间截取
- 图像调节设置
- 音频淡入淡出
- 特效、滤镜、转场
- 蒙版和混合模式
- 动画和关键帧
- 文本片段和样式
- 文本描边、背景、阴影
- 文本气泡和花字效果
- 文本自动换行
- SRT字幕导入
- 贴纸片段
- 快捷轨道添加方法

---

## 待实现功能

| 功能 | 优先级 | 说明 |
|------|--------|------|
| 模板模式 | 低 | 需要完整解析草稿 JSON 结构 |
| 自动导出 | 低 | 依赖 Windows UI 自动化 |
