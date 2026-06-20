package category

import (
	"golnk/internal/model"
)

// GetCategoryIcon 返回分类对应的 emoji 图标
func GetCategoryIcon(catName string) string {
	icons := map[string]string{
		model.CategoryBrowser:   "\U0001F310", // 地球
		model.CategoryDev:       "\U0001F4BB", // 电脑
		model.CategoryOffice:    "\U0001F4C4", // 文档
		model.CategoryMedia:     "\U0001F3B5", // 音符
		model.CategoryGame:      "\U0001F3AE", // 游戏手柄
		model.CategorySystem:    "\U00002699", // 齿轮
		model.CategoryNetwork:   "\U0001F4E2", // 广播
		model.CategoryDesign:    "\U0001F3A8", // 调色板
		model.CategoryEducation: "\U0001F393", // 毕业帽
		model.CategoryOther:     "\U0001F4A0", // 钻石
	}
	if icon, ok := icons[catName]; ok {
		return icon
	}
	return "\U0001F4A0"
}

// GetCategoryColor 返回分类对应的颜色（HSL 格式，前端使用）
func GetCategoryColor(catName string) string {
	colors := map[string]string{
		model.CategoryBrowser:   "210, 100%, 56%",
		model.CategoryDev:       "271, 76%, 53%",
		model.CategoryOffice:    "201, 100%, 36%",
		model.CategoryMedia:     "348, 83%, 47%",
		model.CategoryGame:      "28, 100%, 50%",
		model.CategorySystem:    "0, 0%, 45%",
		model.CategoryNetwork:   "168, 76%, 42%",
		model.CategoryDesign:    "330, 79%, 52%",
		model.CategoryEducation: "145, 63%, 42%",
		model.CategoryOther:     "0, 0%, 60%",
	}
	if c, ok := colors[catName]; ok {
		return c
	}
	return "0, 0%, 60%"
}
