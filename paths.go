package jianying

import (
	"bufio"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

// JianyingPaths 剪映配置路径（从 globalSetting 读取）
type JianyingPaths struct {
	DraftsDir    string
	MaterialsDir string
}

// jianyingUserDataRoot 返回剪映 User Data 根目录（跨平台）
func jianyingUserDataRoot() (string, error) {
	switch runtime.GOOS {
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			return "", fmt.Errorf("LOCALAPPDATA is not set")
		}
		return filepath.Join(localAppData, "JianyingPro", "User Data"), nil
	case "darwin":
		usr, err := user.Current()
		if err != nil {
			return "", fmt.Errorf("获取当前用户失败: %w", err)
		}
		return filepath.Join(usr.HomeDir, "Movies", "JianyingPro", "User Data"), nil
	default:
		return "", fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}
}

// LoadJianyingPaths 读取剪映草稿目录与素材库目录
func LoadJianyingPaths() (*JianyingPaths, error) {
	userDataRoot, err := jianyingUserDataRoot()
	if err != nil {
		return nil, err
	}

	globalFile := filepath.Join(userDataRoot, "Config", "globalSetting")
	f, err := os.Open(globalFile)
	if err != nil {
		return nil, fmt.Errorf("open globalSetting: %w", err)
	}
	defer f.Close()

	p := &JianyingPaths{
		DraftsDir:    filepath.Join(userDataRoot, "Projects", "com.lveditor.draft"),
		MaterialsDir: filepath.Join(userDataRoot, "Download"),
	}

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "currentCustomDraftPath=") {
			if v := unescapeIniValue(strings.TrimPrefix(line, "currentCustomDraftPath=")); v != "" {
				p.DraftsDir = v
			}
		} else if strings.HasPrefix(line, "customMaterialPath=") {
			if v := unescapeIniValue(strings.TrimPrefix(line, "customMaterialPath=")); v != "" {
				p.MaterialsDir = v
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

func unescapeIniValue(s string) string {
	s = strings.ReplaceAll(s, `\\`, `\`)
	return strings.Trim(s, `"`)
}
