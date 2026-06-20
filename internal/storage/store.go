package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	"golnk/internal/model"
)

const storageFileName = "shortcuts.json"

// storagePath 返回存储文件路径：%APPDATA%/toolbox/shortcuts.json
func storagePath() (string, error) {
	appData, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(appData, "toolbox")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, storageFileName), nil
}

// Save 将快捷方式列表持久化到本地 JSON 文件
func Save(shortcuts []model.Shortcut, categories []model.Category) error {
	path, err := storagePath()
	if err != nil {
		return err
	}

	// 只保存最少必要字段，不保存实时数据
	type savedShortcut struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		TargetPath string `json:"targetPath"`
		Arguments  string `json:"arguments"`
		WorkingDir string `json:"workingDir"`
		SourcePath string `json:"sourcePath"`
		IconPath   string `json:"iconPath"`
		Category   string `json:"category"`
	}

	type savedData struct {
		Shortcuts  []savedShortcut  `json:"shortcuts"`
		Categories []model.Category `json:"categories"`
	}

	data := savedData{}
	for _, s := range shortcuts {
		data.Shortcuts = append(data.Shortcuts, savedShortcut{
			ID:         s.ID,
			Name:       s.Name,
			TargetPath: s.TargetPath,
			Arguments:  s.Arguments,
			WorkingDir: s.WorkingDir,
			SourcePath: s.SourcePath,
			IconPath:   s.IconPath,
			Category:   s.Category,
		})
	}
	data.Categories = categories

	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, bytes, 0644)
}

// Load 从本地 JSON 文件加载缓存的快捷方式
func Load() ([]model.Shortcut, []model.Category, error) {
	path, err := storagePath()
	if err != nil {
		return nil, nil, err
	}

	bytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	var data struct {
		Shortcuts  []model.Shortcut  `json:"shortcuts"`
		Categories []model.Category `json:"categories"`
	}
	if err := json.Unmarshal(bytes, &data); err != nil {
		return nil, nil, err
	}
	if data.Shortcuts == nil {
		data.Shortcuts = []model.Shortcut{}
	}
	if data.Categories == nil {
		data.Categories = []model.Category{}
	}
	return data.Shortcuts, data.Categories, nil
}

// ===== 配置管理（自定义分类等） =====

// Config 用户配置
type Config struct {
	CustomCategories   []string          `json:"customCategories"`
	ShortcutCategories map[string]string `json:"shortcutCategories"` // shortcutID -> categoryName
}

const configFileName = "config.json"

func configPath() (string, error) {
	appData, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(appData, "toolbox")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

// LoadConfig 加载用户配置
func LoadConfig() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return &Config{}, err
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return &Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(bytes, &cfg); err != nil {
		return &Config{}, err
	}
	if cfg.CustomCategories == nil {
		cfg.CustomCategories = []string{}
	}
	if cfg.ShortcutCategories == nil {
		cfg.ShortcutCategories = make(map[string]string)
	}
	return &cfg, nil
}

// SaveConfig 保存用户配置
func SaveConfig(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	bytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes, 0644)
}
