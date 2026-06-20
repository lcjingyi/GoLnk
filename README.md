# GoLnk — 桌面快捷方式管理工具

> 使用 Go + Wails v2 + Vue 3 构建的 Windows 桌面快捷方式管理工具
>
> **关键词**: Wails, Vue 3, Windows Shell API, COM, WebView2, Go 桌面应用

---

## 📋 项目信息

| 项目 | 值 |
|------|-----|
| 开发语言 | Go 1.24 + Vue 3 (Vite) |
| 桌面框架 | Wails v2.12.0 |
| 目标平台 | Windows 10/11 (amd64) |
| 构建工具 | `wails build` |
| 数据存储 | `%APPDATA%/GoLnk/` (JSON 文件) |
| 窗口 | 1280×800, 最小 900×600, 暗色背景 #1B2636 |

---

## 🚀 快速开始

```bash
# 运行编译好的程序
./build/bin/GoLnk.exe

# 或开发模式（热重载）
export PATH="$PATH:$HOME/go/bin"
wails dev
```

### 环境要求

- [Go 1.23+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- [Microsoft Edge WebView2](https://developer.microsoft.com/en-us/microsoft-edge/webview2/)（Win10 22H2+ 已内置）

### 构建

```bash
export PATH="$PATH:$HOME/go/bin"
wails build
# 输出: build/bin/GoLnk.exe (~11MB)
```

---

## 🏗️ 架构总览

```
┌─────────────────────────────────────────────────────────┐
│  Wails App (WebView2)                                   │
│  ┌─────────────────────┐  ┌───────────────────────────┐ │
│  │  Go Backend         │  │  Vue 3 Frontend           │ │
│  │  ────────────       │  │  ──────────────           │ │
│  │  • app.go (API)     │◄─┤  • App.vue (layout)       │ │
│  │  • scanner/         │  │  • components/            │ │
│  │  • storage/         │  │  • style.css (dark theme) │ │
│  │  • icon/            │  │                           │ │
│  │  • category/        │  └───────────────────────────┘ │
│  │  • model/           │                                │
│  └─────────────────────┘                                │
└─────────────────────────────────────────────────────────┘
```

### 数据流

```
桌面 .lnk 文件 ──→ scanner.ScanDesktop() ──→ 解析目标路径/参数
                                                    │
                                                    ▼
                              ┌─────────── 合并 ───────────┐
                              │                           │
                          liveShortcuts            cachedShortcuts
                          (当前桌面扫描)          (storage.Load())
                              │                           │
                              └───── merged (以 ID 去重) ──┘
                                        │
                                        ▼
                              storage.Save() ←── 持久化到 JSON
                                        │
                                        ▼
                              app.GetShortcuts() → 前端渲染
```

---

## 📁 项目结构（详细）

```
GoLnk/
│
├── main.go                          # 程序入口
│   ├── 嵌入前端 dist 目录 (embed.FS)
│   ├── 创建 App 实例
│   └── 启动 Wails 窗口 (1280×800)
│
├── app.go                           # ⭐ 核心：Wails 绑定的 API 方法
│   ├── GetShortcuts()               #   - 扫描+合并+持久化+返回
│   ├── OpenTarget()                 #   - ShellExecuteW 启动程序
│   ├── OpenFileLocation()           #   - 资源管理器定位文件
│   ├── GetShortcutIcon()            #   - 提取程序图标(base64)
│   ├── AddShortcutManually()        #   - 手动添加快捷方式
│   ├── RemoveShortcut()             #   - 删除快捷方式
│   ├── AddCustomCategory()          #   - 创建自定义分类
│   ├── RemoveCustomCategory()       #   - 删除自定义分类
│   ├── SetShortcutCategory()        #   - 修改快捷方式分类
│   ├── GetAllCategoryNames()        #   - 获取所有分类名
│   └── GetCategoryIcons()           #   - 分类图标+颜色
│
├── wails.json                       # Wails 配置
│
├── internal/                        # ⭐ 后端核心包
│   │
│   ├── model/
│   │   └── shortcut.go              # 数据模型定义
│   │       ├── Shortcut 结构体       #   - 快捷方式的全部字段
│   │       └── Category 结构体       #   - 分类名称+计数
│   │       └── 内置分类常量          #   - 10 种内置分类
│   │
│   ├── scanner/
│   │   └── scanner.go               # 桌面扫描 + .lnk 解析
│   │       ├── ScanDesktop()         #   - 遍历桌面路径找 *.lnk
│   │       ├── resolveLnk()          #   - COM WScript.Shell 解析 .lnk
│   │       └── ClassifyShortcut()    #   - 按名称/路径自动归类
│   │
│   ├── category/
│   │   └── classifier.go            # 分类辅助
│   │       ├── GetCategoryIcon()     #   - 分类 → emoji 图标
│   │       └── GetCategoryColor()    #   - 分类 → HSL 颜色
│   │
│   ├── storage/
│   │   └── store.go                 # 本地持久化（JSON 文件）
│   │       ├── Save()                #   - 保存快捷方式缓存
│   │       ├── Load()                #   - 加载快捷方式缓存
│   │       ├── SaveConfig()          #   - 保存用户配置
│   │       └── LoadConfig()          #   - 加载用户配置（自定义分类）
│   │
│   └── icon/
│       └── extractor.go             # 程序图标提取
│           ├── ExtractIconBase64()   #   - PowerShell 提取图标→base64
│           ├── WarmupCache()         #   - 批量预热图标缓存
│           └── 自动磁盘缓存          #   - icon_cache.json 持久化
│
├── frontend/                        # ⭐ Vue 3 前端
│   ├── index.html                   # HTML 入口
│   ├── package.json                 # 依赖: vue 3, vite 3
│   ├── vite.config.js               # Vite 配置
│   │
│   └── src/
│       ├── main.js                  # Vue 挂载入口
│       ├── style.css                # 全局样式（暗色主题设计系统）
│       │   ├── CSS 变量              #   - 颜色/圆角/阴影/间距
│       │   ├── 布局                  #   - sidebar + main-content
│       │   ├── 组件样式              #   - 卡片/按钮/徽章/搜索框
│       │   └── 动画                  #   - fadeInUp 卡片入场
│       │
│       ├── App.vue                  # ⭐ 主布局 + 状态管理
│       │   ├── State                #   - shortcuts[], categories[]
│       │   ├── 计算属性              #   - filteredShortcuts (搜索+分类)
│       │   ├── 方法                  #   - loadShortcuts(), deleteShortcut()
│       │   └── 弹窗                  #   - CategoryManager / NewShortcutDialog
│       │
│       └── components/
│           ├── CategoryPanel.vue     # 侧边栏分类导航
│           ├── SearchBar.vue         # 搜索框
│           ├── ShortcutGrid.vue      # 卡片网格 + 空白区域右键
│           ├── ShortcutCard.vue      # ⭐ 快捷方式卡片（核心组件）
│           │   ├── 图标              #   - 懒加载真实程序图标
│           │   ├── 操作              #   - 打开/定位/删除(✕)
│           │   ├── 状态              #   - 有效/失效/缓存标识
│           │   ├── 分类切换          #   - 点击标签弹出选择器
│           │   └── 右键菜单          #   - 打开/定位/更改分类/删除
│           ├── ContextMenu.vue       # 通用右键菜单组件
│           ├── CategoryManager.vue   # 自定义分类管理弹窗
│           ├── NewShortcutDialog.vue # 手动添加快捷方式弹窗
│           └── DropZone.vue          # 拖拽添加区域（预留）
│
└── build/bin/GoLnk.exe            # 编译产物
```

---

## 🔄 核心数据流详解

### 1. 启动 → 加载快捷方式

```
app.GetShortcuts()
  │
  ├── 1. scanner.ScanDesktop()
  │       └── 遍历 C:\Users\<USER>\Desktop\*.lnk
  │       └── 也检查 OneDrive/Desktop, Public/Desktop
  │       └── 每个 .lnk 用 COM WScript.Shell 解析
  │             ├── TargetPath      → 目标程序路径
  │             ├── Arguments       → 命令行参数
  │             ├── WorkingDirectory → 工作目录
  │             └── IconLocation    → 图标路径
  │       └── 自动归类 (ClassifyShortcut)
  │       └── os.Stat 检查目标是否存在 → IsValid
  │
  ├── 2. storage.Load()
  │       └── 读取 %APPDATA%/GoLnk/shortcuts.json
  │       └── 返回之前缓存的快捷方式
  │
  ├── 3. 合并 (以 ID 去重)
  │       ├── 桌面存在的 → IsCached=false
  │       ├── 桌面已删但缓存有的 → IsCached=true, 重新 os.Stat
  │       └── 应用用户自定义分类覆盖
  │
  ├── 4. storage.Save() 持久化合并结果
  │
  └── 5. 返回 { shortcuts[], categories[], stats } → 前端渲染
```

### 2. 有效/失效判定

```go
// 每次加载都重新检测目标文件是否存在
_, err := os.Stat(s.TargetPath)
s.IsValid = err == nil  // 文件存在=有效，被卸载=失效
```

| 状态 | 含义 | 卡片显示 |
|------|------|---------|
| ✅ 有效 | 目标 .exe 文件存在 | 绿色徽章 |
| ❌ 失效 | 目标文件已被删除（软件卸载） | 红色徽章 |
| 📦 缓存 | 桌面 .lnk 已删，但目标程序还在 | 橙色徽章 |

### 3. 图标提取与缓存

```
ShortcutCard onMounted()
  └── GetShortcutIcon(targetPath)
        └── icon.ExtractIconBase64(path)
              ├── 检查内存缓存 (map[string]string)
              ├── 检查磁盘缓存 (icon_cache.json)
              ├── 都没命中 → PowerShell 提取
              │     └── [System.Drawing.Icon]::ExtractAssociatedIcon()
              │     └── 保存到内存+磁盘
              └── 返回 base64 PNG → 前端 <img> 显示
```

---

## 🗄️ 数据存储文件

所有文件位于 `%APPDATA%/GoLnk/`

| 文件 | 格式 | 用途 |
|------|------|------|
| `shortcuts.json` | JSON | 快捷方式缓存（名称/路径/参数/分类） |
| `config.json` | JSON | 用户配置（自定义分类列表 + 分类映射） |
| `icon_cache.json` | JSON | 图标缓存（路径 → base64 PNG） |

### shortcuts.json 格式

```json
{
  "shortcuts": [
    {
      "id": "md5(name|path)",
      "name": "Chrome",
      "targetPath": "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
      "arguments": "",
      "workingDir": "",
      "sourcePath": "C:\\Users\\user\\Desktop\\Chrome.lnk",
      "iconPath": "",
      "category": "浏览器"
    }
  ],
  "categories": [
    { "name": "浏览器", "count": 5 }
  ]
}
```

### config.json 格式

```json
{
  "customCategories": ["渗透", "逆向"],
  "shortcutCategories": {
    "md5hash1": "渗透",
    "md5hash2": "工具"
  }
}
```

---

## 🖥️ 前后端通信（Wails Bind）

Go 后端的方法通过 `Bind` 暴露给前端，前端通过 `window.go.main.App.方法名()` 调用。

```javascript
// 前端调用示例
const result = await window.go.main.App.GetShortcuts()
const err = await window.go.main.App.OpenTarget(path, args, workDir)
const err = await window.go.main.App.RemoveShortcut(id)
const b64 = await window.go.main.App.GetShortcutIcon(path)
```

所有返回 `string` 的方法：空字符串=成功，非空=错误信息。

---

## 🎨 前端组件树

```
App.vue
├── CategoryPanel.vue       ← 侧边栏分类列表
├── SearchBar.vue           ← 搜索框
├── ShortcutGrid.vue        ← 卡片网格（含空白区域右键菜单）
│   └── ShortcutCard.vue    ← 每个快捷方式卡片
│       └── ContextMenu.vue ← 右键菜单（卡片操作）
├── DropZone.vue            ← 底部拖拽区域
├── CategoryManager.vue     ← 弹窗：管理自定义分类
└── NewShortcutDialog.vue   ← 弹窗：手动添加快捷方式
```

### 关键交互

| 操作 | 触发方式 | 效果 |
|------|---------|------|
| 打开程序 | 点击「▶ 打开」按钮 / 右键菜单 | ShellExecuteW 启动 |
| 定位文件 | 点击「📂 定位」按钮 / 右键菜单 | 资源管理器打开 |
| 删除 | 鼠标悬停右上角 ✕ / 右键菜单 | 从缓存移除 |
| 更改分类 | 点击分类标签 / 右键菜单 | 弹出分类选择器 |
| 新建快捷方式 | 空白区域右键 / 顶部「➕ 新建」按钮 | 弹窗填写路径 |
| 管理分类 | 顶部「🏷️ 分类」按钮 / 空白区域右键 | 弹窗增删 |
| 搜索 | 顶部搜索框输入 | 实时过滤名称+路径 |
| 刷新 | 顶部「⟳ 刷新」按钮 / 空白区域右键 | 重新扫描桌面 |

---

## ⚙️ 关键技术细节

### Windows Shell API (.lnk 解析)

```go
// 使用 COM WScript.Shell 解析 .lnk 文件
unknown, _ := oleutil.CreateObject("WScript.Shell")
shell, _ := unknown.QueryInterface(ole.IID_IDispatch)
result, _ := oleutil.CallMethod(shell, "CreateShortcut", lnkPath)
shObj := result.ToIDispatch()
target, _ = oleutil.GetProperty(shObj, "TargetPath").ToString()
```

### ShellExecuteW（无黑框启动）

```go
// 直接调用 Win32 API，不经过 cmd.exe
shellExec.Call(0, openPtr, targetPtr, argsPtr, workDirPtr, swShownormal)
```

### 自动分类逻辑

按名称和目标路径中的关键词匹配，匹配优先级：
1. 浏览器 (chrome/firefox/edge…)
2. 开发工具 (code/visual studio/git/docker…)
3. 办公 (word/excel/wps/pdf…)
4. 影音音乐 (player/vlc/spotify…)
5. 游戏 (steam/game…)
6. 系统工具 (control/task manager…)
7. 网络通讯 (wechat/qq/dingtalk…)
8. 设计创作 (photoshop/figma/blender…)
9. 学习 (dictionary/anki…)
10. 其他（兜底）

---

## 🗺️ 扩展指南

### 添加新功能的一般步骤

1. **Go 后端** — 在 `app.go` 添加新的公开方法（首字母大写）
2. **重启 dev 模式** — Wails 自动重新生成 binding，前端可直接调用
3. **Vue 前端** — 通过 `window.go.main.App.新方法()` 调用
4. **数据持久化** — 需要在 `storage/store.go` 添加对应的读写函数

### 项目扩展方向

- **拖拽添加** — 完善 `DropZone.vue`，处理 drop 事件传入路径，调用 `AddShortcutManually`
- **后台监控** — 用 `fsnotify` 监听桌面目录变化，自动触发刷新
- **批量操作** — 添加多选模式，批量删除/导出/改分类
- **开机自启** — 添加到 Windows 注册表启动项
- **搜索增强** — 支持拼音搜索/模糊匹配

---

## 📄 内置分类常量 (model/shortcut.go)

```go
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
```

---

## 🧪 构建检查清单

```bash
go build ./...                    # 验证 Go 编译
cd frontend && npx vite build     # 验证前端编译
export PATH="$PATH:$HOME/go/bin"
wails build                       # 完整打包
```

---

## 📂 数据存储位置

```
%APPDATA%/GoLnk/
├── shortcuts.json       # 快捷方式缓存
├── config.json          # 用户配置（自定义分类）
└── icon_cache.json      # 程序图标缓存 (base64 PNG)
```
