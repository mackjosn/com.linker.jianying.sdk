package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	jianying "github.com/yxx1912008/com.linker.jianying.sdk"
)

// 完整示例：创建一个包含视频、音频、字幕的产品展示草稿。
//
// 本示例演示了 Go SDK 的完整功能：
//   - 多个视频轨道和时间截取
//   - 音频轨道和淡入效果
//   - 批量字幕创建
//
// 运行前请确保修改以下配置：
//   - draftFolderPath: 剪映草稿文件夹路径
//   - ffprobePath: ffprobe 可执行文件路径
//   - tutorialAssetDir: 素材文件夹路径

var tutorialAssetDir = "E:/demo"

func main() {
	// 配置
	draftFolderPath := `C:\Users\Administrator\AppData\Local\JianyingPro\User Data\Projects\com.lveditor.draft`
	ffprobePath := `ffprobe`

	// 查找素材目录
	if _, err := os.Stat(tutorialAssetDir); os.IsNotExist(err) {
		tutorialAssetDir = filepath.Join("..", "readme_assets", "tutorial")
		if _, err := os.Stat(tutorialAssetDir); os.IsNotExist(err) {
			fmt.Println("警告: 素材目录不存在，将跳过素材相关操作")
		}
	}

	// 列出可用素材
	fmt.Println("=" + string(make([]byte, 60)) + "=")
	fmt.Println("📁 可用素材:")
	listDir(tutorialAssetDir)
	fmt.Println("=" + string(make([]byte, 60)) + "=")

	if err := runFullExample(draftFolderPath, ffprobePath); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func listDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("   无法读取目录: %v\n", err)
		return
	}
	for _, e := range entries {
		info, _ := e.Info()
		size := ""
		if !e.IsDir() && info.Size() > 0 {
			if info.Size() > 1024*1024 {
				size = fmt.Sprintf(" (%.1f MB)", float64(info.Size())/1024/1024)
			} else {
				size = fmt.Sprintf(" (%.1f KB)", float64(info.Size())/1024)
			}
		}
		fmt.Printf("   - %s%s\n", e.Name(), size)
	}
}

func runFullExample(draftFolderPath, ffprobePath string) error {
	// 1. 创建草稿文件夹管理器
	fmt.Println("\n[步骤 1/7] 创建草稿文件夹管理器...")
	folder, err := jianying.NewDraftFolder(
		draftFolderPath,
		jianying.WithFFprobePath(ffprobePath),
	)
	if err != nil {
		return fmt.Errorf("创建草稿文件夹失败: %w", err)
	}
	fmt.Printf("   ✅ 草稿管理器创建成功\n")
	fmt.Printf("   📂 草稿目录: %s\n", draftFolderPath)

	// 2. 创建新草稿 (1920x1080 横屏)
	draftName := fmt.Sprintf("完整示例 %s", time.Now().Format("150405.000"))
	fmt.Printf("\n[步骤 2/7] 创建草稿 '%s'...\n", draftName)

	script, err := folder.CreateDraftSimple(draftName, 1920, 1080, false)
	if err != nil {
		return fmt.Errorf("创建草稿失败: %w", err)
	}
	fmt.Printf("   ✅ 草稿创建成功 (1920x1080 横屏)\n")

	// 3. 添加轨道（使用 render_index 控制层级）
	fmt.Println("\n[步骤 3/7] 添加轨道...")
	fmt.Println("   📋 render_index 说明:")
	fmt.Println("      - 值越小越靠前（接近背景）")
	fmt.Println("      - 预期顺序: 字幕(0) -> 视频2(1) -> 视频1(2) -> 视频3(3) -> 音频1(4) -> 音频2(5)")

	var tracksAdded []struct {
		name      string
		trackType jianying.TrackType
	}

	// 添加轨道，通过 WithRelativeIndex 控制层级
	trackNames := []struct {
		name        string
		trackType   jianying.TrackType
		renderIndex int // render_index：0最小(最底层)，数值越大越上层
	}{
		{"字幕轨道", jianying.TrackTypeText, 0},
		{"视频轨道2", jianying.TrackTypeVideo, 1},
		{"视频轨道1", jianying.TrackTypeVideo, 2},
		{"视频轨道3", jianying.TrackTypeVideo, 3},
		{"音频轨道1", jianying.TrackTypeAudio, 4},
		{"音频轨道2", jianying.TrackTypeAudio, 5},
	}

	for _, t := range trackNames {
		script.AddTrack(t.trackType, t.name, jianying.WithRelativeIndex(t.renderIndex))
		tracksAdded = append(tracksAdded, struct {
			name      string
			trackType jianying.TrackType
		}{name: t.name, trackType: t.trackType})
	}

	// 打印轨道列表
	fmt.Println("   📊 已添加轨道:")
	for i, track := range tracksAdded {
		trackType := mapTrackType(track.trackType)
		fmt.Printf("      [%d] %s | 类型: %s\n", i+1, track.name, trackType)
	}

	// 4. 添加视频片段
	fmt.Println("\n[步骤 4/7] 添加视频片段...")

	// 使用新添加的产品视频
	videoFiles := []struct {
		file  string
		track string
	}{
		{"赫莲娜绿宝瓶.mp4", "视频轨道1"},
		{"纪梵希口红.mp4", "视频轨道2"},
		{"珀莱雅红宝石系列套装.mp4", "视频轨道3"},
	}

	// 为每个视频创建轨道
	var currentTime int64 = 0
	totalClips := 0

	fmt.Println("   📋 视频轨道映射:")
	for i, vf := range videoFiles {
		videoPath := filepath.Join(tutorialAssetDir, vf.file)

		if _, err := os.Stat(videoPath); err == nil {
			// 每个视频取前5秒
			material, err := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
			if err != nil {
				return fmt.Errorf("创建视频素材失败: %w", err)
			}

			// 使用视频开头的 0-5 秒
			startUs := int64(0)
			durUs := int64(5 * float64(jianying.SEC))

			seg, err := jianying.NewVideoSegment(
				material,
				jianying.NewTimerange(currentTime, durUs),
				&jianying.VideoSegmentOptions{
					SourceTimerange: jianying.NewTimerange(startUs, durUs),
				},
			)
			if err != nil {
				return fmt.Errorf("创建视频片段失败: %w", err)
			}

			script.AddVideoSegment(seg, vf.track)
			currentTime = seg.End()
			totalClips++

			fmt.Printf("      [%d] 轨道[%s] ← 文件[%s] (源: 0-5秒, 时间线: %.2fs-%.2fs)\n",
				i+1, vf.track, vf.file,
				float64(currentTime-durUs)/float64(jianying.SEC),
				float64(currentTime)/float64(jianying.SEC))
		} else {
			fmt.Printf("      [%d] ⚠️ 视频文件不存在: %s\n", i+1, videoPath)
		}
	}
	fmt.Printf("   📊 共添加 %d 个视频片段\n", totalClips)

	// 5. 添加音频
	fmt.Println("\n[步骤 5/7] 添加音频片段...")

	// 使用实际存在的音频文件
	audioFiles := []struct {
		file     string
		track    string
		start    float64
		duration float64
		volume   float64
	}{
		{"11582.mp3", "音频轨道1", 0, 10, 0.8},
		{"b786a2ac729644bd86ba230ada810d5c.mp3", "音频轨道2", 0, 5, 0.6},
	}

	audioCount := 0
	fmt.Println("   📋 音频轨道映射:")
	for i, af := range audioFiles {
		audioPath := filepath.Join(tutorialAssetDir, af.file)
		if _, err := os.Stat(audioPath); err == nil {
			audioMaterial, err := jianying.NewAudioMaterial(ffprobePath, audioPath, "")
			if err != nil {
				return fmt.Errorf("创建音频素材失败: %w", err)
			}

			opts := &jianying.AudioSegmentOptions{Volume: af.volume}
			audioSeg, err := jianying.NewAudioSegment(audioMaterial, jianying.Trange(fmt.Sprintf("%.2fs", af.start), fmt.Sprintf("%.2fs", af.duration)), opts)
			if err != nil {
				return fmt.Errorf("创建音频片段失败: %w", err)
			}

			// 添加淡入效果
			if err := audioSeg.AddFade(jianying.Tim("1s"), 0); err != nil {
				fmt.Printf("   ⚠️ 添加淡入失败: %v\n", err)
			}

			script.AddAudioSegment(audioSeg, af.track)
			audioCount++
			fmt.Printf("      [%d] 轨道[%s] ← 文件[%s] (音量: %.0f%%, 淡入: 1s)\n", i+1, af.track, af.file, af.volume*100)
		} else {
			fmt.Printf("      [%d] ⚠️ 音频文件不存在: %s\n", i+1, audioPath)
		}
	}
	fmt.Printf("   📊 共添加 %d 个音频片段\n", audioCount)

	// 6. 创建字幕
	fmt.Println("\n[步骤 6/7] 创建字幕...")

	// 字幕数据
	type textEntry struct {
		start, dur float64
		content    string
	}
	texts := []textEntry{
		{0, 3, "【第一句字幕】这是第一行字幕文本"},
		{5, 3, "【第二句字幕】这是第二行字幕文本"},
		{10, 3, "【第三句字幕】这是第三行字幕文本"},
		{15, 3, "【第四句字幕】这是第四行字幕文本"},
		{20, 3, "【第五句字幕】这是第五行字幕文本"},
	}

	// 创建字幕样式
	style := jianying.NewTextStyle()
	style.Color = []float64{1.0, 1.0, 0.0} // 黄色
	style.Size = 36.0

	clipSettings := jianying.NewDefaultClipSettings()
	clipSettings.TransformY = -0.7 // 底部位置

	fmt.Printf("   📋 字幕轨道映射:\n")
	for i, t := range texts {
		startUs := int64(t.start*float64(jianying.SEC) + 0.5)
		durUs := int64(t.dur*float64(jianying.SEC) + 0.5)

		seg := jianying.NewTextSegment(
			t.content,
			jianying.NewTimerange(startUs, durUs),
			&jianying.TextSegmentOptions{
				Style:        style,
				ClipSettings: clipSettings,
			},
		)
		script.AddTextSegment(seg, "字幕轨道")

		fmt.Printf("      [%d] 轨道[字幕轨道] ← 内容[%s] (时间线: %.2fs-%.2fs)\n", i+1, t.content, t.start, t.start+t.dur)
	}
	fmt.Printf("   📊 共添加 %d 个字幕到 [字幕轨道]\n", len(texts))

	// 7. 保存草稿
	fmt.Println("\n[步骤 7/7] 保存草稿...")
	if err := script.Save(); err != nil {
		return fmt.Errorf("保存草稿失败: %w", err)
	}
	fmt.Printf("   ✅ 草稿保存成功\n")

	// 最终信息
	fmt.Println("\n" + string(make([]byte, 60)))
	fmt.Println("🎉 草稿创建完成!")
	fmt.Println("=" + string(make([]byte, 60)))
	fmt.Printf("   📝 名称: %s\n", draftName)
	fmt.Printf("   ⏱️  时长: %s\n", jianying.FormatDuration(script.GetDuration()))
	fmt.Printf("   📂 路径: %s\n", filepath.Join(folder.GetDraftPath(draftName), "draft_content.json"))

	// 打印最终轨道顺序
	fmt.Println("\n📊 最终轨道顺序 (从背景到前景):")
	for i, track := range tracksAdded {
		trackType := mapTrackType(track.trackType)
		fmt.Printf("   [%d] %s - %s\n", i+1, track.name, trackType)
	}

	return nil
}

func mapTrackType(t jianying.TrackType) string {
	switch t {
	case jianying.TrackTypeVideo:
		return "📹 视频轨道"
	case jianying.TrackTypeAudio:
		return "🎵 音频轨道"
	case jianying.TrackTypeText:
		return "📝 字幕轨道"
	default:
		return "❓ 未知轨道"
	}
}
