package jianying

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// JianyingPaths 剪映配置路径（从 globalSetting 读取）
type JianyingPaths struct {
	DraftsDir    string
	MaterialsDir string
}

// LoadJianyingPaths 读取剪映草稿目录与素材库目录
func LoadJianyingPaths() (*JianyingPaths, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return nil, fmt.Errorf("LOCALAPPDATA is not set")
	}

	globalFile := filepath.Join(localAppData, "JianyingPro", "User Data", "Config", "globalSetting")
	f, err := os.Open(globalFile)
	if err != nil {
		return nil, fmt.Errorf("open globalSetting: %w", err)
	}
	defer f.Close()

	p := &JianyingPaths{
		DraftsDir:    filepath.Join(localAppData, "JianyingPro", "User Data", "Projects", "com.lveditor.draft"),
		MaterialsDir: filepath.Join(localAppData, "JianyingPro", "User Data", "Download"),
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
