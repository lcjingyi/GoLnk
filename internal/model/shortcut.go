package model

// Shortcut 表示一个桌面快捷方式
type Shortcut struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	TargetPath string `json:"targetPath"`
	Arguments  string `json:"arguments"`
	WorkingDir string `json:"workingDir"`
	SourcePath string `json:"sourcePath"`
	IconPath   string `json:"iconPath"`
	IconURL    string `json:"iconURL"`    // base64 图标数据（仅运行时，不存文件）
	Category   string `json:"category"`
	IsValid    bool   `json:"isValid"`    // 目标程序文件是否存在
	IsCached   bool   `json:"isCached"`
	FileSize   int64  `json:"fileSize"`
}

// Category 快捷方式分类
type Category struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Count int    `json:"count"`
}

const (
	CategoryBrowser   = "浏览器"
	CategoryDev       = "开发工具"
	CategoryOffice    = "办公"
	CategoryMedia     = "影音娱乐"
	CategoryGame      = "游戏"
	CategorySystem    = "系统工具"
	CategoryNetwork   = "网络通讯"
	CategoryDesign    = "设计创作"
	CategoryEducation = "学习"
	CategoryOther     = "其他"
)
