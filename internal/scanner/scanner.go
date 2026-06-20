package scanner

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golnk/internal/model"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// desktopPaths 可能的桌面路径（Windows）
func desktopPaths() []string {
	home, _ := os.UserHomeDir()
	paths := []string{
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "OneDrive", "Desktop"),
		filepath.Join(home, "OneDrive - Personal", "Desktop"),
	}
	// 也检查 PUBLIC 桌面
	public := os.Getenv("PUBLIC")
	if public != "" {
		paths = append(paths, filepath.Join(public, "Desktop"))
	}
	return paths
}

// resolveLnk 使用 Windows Shell API 解析 .lnk 文件
func resolveLnk(lnkPath string) (target, args, workDir, iconLoc string, err error) {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return "", "", "", "", fmt.Errorf("create WScript.Shell failed: %w", err)
	}
	defer unknown.Release()

	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return "", "", "", "", fmt.Errorf("query IDispatch failed: %w", err)
	}
	defer shell.Release()

	// CreateShortcut 返回一个 ShellLinkObject
	result, err := oleutil.CallMethod(shell, "CreateShortcut", lnkPath)
	if err != nil {
		return "", "", "", "", fmt.Errorf("CreateShortcut failed: %w", err)
	}
	shObj := result.ToIDispatch()
	defer shObj.Release()

	if v, err := oleutil.GetProperty(shObj, "TargetPath"); err == nil {
		target = v.ToString()
	}
	if v, err := oleutil.GetProperty(shObj, "Arguments"); err == nil {
		args = v.ToString()
	}
	if v, err := oleutil.GetProperty(shObj, "WorkingDirectory"); err == nil {
		workDir = v.ToString()
	}
	if v, err := oleutil.GetProperty(shObj, "IconLocation"); err == nil {
		iconLoc = v.ToString()
	}

	return target, args, workDir, iconLoc, nil
}

// classifyShortcut 根据目标路径和名称自动分类
func ClassifyShortcut(name, targetPath string) string {
	nameLower := strings.ToLower(name)
	targetLower := strings.ToLower(targetPath)

	// 浏览器
	browsers := []string{"chrome", "firefox", "edge", "opera", "brave", "safari", "iexplore", "360se"}
	for _, b := range browsers {
		if strings.Contains(nameLower, b) || strings.Contains(targetLower, b+".exe") {
			return model.CategoryBrowser
		}
	}

	// 开发工具
	devTools := []string{"code", "visual studio", "goland", "intellij", "pycharm", "webstorm", "sublime",
		"vim", "neovim", "git", "docker", "mysql", "postman", "terminal", "cmd", "powershell",
		"npm", "node", "go", "rust", "python", "vscode", "cursor"}
	for _, d := range devTools {
		if strings.Contains(nameLower, d) || strings.Contains(targetLower, d+".exe") {
			return model.CategoryDev
		}
	}

	// 办公
	officeApps := []string{"word", "excel", "powerpoint", "outlook", "onenote", "wps", "pdf",
		"foxit", "adobe reader", "office", "notion", "obsidian"}
	for _, o := range officeApps {
		if strings.Contains(nameLower, o) || strings.Contains(targetLower, o+".exe") {
			return model.CategoryOffice
		}
	}

	// 影音
	mediaApps := []string{"music", "player", "mpv", "vlc", "potplayer", "kmplayer", "spotify",
		"neteas", "cloudmusic", "bilibili", "youtube", "film", "movie", "media"}
	for _, m := range mediaApps {
		if strings.Contains(nameLower, m) || strings.Contains(targetLower, m+".exe") {
			return model.CategoryMedia
		}
	}

	// 游戏
	gameApps := []string{"game", "steam", "epic", "origin", "battle", "lol", "league",
		"dota", "warcraft", "overwatch", "minecraft", "genshin"}
	for _, g := range gameApps {
		if strings.Contains(nameLower, g) || strings.Contains(targetLower, g+".exe") {
			return model.CategoryGame
		}
	}

	// 系统工具
	sysTools := []string{"control", "task manager", "regedit", "msconfig", "explorer",
		"disk", "defrag", "clean", "security", "defender", "calc", "notepad",
		"snipping", "clipboard", "magnify"}
	for _, s := range sysTools {
		if strings.Contains(nameLower, s) || strings.Contains(targetLower, s+".exe") {
			return model.CategorySystem
		}
	}

	// 网络通讯
	netApps := []string{"wechat", "qq", "tim", "dingtalk", "feishu", "lark", "slack",
		"discord", "telegram", "whatsapp", "skype", "zoom", "teams", "mumble"}
	for _, n := range netApps {
		if strings.Contains(nameLower, n) || strings.Contains(targetLower, n+".exe") {
			return model.CategoryNetwork
		}
	}

	// 设计创作
	designApps := []string{"photoshop", "ps", "illustrator", "ai", "figma", "sketch",
		"blender", "maya", "3ds", "autocad", "premiere", "after effects", "ae",
		"lightroom", "capture one", "coreldraw", "clip studio"}
	for _, d := range designApps {
		if strings.Contains(nameLower, d) || strings.Contains(targetLower, d+".exe") {
			return model.CategoryDesign
		}
	}

	// 学习
	eduApps := []string{"dictionary", "translator", "dict", "anki", "coursera", "duolingo",
		"khan", "academy", "learn", "study", "edu", "dida", "todo"}
	for _, e := range eduApps {
		if strings.Contains(nameLower, e) || strings.Contains(targetLower, e+".exe") {
			return model.CategoryEducation
		}
	}

	return model.CategoryOther
}

// ScanDesktop 扫描桌面所有快捷方式
func ScanDesktop() ([]model.Shortcut, []model.Category, error) {
	found := make(map[string]bool)
	var shortcuts []model.Shortcut
	var mu sync.Mutex
	var wg sync.WaitGroup

	paths := desktopPaths()

	for _, deskPath := range paths {
		lnkFiles, err := filepath.Glob(filepath.Join(deskPath, "*.lnk"))
		if err != nil {
			continue
		}

		for _, lnkPath := range lnkFiles {
			// 去重（OneDrive 和本地桌面可能有相同的快捷方式）
			mu.Lock()
			if found[lnkPath] {
				mu.Unlock()
				continue
			}
			found[lnkPath] = true
			mu.Unlock()

			wg.Add(1)
			go func(path string) {
				defer wg.Done()
				s := parseLnk(path)
				if s != nil {
					mu.Lock()
					shortcuts = append(shortcuts, *s)
					mu.Unlock()
				}
			}(lnkPath)
		}
	}

	wg.Wait()

	// 统计分类信息
	categoryMap := make(map[string]int)
	for _, s := range shortcuts {
		categoryMap[s.Category]++
	}
	// 保证"其他"在最后
	var categories []model.Category
	for _, cat := range []string{
		model.CategoryBrowser, model.CategoryDev, model.CategoryOffice,
		model.CategoryMedia, model.CategoryGame, model.CategorySystem,
		model.CategoryNetwork, model.CategoryDesign, model.CategoryEducation,
	} {
		if count, ok := categoryMap[cat]; ok {
			categories = append(categories, model.Category{Name: cat, Count: count})
			delete(categoryMap, cat)
		}
	}
	// 剩余的分类（包括"其他"）
	for name, count := range categoryMap {
		categories = append(categories, model.Category{Name: name, Count: count})
	}

	return shortcuts, categories, nil
}

// parseLnk 解析单个 .lnk 文件
func parseLnk(lnkPath string) *model.Shortcut {
	info, err := os.Stat(lnkPath)
	if err != nil {
		return nil
	}

	target, args, workDir, iconLoc, err := resolveLnk(lnkPath)
	if err != nil {
		// 解析失败，仍然使用文件名作为兜底
		name := strings.TrimSuffix(info.Name(), ".lnk")
		return &model.Shortcut{
			ID:         fmt.Sprintf("%x", md5.Sum([]byte(lnkPath))),
			Name:       name,
			TargetPath: "(无法解析)",
			SourcePath: lnkPath,
			Category:   model.CategoryOther,
			IsValid:    false,
			FileSize:   info.Size(),
		}
	}

	name := strings.TrimSuffix(info.Name(), ".lnk")
	isValid := false
	if target != "" {
		_, err = os.Stat(target)
		isValid = err == nil
	}

	// 解析图标路径（如果获取到了）
	iconPath := iconLoc
	if iconPath == "" {
		iconPath = target
	}

	category := ClassifyShortcut(name, target)

	return &model.Shortcut{
		ID:         fmt.Sprintf("%x", md5.Sum([]byte(lnkPath))),
		Name:       name,
		TargetPath: target,
		Arguments:  args,
		WorkingDir: workDir,
		SourcePath: lnkPath,
		IconPath:   iconPath,
		Category:   category,
		IsValid:    isValid,
		FileSize:   info.Size(),
	}
}
