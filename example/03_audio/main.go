package main

import (
	"fmt"
	"log"

	jianying "github.com/yxx1912008/com.linker.jianying.sdk"
)

// 本示例演示音频的处理功能：导入、淡入淡出、音量调节等。

func main() {
	draftFolderPath := `C:\Users\Administrator\AppData\Local\JianyingPro\User Data\Projects\com.lveditor.draft`
	audioPath := `D:\tmp\background_music.mp3`

	if err := runAudioExample(draftFolderPath, audioPath); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func runAudioExample(draftFolderPath, audioPath string) error {
	// 创建草稿
	folder, err := jianying.NewDraftFolder(draftFolderPath)
	if err != nil {
		return err
	}

	script, err := folder.CreateDraftSimple("audio_demo", 1920, 1080, true)
	if err != nil {
		return err
	}

	// 添加音频轨道
	script.AddTrack(jianying.TrackTypeAudio, "")

	// 创建音频素材
	audioMaterial, err := jianying.NewAudioMaterial("ffprobe", audioPath, "")
	if err != nil {
		return fmt.Errorf("创建音频素材失败: %w", err)
	}

	// ==========================================================================
	// 示例1: 正常播放
	// ==========================================================================
	fmt.Println("示例1: 正常播放")
	seg1, _ := jianying.NewAudioSegment(
		audioMaterial,
		jianying.Trange("0s", "10s"),
		&jianying.AudioSegmentOptions{
			Volume: 0.8,
		},
	)
	script.AddAudioSegment(seg1, "")

	// ==========================================================================
	// 示例2: 淡入效果
	// ==========================================================================
	fmt.Println("示例2: 淡入效果 (2秒)")
	seg2, _ := jianying.NewAudioSegment(
		audioMaterial,
		jianying.Trange("10s", "10s"),
		&jianying.AudioSegmentOptions{
			Volume: 0.8,
		},
	)
	seg2.AddFade(jianying.Tim("2s"), 0) // 2秒淡入，无淡出
	script.AddAudioSegment(seg2, "")

	// ==========================================================================
	// 示例3: 淡出效果
	// ==========================================================================
	fmt.Println("示例3: 淡出效果 (2秒)")
	seg3, _ := jianying.NewAudioSegment(
		audioMaterial,
		jianying.Trange("20s", "10s"),
		&jianying.AudioSegmentOptions{
			Volume: 0.8,
		},
	)
	seg3.AddFade(0, jianying.Tim("2s")) // 无淡入，2秒淡出
	script.AddAudioSegment(seg3, "")

	// ==========================================================================
	// 示例4: 淡入淡出组合
	// ==========================================================================
	fmt.Println("示例4: 淡入淡出组合")
	seg4, _ := jianying.NewAudioSegment(
		audioMaterial,
		jianying.Trange("30s", "10s"),
		&jianying.AudioSegmentOptions{
			Volume: 0.6,
		},
	)
	seg4.AddFade(jianying.Tim("2s"), jianying.Tim("3s")) // 2秒淡入，3秒淡出
	script.AddAudioSegment(seg4, "")

	// ==========================================================================
	// 示例5: 变速播放
	// ==========================================================================
	fmt.Println("示例5: 变速播放 (1.5x)")
	speed := 1.5
	seg5, _ := jianying.NewAudioSegment(
		audioMaterial,
		jianying.Trange("40s", "10s"),
		&jianying.AudioSegmentOptions{
			Volume: 0.7,
			Speed:  &speed,
		},
	)
	script.AddAudioSegment(seg5, "")

	// 保存
	if err := script.Save(); err != nil {
		return err
	}

	fmt.Println("\n音频示例草稿创建成功!")
	fmt.Printf("总时长: %s\n", jianying.FormatDuration(script.GetDuration()))

	return nil
}
