package icon

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

var (
	cacheMu   sync.RWMutex
	memCache  = make(map[string]string) // filePath -> base64 PNG
	dirty     bool                       // 是否有新数据需要写盘
	cachePath string
)

func init() {
	// 初始化时确定缓存路径并加载磁盘缓存
	appData, err := os.UserConfigDir()
	if err != nil {
		return
	}
	dir := filepath.Join(appData, "toolbox")
	cachePath = filepath.Join(dir, "icon_cache.json")
	loadDiskCache()
}

type iconCache struct {
	Icons map[string]string `json:"icons"`
}

func loadDiskCache() {
	if cachePath == "" {
		return
	}
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return // 首次使用，没有缓存
	}
	var c iconCache
	if err := json.Unmarshal(data, &c); err != nil {
		return
	}
	if c.Icons != nil {
		memCache = c.Icons
	}
}

func saveDiskCache() {
	if cachePath == "" || !dirty {
		return
	}
	c := iconCache{Icons: memCache}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(cachePath, data, 0644)
	dirty = false
}

// ExtractIconBase64 提取文件的图标，返回 base64 编码的 PNG 数据
// 优先从磁盘缓存读取，首次提取后自动缓存到硬盘
func ExtractIconBase64(filePath string) string {
	if filePath == "" {
		return ""
	}

	// 读内存缓存
	cacheMu.RLock()
	if cached, ok := memCache[filePath]; ok {
		cacheMu.RUnlock()
		return cached
	}
	cacheMu.RUnlock()

	// 使用 PowerShell 提取图标（隐藏窗口，无闪烁）
	psCmd := fmt.Sprintf(
		`Add-Type -AssemblyName System.Drawing; try { $icon=[System.Drawing.Icon]::ExtractAssociatedIcon('%s'); if($icon -ne $null){ $ms=New-Object System.IO.MemoryStream; $icon.ToBitmap().Save($ms,[System.Drawing.Imaging.ImageFormat]::Png); [Convert]::ToBase64String($ms.ToArray()) } } catch { '' }`,
		strings.ReplaceAll(filePath, "'", "''"),
	)

	cmd := exec.Command(
		"powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	out, err := cmd.Output()
	result := ""
	if err == nil {
		result = strings.TrimSpace(string(out))
	}

	// 保存到内存缓存 + 标记写盘
	cacheMu.Lock()
	memCache[filePath] = result
	dirty = true
	cacheMu.Unlock()

	// 异步写盘（不阻塞）
	go saveDiskCache()

	return result
}

// WarmupCache 预热缓存：批量检查并提前提取缺失的图标
func WarmupCache(paths []string) {
	for _, p := range paths {
		if p == "" || p == "(无法解析)" {
			continue
		}
		cacheMu.RLock()
		_, ok := memCache[p]
		cacheMu.RUnlock()
		if !ok {
			ExtractIconBase64(p)
		}
	}
}

// GetCachedCount 返回当前缓存的图标数量
func GetCachedCount() int {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	return len(memCache)
}
