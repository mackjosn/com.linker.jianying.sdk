package main

import (
	"fmt"
	"log"

	jianying "github.com/yxx1912008/com.linker.jianying.sdk"
)

// 本示例演示视频的高级功能：时间截取、变速播放、滤镜、转场等。
//
// 运行前请修改配置和视频文件路径。

func main() {
	draftFolderPath := `C:\Users\Administrator\AppData\Local\JianyingPro\User Data\Projects\com.lveditor.draft`
	ffprobePath := `ffprobe`
	videoPath := `D:\tmp\video.mp4`

	if err := runVideoExample(draftFolderPath, ffprobePath, videoPath); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func runVideoExample(draftFolderPath, ffprobePath, videoPath string) error {
	// 创建草稿
	folder, err := jianying.NewDraftFolder(draftFolderPath, jianying.WithFFprobePath(ffprobePath))
	if err != nil {
		return err
	}

	script, err := folder.CreateDraftSimple("video_demo", 1920, 1080, true)
	if err != nil {
		return err
	}

	script.AddTrack(jianying.TrackTypeVideo, "视频1")

	// 创建视频素材
	material, err := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
	if err != nil {
		return err
	}

	// ==========================================================================
	// 示例1: 正常速度播放
	// ==========================================================================
	fmt.Println("示例1: 正常速度播放")
	seg1, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("0s", "5s"),
		nil,
	)
	script.AddVideoSegment(seg1, "视频1")

	// ==========================================================================
	// 示例2: 2倍速播放 (时间缩短一半)
	// ==========================================================================
	fmt.Println("示例2: 2倍速播放")
	speed := 2.0
	seg2, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("5s", "5s"), // 轨道上的目标时间范围
		&jianying.VideoSegmentOptions{
			SourceTimerange: jianying.Trange("10s", "2.5s"), // 素材中截取的部分
			Speed:          &speed,
		},
	)
	script.AddVideoSegment(seg2, "视频1")

	// ==========================================================================
	// 示例3: 0.5倍速播放 (慢动作)
	// ==========================================================================
	fmt.Println("示例3: 慢动作播放 (0.5x)")
	slowSpeed := 0.5
	seg3, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("10s", "5s"),
		&jianying.VideoSegmentOptions{
			SourceTimerange: jianying.Trange("20s", "10s"), // 10秒素材放慢到5秒
			Speed:          &slowSpeed,
		},
	)
	script.AddVideoSegment(seg3, "视频1")

	// ==========================================================================
	// 示例4: 添加滤镜
	// ==========================================================================
	fmt.Println("示例4: 添加滤镜")
	seg4, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("15s", "5s"),
		nil,
	)
	// 获取滤镜并应用
	filter := jianying.GetFilterByName("初恋")
	if filter != nil {
		seg4.AddFilter(jianying.NewFilter(filter, 0.8))
	}
	script.AddVideoSegment(seg4, "视频1")

	// ==========================================================================
	// 示例5: 添加转场
	// ==========================================================================
	fmt.Println("示例5: 添加转场")
	seg5, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("20s", "5s"),
		nil,
	)
	// 获取转场并应用
	transition := jianying.GetTransitionByName("叠化")
	if transition != nil {
		seg5.SetTransition(jianying.NewTransition(transition, nil))
	}
	script.AddVideoSegment(seg5, "视频1")

	// ==========================================================================
	// 示例6: 添加蒙版 (圆形)
	// ==========================================================================
	fmt.Println("示例6: 添加圆形蒙版")
	seg6, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("25s", "5s"),
		nil,
	)
	mask := jianying.GetMaskByName("圆形")
	if mask != nil {
		seg6.AddMask(jianying.NewMask(mask, 1920, 1080, nil))
	}
	script.AddVideoSegment(seg6, "视频1")

	// ==========================================================================
	// 示例7: 添加混合模式
	// ==========================================================================
	fmt.Println("示例7: 添加混合模式")
	seg7, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("30s", "5s"),
		nil,
	)
	mixMode := jianying.GetMixModeByName("正片叠底")
	if mixMode != nil {
		seg7.SetMixMode(jianying.NewMixMode(mixMode))
	}
	script.AddVideoSegment(seg7, "视频1")

	// ==========================================================================
	// 示例8: 淡入淡出效果
	// ==========================================================================
	fmt.Println("示例8: 淡入淡出")
	seg8, _ := jianying.NewVideoSegment(
		material,
		jianying.Trange("35s", "5s"),
		nil,
	)
	seg8.AddFade(jianying.Tim("1s"), jianying.Tim("1s")) // 1秒淡入, 1秒淡出
	script.AddVideoSegment(seg8, "视频1")

	// 保存
	if err := script.Save(); err != nil {
		return err
	}

	fmt.Println("\n视频示例草稿创建成功!")
	fmt.Printf("总时长: %s\n", jianying.FormatDuration(script.GetDuration()))

	return nil
}
