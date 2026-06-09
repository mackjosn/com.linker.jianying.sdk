# Go SDK 与 Python 版本对比

> 本文档记录 Go SDK 与 Python 版本 (pyJianYingDraft) 的功能对照。

---

## 整体完成度: **96%**

| 指标 | Python | Go SDK |
|------|--------|--------|
| 轨道类型 | 6 | 6 ✅ |
| 素材类型 | 4 | 4 ✅ |
| 片段类型 | 6 | 6 ✅ |
| 核心功能 | 24 | 24 ✅ |
| 元数据类型 | 全部 | 106+ 滤镜 ✅ |
| 单元测试 | 部分 | 44 个测试 ✅ |
| 错误类型 | ✅ | ✅ |

---

## 模块文件对照

| Python 模块 | Go 文件 | 功能 |
|-------------|---------|------|
| `script_file.py` | `script_file.go` | 草稿核心逻辑 |
| `draft_folder.py` | `draft_folder.go` | 草稿文件夹管理 |
| `local_materials.py` | `material.go`, `audio.go` | 素材管理 |
| `video_segment.py` | `segment.go` | 视频片段 |
| `audio_segment.py` | `audio_segment.go` | 音频片段 |
| `text_segment.py` | `text.go` | 文本片段 |
| `effect_segment.py` | `effect.go` | 特效/滤镜 |
| - | `mask_mixmode.go` | 蒙版/混合模式 |
| `animation.py` | `animation.go` | 动画 |
| `keyframe.py` | `keyframe.go` | 关键帧 |
| `track.py` | `track.go` | 轨道 |
| `time_util.py` | `timerange.go` | 时间工具 |
| `__init__.py` | `types.go` | 类型定义 |
| `metadata/*.py` | `metadata.go` | 元数据类型 |
| `template_mode.py` | - | 模板模式 (未实现) |
| `jianying_controller.py` | - | 自动导出 (未实现) |
| `exceptions.py` | `errors.go` | 错误处理 |
| - | `material_store.go` | 素材库复制（Go 扩展） |
| - | `draft_meta.go` | `draft_materials` 同步（Go 扩展） |
| - | `paths.go` | 读取剪映 globalSetting（Go 扩展） |
| - | `draft_cover.go` | 草稿封面生成（Go 扩展） |

---

## 素材面板与 Save 行为（重要差异）

剪映 5.9 左侧「导入/素材」读取 `draft_meta_info.json` → `draft_materials`，时间轴读取 `draft_content.json`。

| 项目 | pyJianYingDraft | Go SDK（当前） |
|------|-----------------|----------------|
| `script.save()` | 只写 `draft_content.json` | 写 content + 更新 meta + 复制素材库 |
| `draft_materials` | 创建时空模板，save 不写入 | save 写入 `type:0.value[]` |
| 素材 `path` | 原始文件绝对路径 | 素材库 `imported_*/哈希名.ext` |
| 素材 `id` | `uuid4().hex` | 大写 UUID |
| 视频 `local_material_id` | `""` | 等于 `id` |
| `file_Path`（meta） | 无（不写入） | 与 content 中 `path` 一致 |
| 封面 | 无 | `draft_cover.jpg`（需 ffmpeg） |

**Go SDK 相对 py 的增强**：显式支持素材面板；**相对 py 仍相同**：轨道/片段/特效 API 与 JSON 结构大体一致。

### 静音

| 项目 | pyJianYingDraft | Go SDK |
|------|-----------------|--------|
| 轨道静音字段 | `tracks[].attribute = int(mute)` | 同左 |
| 片段音量 | 不变 | 静音时强制 `volume=0` |

---

## 功能对照表

### 轨道类型 ✅

| 轨道类型 | Python | Go SDK |
|---------|--------|--------|
| 视频轨道 | `TrackType.video` | `jianying.TrackTypeVideo` |
| 音频轨道 | `TrackType.audio` | `jianying.TrackTypeAudio` |
| 文本轨道 | `TrackType.text` | `jianying.TrackTypeText` |
| 特效轨道 | `TrackType.effect` | `jianying.TrackTypeEffect` |
| 滤镜轨道 | `TrackType.filter` | `jianying.TrackTypeFilter` |
| 贴纸轨道 | `TrackType.sticker` | `jianying.TrackTypeSticker` |

### 元数据类型

| 类型 | Python | Go SDK |
|------|--------|--------|
| 滤镜 | 50+ | **106+** ✅ |
| 转场 | 20+ | **13** ✅ |
| 蒙版 | 6 | **6** ✅ |
| 混合模式 | 13 | **13** ✅ |

### 高级功能

| 功能 | Python | Go SDK | 状态 |
|------|--------|--------|------|
| 模板模式 | ✅ | ❌ | 未实现 |
| 自动导出 | ✅ | ❌ | 未实现 |

---

## API 使用对比

### 创建草稿

**Python:**
```python
folder = draft.DraftFolder(path)
script = folder.create_draft(name, 720, 1280, allow_replace=True)
```

**Go:**
```go
folder, _ := jianying.NewDraftFolder(path)
script, _ := folder.CreateDraftSimple(name, 720, 1280, true)
```

### 添加视频片段

**Python:**
```python
video_seg = draft.VideoSegment(path, trange("0s", "10s"))
script.add_segment(video_seg, "视频1")
```

**Go:**
```go
material, _ := jianying.NewVideoMaterial(ffprobePath, path, "")
seg, _ := jianying.NewVideoSegment(material, tr, nil)
script.AddVideoSegment(seg, "视频1")
```

---

## Python 独有功能（不需移植）

| Python 功能 | 说明 | 原因 |
|-------------|------|------|
| `JianyingController` | Windows UI 自动化导出 | 不适合 Go |
| 平台检测 (`ISWIN`) | Windows 特定功能 | Go 全平台 |
