package main

import (
	"fmt"
	"log"

	jianying "github.com/yxx1912008/com.linker.jianying.sdk"
)

// 本示例演示文本和字幕的处理功能。

func main() {
	draftFolderPath := `C:\Users\Administrator\AppData\Local\JianyingPro\User Data\Projects\com.lveditor.draft`

	if err := runTextExample(draftFolderPath); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func runTextExample(draftFolderPath string) error {
	// 创建草稿
	folder, err := jianying.NewDraftFolder(draftFolderPath)
	if err != nil {
		return err
	}

	script, err := folder.CreateDraftSimple("text_demo", 1920, 1080, true)
	if err != nil {
		return err
	}

	// 添加文本轨道
	script.AddTrack(jianying.TrackTypeText, "")

	// ==========================================================================
	// 示例1: 基础文本
	// ==========================================================================
	fmt.Println("示例1: 基础文本样式")
	style1 := jianying.NewTextStyle()
	style1.Color = []float64{1.0, 1.0, 1.0} // 白色
	style1.Size = 36.0

	seg1 := jianying.NewTextSegment(
		"欢迎使用剪映 Go SDK",
		jianying.Trange("0s", "5s"),
		&jianying.TextSegmentOptions{
			Style: style1,
		},
	)
	script.AddTextSegment(seg1, "")

	// ==========================================================================
	// 示例2: 带描边的文本
	// ==========================================================================
	fmt.Println("示例2: 带描边的文本")
	style2 := jianying.NewTextStyle()
	style2.Color = []float64{1.0, 1.0, 0.0} // 黄色
	style2.Size = 48.0

	border := jianying.NewTextBorder(2.0, []float64{0, 0, 0}, 100.0)

	seg2 := jianying.NewTextSegment(
		"描边文字",
		jianying.Trange("5s", "5s"),
		&jianying.TextSegmentOptions{
			Style:  style2,
			Border: border,
		},
	)
	script.AddTextSegment(seg2, "")

	// ==========================================================================
	// 示例3: 带背景的文本
	// ==========================================================================
	fmt.Println("示例3: 带背景的文本")
	style3 := jianying.NewTextStyle()
	style3.Color = []float64{1.0, 1.0, 1.0}

	background := jianying.NewTextBackground("#000000", 1, 0.8, 0.0, 0.1, 0.1, 0.5, 0.5)

	seg3 := jianying.NewTextSegment(
		"背景文字",
		jianying.Trange("10s", "5s"),
		&jianying.TextSegmentOptions{
			Style:      style3,
			Background: background,
		},
	)
	script.AddTextSegment(seg3, "")

	// ==========================================================================
	// 示例4: 带阴影的文本
	// ==========================================================================
	fmt.Println("示例4: 带阴影的文本")
	style4 := jianying.NewTextStyle()
	style4.Color = []float64{1.0, 1.0, 1.0}
	style4.Size = 40.0

	shadow := jianying.NewTextShadow(0.5, []float64{0, 0, 0}, 10.0, 5.0, -45.0)

	seg4 := jianying.NewTextSegment(
		"阴影文字",
		jianying.Trange("15s", "5s"),
		&jianying.TextSegmentOptions{
			Style:  style4,
			Shadow: shadow,
		},
	)
	script.AddTextSegment(seg4, "")

	// ==========================================================================
	// 示例5: 字幕样式 (底部居中)
	// ==========================================================================
	fmt.Println("示例5: 字幕样式 (底部居中)")
	style5 := jianying.NewTextStyle()
	style5.Color = []float64{1.0, 1.0, 1.0}
	style5.Size = 32.0
	style5.Alpha = 1.0

	clipSettings := jianying.NewDefaultClipSettings()
	clipSettings.TransformY = -0.8 // 移到屏幕下方

	seg5 := jianying.NewTextSegment(
		"这是字幕文本",
		jianying.Trange("20s", "5s"),
		&jianying.TextSegmentOptions{
			Style:        style5,
			ClipSettings: clipSettings,
		},
	)
	script.AddTextSegment(seg5, "")

	// ==========================================================================
	// 示例6: 自动换行文本
	// ==========================================================================
	fmt.Println("示例6: 自动换行文本")
	style6 := jianying.NewTextStyle()
	style6.Color = []float64{0.0, 0.5, 1.0} // 蓝色
	style6.Size = 28.0
	style6.AutoWrapping = true
	style6.MaxLineWidth = 0.8 // 最大行宽 80%

	seg6 := jianying.NewTextSegment(
		"这是一段很长的文本，会自动换行显示在屏幕上。",
		jianying.Trange("25s", "5s"),
		&jianying.TextSegmentOptions{
			Style: style6,
		},
	)
	script.AddTextSegment(seg6, "")

	// ==========================================================================
	// 示例7: 多个字幕 (循环创建)
	// ==========================================================================
	fmt.Println("示例7: 批量字幕")
	style7 := jianying.NewTextStyle()
	style7.Color = []float64{1.0, 1.0, 1.0}
	style7.Size = 30.0

	clipSettings7 := jianying.NewDefaultClipSettings()
	clipSettings7.TransformY = -0.8

	subtitles := []struct {
		text     string
		start    string
		duration string
	}{
		{"第一句字幕", "30s", "3s"},
		{"第二句字幕", "33s", "3s"},
		{"第三句字幕", "36s", "3s"},
		{"第四句字幕", "39s", "3s"},
		{"第五句字幕", "42s", "3s"},
	}

	for _, sub := range subtitles {
		seg := jianying.NewTextSegment(
			sub.text,
			jianying.Trange(sub.start, sub.duration),
			&jianying.TextSegmentOptions{
				Style:        style7,
				ClipSettings: clipSettings7,
			},
		)
		script.AddTextSegment(seg, "")
	}

	// 保存
	if err := script.Save(); err != nil {
		return err
	}

	fmt.Println("\n文本示例草稿创建成功!")
	fmt.Printf("总时长: %s\n", jianying.FormatDuration(script.GetDuration()))

	return nil
}
