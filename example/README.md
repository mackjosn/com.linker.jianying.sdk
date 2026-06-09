# 示例代码

本目录包含 Go SDK 的各种使用示例，按功能模块分类。

## 目录结构

```
example/
├── 01_basic/      # 基础示例 - 素材导入与轨道创建的三种场景对比
├── 02_video/      # 视频示例 - 时间截取、变速、滤镜、转场
├── 03_audio/      # 音频示例 - 淡入淡出、音量调节
├── 04_text/       # 文本示例 - 字幕、样式、描边、背景
├── 05_full/       # 完整示例 - 综合使用所有功能
└── README.md      # 本文档
```

## 快速开始

### 1. 基础示例 - 三种场景对比验证

**01_basic** 示例演示了素材导入与轨道创建的完全分离，通过三个独立草稿验证不同场景：

```bash
go run ./example/01_basic/
```

#### 三种场景说明

| 场景 | 草稿名称 | 操作 | 预期效果 |
|------|----------|------|----------|
| **场景1** | `only_material_demo` | 只导入素材，不创建轨道 | 剪映中素材库有素材，时间线为空 |
| **场景2** | `only_track_demo` | 只创建轨道，不导入素材 | 剪映中显示空轨道，素材库为空 |
| **场景3** | `material_plus_track_demo` | 导入素材 + 创建轨道 + 添加片段 | 完整的时间线 |

#### 代码结构

```go
// 场景1：只有素材
material := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
// 只添加到素材列表，不添加到轨道
script.Materials.Videos = append(script.Materials.Videos, material.ExportJSON())

// 场景2：只有轨道
script.AddTrack(jianying.TrackTypeVideo, "video1", jianying.WithMute(false), jianying.WithVisible(true))
script.AddTrack(jianying.TrackTypeAudio, "audio1", jianying.WithMute(false), jianying.WithVisible(true))
// 不导入任何素材

// 场景3：素材+轨道
script.AddTrack(jianying.TrackTypeVideo, "main", jianying.WithMute(false), jianying.WithVisible(true))
material := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
seg := jianying.NewVideoSegment(material, jianying.NewTimerange(0, material.Duration), nil)
script.AddVideoSegment(seg, "main")
```

#### 关键验证点

1. **场景1**：验证素材导入是独立于轨道创建的
2. **场景2**：验证轨道创建不依赖素材
3. **场景3**：验证完整的素材+轨道流程

运行后会在剪映草稿目录下创建三个草稿文件夹，您可以在剪映中打开它们来验证不同的效果。

### 2. 视频处理

学习视频的高级功能：

```bash
go run ./example/02_video/
```

### 3. 音频处理

学习音频的处理：

```bash
go run ./example/03_audio/
```

### 4. 文本字幕

学习文本和字幕的创建：

```bash
go run ./example/04_text/
```

### 5. 完整示例

创建包含视频、音频、字幕的完整草稿：

```bash
go run ./example/05_full/
```

## 配置说明

每个示例文件开头的配置项需要根据你的环境修改：

```go
// 剪映草稿文件夹路径
draftFolderPath := `C:\Users\Administrator\AppData\Local\JianyingPro\User Data\Projects\com.lveditor.draft`

// ffprobe 路径 (如果是 "ffprobe" 则使用系统 PATH 中的)
ffprobePath := `ffprobe`

// 素材文件路径
videoPath := `D:\tmp\video.mp4`
```

## 素材导入方式

SDK 提供了两种素材导入方式：

### 方式1：自动探测（推荐）

```go
material, err := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
```

- 自动使用 ffprobe 探测素材的时长、分辨率、类型等信息
- 适用于本地文件路径

### 方式2：手动指定参数

```go
material, err := jianying.NewVideoMaterialWithOptions(
    videoPath,
    "素材名称",
    jianying.VideoMaterialFFprobePath(""),        // 空字符串表示跳过探测
    jianying.VideoMaterialID("CUSTOM_ID_001"),   // 自定义ID
    jianying.VideoMaterialDuration(15000000),     // 15秒
    jianying.VideoMaterialDimensions(1920, 1080), // 1080P
    jianying.VideoMaterialType(jianying.MaterialTypeVideo),
    jianying.VideoMaterialHasAudio(true),
)
```

- 适用于 URL 下载的素材、网络流媒体、无法通过 ffprobe 探测的素材等场景
- 支持混合使用：部分参数手动指定，未指定的参数自动探测

## 轨道创建与素材导入的分离

SDK 的设计理念是将轨道创建与素材导入完全分离：

```go
// 1. 创建轨道（不涉及素材）
script.AddTrack(jianying.TrackTypeVideo, "main", jianying.WithMute(false), jianying.WithVisible(true))

// 2. 导入素材（不涉及轨道）
material := jianying.NewVideoMaterial(ffprobePath, videoPath, "")

// 3. 创建片段（连接素材与轨道）
seg := jianying.NewVideoSegment(material, jianying.NewTimerange(0, material.Duration), nil)

// 4. 添加片段到轨道
script.AddVideoSegment(seg, "main")

// 5. 保存草稿（同步素材库）
script.Save()
```

这种设计使得：
- 可以只创建轨道而不导入素材
- 可以只导入素材而不添加到轨道
- 素材导入与轨道创建完全解耦

## 获取帮助

- [API 参考](../docs/api.md) - 完整的 API 文档
- [Python 对比](../docs/comparison.md) - 与 Python 版本的对照
