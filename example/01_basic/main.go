package main

import (
	"fmt"
	"log"

	jianying "github.com/yxx1912008/com.linker.jianying.sdk"
)

// 演示：创建草稿、复制素材到剪映素材库、同步 draft_materials、视频轨道静音。
//
// 运行前请先关闭剪映（否则 .locked 无法覆盖草稿，且剪映可能改写 meta 文件）。
// 推荐在 SDK 根目录执行：go run ./example/01_basic/

func main() {
	draftFolderPath := `E:\JianyingPro Drafts`
	ffprobePath := `ffprobe`
	videoFiles := []string{`E:\demo\珀莱雅红宝石水乳面霜.mp4`}

	// 创建三个独立草稿进行对比验证
	fmt.Println("===== 三种场景对比验证 =====")
	fmt.Println("将创建三个独立草稿，用于验证剪映中的显示效果")

	// 场景1：只有素材（导入素材但不添加到轨道）
	fmt.Println("\n--- 场景1: 只有素材 ---")
	if err := runOnlyMaterialScenario(draftFolderPath, ffprobePath, videoFiles); err != nil {
		log.Printf("场景1失败: %v", err)
	}

	// 场景2：只有轨道（创建轨道但没有素材）
	fmt.Println("\n--- 场景2: 只有轨道 ---")
	if err := runOnlyTrackScenario(draftFolderPath); err != nil {
		log.Printf("场景2失败: %v", err)
	}

	// 场景3：素材+轨道（完整草稿）
	fmt.Println("\n--- 场景3: 素材+轨道 ---")
	if err := runMaterialPlusTrackScenario(draftFolderPath, ffprobePath, videoFiles); err != nil {
		log.Printf("场景3失败: %v", err)
	}

	fmt.Println("\n===== 所有场景已完成 =====")
	fmt.Println("请完全退出剪映后重新打开，查看三个草稿的不同效果：")
	fmt.Println("  - only_material_demo: 只有素材，无轨道内容")
	fmt.Println("  - only_track_demo: 只有轨道，无素材")
	fmt.Println("  - material_plus_track_demo: 完整草稿")
}

// runOnlyMaterialScenario 场景1：只有素材（导入素材但不添加到轨道）
// 预期效果：剪映中只显示素材库中的素材，时间线为空
func runOnlyMaterialScenario(draftFolderPath, ffprobePath string, videoFiles []string) error {
	folder, err := jianying.NewDraftFolder(draftFolderPath, jianying.WithFFprobePath(ffprobePath))
	if err != nil {
		return fmt.Errorf("创建草稿文件夹失败: %w", err)
	}

	draftName := "only_material_demo"
	fmt.Printf("创建草稿 '%s'...\n", draftName)

	script, err := folder.CreateDraftSimple(draftName, 1920, 1080, true)
	if err != nil {
		return fmt.Errorf("创建草稿失败: %w", err)
	}

	// 只导入素材，不创建轨道，不添加片段
	for _, videoPath := range videoFiles {
		material, err := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
		if err != nil {
			return fmt.Errorf("创建素材失败: %w", err)
		}
		// 关键：只添加素材到素材面板，不写入时间轴 materials.videos
		script.Materials.AddPanelVideoMaterial(material)
		fmt.Printf("  导入素材: %s\n", material.MaterialName)
	}

	if err := script.Save(); err != nil {
		return fmt.Errorf("保存草稿失败: %w", err)
	}

	fmt.Printf("草稿已创建: %s\n", folder.GetDraftPath(draftName))
	return nil
}

// runOnlyTrackScenario 场景2：只有轨道（创建轨道但没有素材）
// 预期效果：剪映中显示空轨道，素材库为空
func runOnlyTrackScenario(draftFolderPath string) error {
	folder, err := jianying.NewDraftFolder(draftFolderPath)
	if err != nil {
		return fmt.Errorf("创建草稿文件夹失败: %w", err)
	}

	draftName := "only_track_demo"
	fmt.Printf("创建草稿 '%s'...\n", draftName)

	script, err := folder.CreateDraftSimple(draftName, 1920, 1080, true)
	if err != nil {
		return fmt.Errorf("创建草稿失败: %w", err)
	}

	// 只创建轨道，不导入任何素材
	if err := script.AddTrack(jianying.TrackTypeVideo, "video1", jianying.WithMute(false), jianying.WithVisible(true)); err != nil {
		return fmt.Errorf("添加视频轨道失败: %w", err)
	}
	if err := script.AddTrack(jianying.TrackTypeAudio, "audio1", jianying.WithMute(false), jianying.WithVisible(true)); err != nil {
		return fmt.Errorf("添加音频轨道失败: %w", err)
	}
	fmt.Println("  创建轨道: video1 (视频轨道), audio1 (音频轨道)")

	if err := script.Save(); err != nil {
		return fmt.Errorf("保存草稿失败: %w", err)
	}

	fmt.Printf("草稿已创建: %s\n", folder.GetDraftPath(draftName))
	return nil
}

// runMaterialPlusTrackScenario 场景3：素材+轨道（完整草稿）
// 预期效果：剪映中显示完整的时间线，包含素材和轨道内容
func runMaterialPlusTrackScenario(draftFolderPath, ffprobePath string, videoFiles []string) error {
	folder, err := jianying.NewDraftFolder(draftFolderPath, jianying.WithFFprobePath(ffprobePath))
	if err != nil {
		return fmt.Errorf("创建草稿文件夹失败: %w", err)
	}

	draftName := "material_plus_track_demo"
	fmt.Printf("创建草稿 '%s'...\n", draftName)

	script, err := folder.CreateDraftSimple(draftName, 1920, 1080, true)
	if err != nil {
		return fmt.Errorf("创建草稿失败: %w", err)
	}

	// 创建轨道
	if err := script.AddTrack(jianying.TrackTypeVideo, "main", jianying.WithMute(false), jianying.WithVisible(true)); err != nil {
		return fmt.Errorf("添加视频轨道失败: %w", err)
	}

	// 导入素材并添加到轨道
	var currentTime int64 = 0
	for _, videoPath := range videoFiles {
		material, err := jianying.NewVideoMaterial(ffprobePath, videoPath, "")
		if err != nil {
			return fmt.Errorf("创建素材失败: %w", err)
		}

		targetTimerange := jianying.NewTimerange(currentTime, material.Duration)
		seg, err := jianying.NewVideoSegment(material, targetTimerange, nil)
		if err != nil {
			return fmt.Errorf("创建片段失败: %w", err)
		}

		if err := script.AddVideoSegment(seg, "main"); err != nil {
			return fmt.Errorf("添加片段失败: %w", err)
		}
		fmt.Printf("  导入素材并添加到轨道: %s\n", material.MaterialName)
		currentTime = seg.End()
	}

	if err := script.Save(); err != nil {
		return fmt.Errorf("保存草稿失败: %w", err)
	}

	fmt.Printf("草稿已创建: %s\n", folder.GetDraftPath(draftName))
	return nil
}
