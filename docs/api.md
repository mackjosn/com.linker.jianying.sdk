# API 参考

## 核心类型

### DraftFolder

草稿文件夹管理器，用于创建、列出、删除草稿。

```go
// 创建草稿文件夹管理器
folder, err := jianying.NewDraftFolder(
    "C:/Users/xxx/JianyingPro Drafts",
    jianying.WithFFprobePath("C:/ffmpeg/bin/ffprobe.exe"),
)

// 方法
folder.ListDrafts()                        // 列出所有草稿
folder.HasDraft(name)                      // 检查草稿是否存在
folder.RemoveDraft(name)                   // 删除草稿
folder.CreateDraft(name, width, height)    // 创建草稿
folder.CreateDraftSimple(name, w, h, bool) // 简化创建
folder.GetDraftPath(name)                  // 获取草稿路径
```

### ScriptFile

草稿文件核心逻辑类。

```go
// 添加轨道
script.AddTrack(jianying.TrackTypeVideo, "")   // 视频轨道
script.AddTrack(jianying.TrackTypeAudio, "")    // 音频轨道
script.AddTrack(jianying.TrackTypeText, "")     // 文本轨道
script.AddTrack(jianying.TrackTypeEffect, "")   // 特效轨道
script.AddTrack(jianying.TrackTypeFilter, "")   // 滤镜轨道
script.AddTrack(jianying.TrackTypeSticker, "")   // 贴纸轨道

// 轨道选项
jianying.WithMute(true)          // 静音
jianying.WithRelativeIndex(1)    // 相对层级

// 添加片段
script.AddVideoSegment(seg, "")
script.AddAudioSegment(seg, "")
script.AddTextSegment(seg, "")

// 保存
script.Save()         // 保存
script.Dump(path)     // 保存到指定路径
script.Dumps()        // 导出 JSON 字符串

// 属性
script.GetDuration()  // 总时长（微秒）
script.GetTrackCount()// 轨道数量
```

### VideoMaterial

视频/图片素材。

```go
material, err := jianying.NewVideoMaterial(ffprobePath, filePath, name)

// 属性
material.MaterialID     // 素材 ID
material.MaterialName    // 素材名称
material.Path            // 文件路径
material.Duration        // 时长（微秒）
material.Width           // 宽度
material.Height          // 高度
material.MaterialType    // 类型 ("video" 或 "photo")
```

### VideoSegment

视频片段。

```go
seg, err := jianying.NewVideoSegment(material, targetTimerange, opts)

// 片段选项
opts := &jianying.VideoSegmentOptions{
    SourceTimerange: jianying.Trange("10s", "5s"), // 截取部分
    Speed:          &speed,                        // 播放速度
    Volume:         0.5,                           // 音量
    ChangePitch:    false,                         // 变速变调
    ClipSettings:   clipSettings,                  // 图像调节
}

// 方法
seg.AddFade(in, out)                   // 淡入淡出
seg.AddFilter(filter)                   // 添加滤镜
seg.SetTransition(transition)           // 设置转场
seg.AddMask(mask)                       // 添加蒙版
seg.SetMixMode(mixMode)                // 设置混合模式
```

### AudioSegment

音频片段。

```go
material, _ := jianying.NewAudioMaterial("audio.mp3", "")
seg, _ := jianying.NewAudioSegment(material, targetTimerange, opts)

seg.AddFade(in, out)    // 淡入淡出
seg.AddEffect(effect)  // 添加特效
```

### TextSegment

文本片段。

```go
style := jianying.NewTextStyle()
style.Color = []float64{1.0, 1.0, 0.0}
style.AutoWrapping = true   // 自动换行
style.MaxLineWidth = 0.7    // 最大行宽

textSeg := jianying.NewTextSegment("Hello", targetTimerange, &jianying.TextSegmentOptions{
    Style: style,
})

// 文本效果
textSeg.AddBorder(border)       // 描边
textSeg.AddBackground(bg)       // 背景
textSeg.AddShadow(shadow)       // 阴影
textSeg.AddBubble(id, rid)      // 气泡
textSeg.AddEffect(id)          // 花字
```

### Keyframe

关键帧。

```go
kfList := jianying.NewKeyframeList(jianying.KeyframeAlpha)
kfList.Add(jianying.Tim("0s"), 1.0)
kfList.Add(jianying.Tim("2s"), 0.0)
kfList.ExportJSON()
```

### Animation

动画。

```go
animMeta := &jianying.AnimationMeta{
    Title:    "淡入",
    Duration: 500000,
}
seg.AddAnimation("in", animMeta, animMeta.Duration)
seg.AddAnimation("out", animMeta, animMeta.Duration)
```

---

## 时间工具

```go
// 常量
jianying.SEC  // 1秒 = 1000000微秒

// 创建时间范围
jianying.NewTimerange(start, duration)  // 微秒
jianying.Trange("0s", "5s")             // 字符串格式

// 解析时间字符串
jianying.Tim("1h2m3s")  // 转换为微秒

// 格式化
jianying.FormatDuration(us)  // 微秒转为可读字符串
```

---

## 元数据

### 滤镜

```go
// 获取滤镜
jianying.GetFilterByName("亮肤")
jianying.GetFilterByEffectID("7127655008715230495")

// 列出所有滤镜
jianying.ListFilterNames()  // 返回 []string
```

### 转场

```go
jianying.GetTransitionByName("叠化")
jianying.ListTransitionNames()
```

### 蒙版

```go
jianying.GetMaskByName("圆形")
jianying.ListMaskNames()
```

### 混合模式

```go
jianying.GetMixModeByName("正片叠底")
jianying.ListMixModeNames()
```

---

## 错误处理

```go
// 预定义错误
jianying.ErrMaterialNotFound    // 素材未找到
jianying.ErrTrackNotFound       // 轨道未找到
jianying.ErrSegmentOverlap       // 片段重叠
jianying.ErrInvalidTimerange     // 无效时间范围
jianying.ErrFilterNotFound      // 滤镜未找到
// ... 更多见 errors.go

// 错误包装
jianying.NewDraftError(err, "context") // => "context: original error"
```

---

## 测试

```bash
# 运行所有测试
go test -v ./...

# 运行特定测试
go test -v -run TestTimerange
```
