package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"unsafe"

	"golnk/internal/category"
	"golnk/internal/icon"
	"golnk/internal/model"
	"golnk/internal/scanner"
	"golnk/internal/storage"

	"golang.org/x/sys/windows"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return "欢迎使用快捷方式工具箱！"
}

// GetShortcuts 获取所有快捷方式（合并桌面扫描 + 本地缓存）
func (a *App) GetShortcuts() (map[string]interface{}, error) {
	liveShortcuts, _, err := scanner.ScanDesktop()
	if err != nil {
		return nil, err
	}

	cachedShortcuts, _, err := storage.Load()
	if err != nil {
		cachedShortcuts = nil
	}

	// 合并：以 ID 为 key
	merged := make(map[string]model.Shortcut)
	for _, s := range liveShortcuts {
		s.IsCached = false
		merged[s.ID] = s
	}
	for _, s := range cachedShortcuts {
		if _, exists := merged[s.ID]; !exists {
			s.IsCached = true
			// 🔄 每次加载重新检测目标文件是否存在（不是看桌面 .lnk）
			if s.TargetPath != "" && s.TargetPath != "(无法解析)" {
				_, err := os.Stat(s.TargetPath)
				s.IsValid = err == nil
			} else {
				s.IsValid = false
			}
			merged[s.ID] = s
		}
	}

	// 加载自定义分类映射，覆盖自动分类
	customCats, _ := storage.LoadConfig()

	var allShortcuts []model.Shortcut
	categoryMap := make(map[string]int)
	for _, s := range merged {
		if cat, ok := customCats.ShortcutCategories[s.ID]; ok {
			s.Category = cat
		}
		// 提取图标（懒加载模式：前台按需请求，这里只留空）
		s.IconURL = ""
		allShortcuts = append(allShortcuts, s)
		categoryMap[s.Category]++
	}

	// 构建有序分类列表
	customCategoryList := customCats.CustomCategories

	var categories []model.Category
	added := make(map[string]bool)

	for _, c := range customCategoryList {
		if count, ok := categoryMap[c]; ok {
			categories = append(categories, model.Category{Name: c, Count: count})
			added[c] = true
		}
	}
	for _, cat := range []string{
		model.CategoryBrowser, model.CategoryDev, model.CategoryOffice,
		model.CategoryMedia, model.CategoryGame, model.CategorySystem,
		model.CategoryNetwork, model.CategoryDesign, model.CategoryEducation,
	} {
		if count, ok := categoryMap[cat]; ok && !added[cat] {
			categories = append(categories, model.Category{Name: cat, Count: count})
			added[cat] = true
		}
	}
	for name, count := range categoryMap {
		if !added[name] {
			categories = append(categories, model.Category{Name: name, Count: count})
			added[name] = true
		}
	}

	// 持久化保存
	allCats := make([]model.Category, len(categories))
	copy(allCats, categories)
	if err := storage.Save(allShortcuts, allCats); err != nil {
		println("存储缓存失败:", err.Error())
	}

	// 为分类补充图标和颜色
	type catInfo struct {
		Name  string `json:"name"`
		Icon  string `json:"icon"`
		Color string `json:"color"`
		Count int    `json:"count"`
	}
	var enrichedCats []catInfo
	for _, c := range categories {
		enrichedCats = append(enrichedCats, catInfo{
			Name:  c.Name,
			Icon:  category.GetCategoryIcon(c.Name),
			Color: category.GetCategoryColor(c.Name),
			Count: c.Count,
		})
	}

	total := len(allShortcuts)
	valid := 0
	invalid := 0
	cached := 0
	for _, s := range allShortcuts {
		if s.IsCached {
			cached++
		}
		if s.IsValid {
			valid++
		} else {
			invalid++
		}
	}

	return map[string]interface{}{
		"shortcuts":    allShortcuts,
		"categories":   enrichedCats,
		"totalCount":   total,
		"validCount":   valid,
		"invalidCount": invalid,
		"cachedCount":  cached,
	}, nil
}

// ===== ShellExecute (无黑框启动) =====

var (
	shell32   = windows.NewLazySystemDLL("shell32.dll")
	shellExec = shell32.NewProc("ShellExecuteW")
)

const swShownormal = 1

// OpenTarget 启动目标程序（使用 ShellExecuteW，无黑框闪烁）
func (a *App) OpenTarget(targetPath, args, workDir string) string {
	targetPath = strings.TrimSpace(targetPath)
	if targetPath == "" || targetPath == "(无法解析)" {
		return "目标路径无效"
	}

	tp, _ := windows.UTF16PtrFromString(targetPath)
	ap, _ := windows.UTF16PtrFromString(args)
	wd, _ := windows.UTF16PtrFromString(workDir)
	op, _ := windows.UTF16PtrFromString("open")

	ret, _, _ := shellExec.Call(
		0,
		uintptr(unsafe.Pointer(op)),
		uintptr(unsafe.Pointer(tp)),
		uintptr(unsafe.Pointer(ap)),
		uintptr(unsafe.Pointer(wd)),
		swShownormal,
	)
	if ret <= 32 {
		return fmt.Sprintf("启动失败 (错误码: %d)", ret)
	}
	return ""
}

// OpenFileLocation 在资源管理器中打开文件所在位置
func (a *App) OpenFileLocation(sourcePath string) string {
	if sourcePath == "" {
		return "路径为空"
	}
	cmd := "explorer"
	arg := "/select,\"" + sourcePath + "\""
	cp, _ := windows.UTF16PtrFromString(cmd)
	ap, _ := windows.UTF16PtrFromString(arg)
	op, _ := windows.UTF16PtrFromString("open")

	ret, _, _ := shellExec.Call(
		0,
		uintptr(unsafe.Pointer(op)),
		uintptr(unsafe.Pointer(cp)),
		uintptr(unsafe.Pointer(ap)),
		0,
		swShownormal,
	)
	if ret <= 32 {
		return fmt.Sprintf("打开失败 (错误码: %d)", ret)
	}
	return ""
}

// ===== 图标提取 =====

// GetShortcutIcon 提取快捷方式目标程序的图标，返回 base64 PNG
// 结果会被缓存，多次调用同一路径不会重复提取
func (a *App) GetShortcutIcon(targetPath string) string {
	return icon.ExtractIconBase64(targetPath)
}

// ===== 自定义分类 =====

func (a *App) GetCustomCategories() []string {
	cfg, _ := storage.LoadConfig()
	return cfg.CustomCategories
}

func (a *App) AddCustomCategory(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "分类名称不能为空"
	}
	cfg, _ := storage.LoadConfig()
	for _, builtin := range []string{
		model.CategoryBrowser, model.CategoryDev, model.CategoryOffice,
		model.CategoryMedia, model.CategoryGame, model.CategorySystem,
		model.CategoryNetwork, model.CategoryDesign, model.CategoryEducation,
		model.CategoryOther,
	} {
		if name == builtin {
			return "不能添加与内置分类同名的分类"
		}
	}
	for _, c := range cfg.CustomCategories {
		if c == name {
			return "该分类已存在"
		}
	}
	cfg.CustomCategories = append(cfg.CustomCategories, name)
	if err := storage.SaveConfig(cfg); err != nil {
		return "保存失败: " + err.Error()
	}
	return ""
}

func (a *App) RemoveCustomCategory(name string) string {
	cfg, _ := storage.LoadConfig()
	found := false
	for i, c := range cfg.CustomCategories {
		if c == name {
			cfg.CustomCategories = append(cfg.CustomCategories[:i], cfg.CustomCategories[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return "分类不存在"
	}
	for id, cat := range cfg.ShortcutCategories {
		if cat == name {
			delete(cfg.ShortcutCategories, id)
		}
	}
	if err := storage.SaveConfig(cfg); err != nil {
		return "保存失败: " + err.Error()
	}
	return ""
}

func (a *App) GetCategoryIcons() map[string]map[string]string {
	result := make(map[string]map[string]string)
	for _, catName := range []string{
		model.CategoryBrowser, model.CategoryDev, model.CategoryOffice,
		model.CategoryMedia, model.CategoryGame, model.CategorySystem,
		model.CategoryNetwork, model.CategoryDesign, model.CategoryEducation,
		model.CategoryOther,
	} {
		result[catName] = map[string]string{
			"icon":  category.GetCategoryIcon(catName),
			"color": category.GetCategoryColor(catName),
		}
	}
	cfg, _ := storage.LoadConfig()
	for _, catName := range cfg.CustomCategories {
		result[catName] = map[string]string{
			"icon":  category.GetCategoryIcon(catName),
			"color": category.GetCategoryColor(catName),
		}
	}
	return result
}

func (a *App) SetShortcutCategory(shortcutID, newCategory string) string {
	currCfg, _ := storage.LoadConfig()
	if newCategory == "" || newCategory == "自动" {
		delete(currCfg.ShortcutCategories, shortcutID)
	} else {
		if currCfg.ShortcutCategories == nil {
			currCfg.ShortcutCategories = make(map[string]string)
		}
		currCfg.ShortcutCategories[shortcutID] = newCategory
	}
	cachedSCs, _, _ := storage.Load()
	for i, s := range cachedSCs {
		if s.ID == shortcutID {
			if newCategory == "" || newCategory == "自动" {
				cachedSCs[i].Category = ""
			} else {
				cachedSCs[i].Category = newCategory
			}
			break
		}
	}
	if err := storage.SaveConfig(currCfg); err != nil {
		return "保存失败: " + err.Error()
	}
	return ""
}

func (a *App) GetAllCategoryNames() []string {
	builtins := []string{
		"自动",
		model.CategoryBrowser, model.CategoryDev, model.CategoryOffice,
		model.CategoryMedia, model.CategoryGame, model.CategorySystem,
		model.CategoryNetwork, model.CategoryDesign, model.CategoryEducation,
		model.CategoryOther,
	}
	cfg, _ := storage.LoadConfig()
	seen := make(map[string]bool)
	var result []string
	for _, c := range builtins {
		if !seen[c] {
			result = append(result, c)
			seen[c] = true
		}
	}
	for _, c := range cfg.CustomCategories {
		if !seen[c] {
			result = append(result, c)
			seen[c] = true
		}
	}
	sort.Strings(result)
	sort.Slice(result, func(i, j int) bool {
		if result[i] == "自动" {
			return true
		}
		if result[j] == "自动" {
			return false
		}
		return result[i] < result[j]
	})
	return result
}

// ===== 快捷方式 CRUD =====

func (a *App) AddShortcutManually(name, targetPath, category string) string {
	name = strings.TrimSpace(name)
	targetPath = strings.TrimSpace(targetPath)
	if targetPath == "" {
		return "目标路径不能为空"
	}
	if name == "" {
		parts := strings.Split(strings.TrimRight(targetPath, "\\/"), "\\")
		name = strings.TrimSuffix(parts[len(parts)-1], ".lnk")
	}

	id := fmt.Sprintf("%x", fmt.Sprintf("%s|%s", name, targetPath))
	shortcut := model.Shortcut{
		ID:         id,
		Name:       name,
		TargetPath: targetPath,
		SourcePath: targetPath,
		IconPath:   targetPath,
		Category:   category,
		IsCached:   true,
		IsValid:    true,
	}
	if _, err := os.Stat(targetPath); err != nil {
		shortcut.IsValid = false
	}
	if category == "" {
		shortcut.Category = scanner.ClassifyShortcut(name, targetPath)
	}

	cachedSCs, cats, _ := storage.Load()
	exists := false
	for i, s := range cachedSCs {
		if s.ID == id {
			cachedSCs[i] = shortcut
			exists = true
			break
		}
	}
	if !exists {
		cachedSCs = append(cachedSCs, shortcut)
	}
	if err := storage.Save(cachedSCs, cats); err != nil {
		return "保存失败: " + err.Error()
	}
	return ""
}

func (a *App) RemoveShortcut(shortcutID string) string {
	cachedSCs, cats, _ := storage.Load()
	filtered := cachedSCs[:0]
	for _, s := range cachedSCs {
		if s.ID != shortcutID {
			filtered = append(filtered, s)
		}
	}
	if err := storage.Save(filtered, cats); err != nil {
		return "删除失败: " + err.Error()
	}
	cfg, _ := storage.LoadConfig()
	delete(cfg.ShortcutCategories, shortcutID)
	storage.SaveConfig(cfg)
	return ""
}
