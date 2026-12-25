<div align="center">

<img src="assets/52KouQing.ico" width="76" height="76" alt="52KouQing Logo" />

# 52KouQing · 三角洲口琴播放器

**轻量、原生 GPU 渲染的《三角洲行动》自动口琴演奏工具（零 WebView2 · 纯便携绿色版）**

[![Platform](https://img.shields.io/badge/Platform-Windows%20x64-0067C0?style=flat-square&logo=windows)](https://github.com/hengxin007/52KouQing)
[![Go](https://img.shields.io/badge/Go-1.27%2B%20(CGO%3D0)-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![UI](https://img.shields.io/badge/UI-MyGo%20Native%20D3D11-2563EB?style=flat-square)](https://github.com/egoist/mygo)
[![License](https://img.shields.io/badge/License-MIT-10B981?style=flat-square)](LICENSE)

> ⚠️ **风险提示**：自动按键和鼠标输入可能违反游戏规则并导致封禁。请自行承担风险，切勿在对局中使用。本工具仅通过标准 Windows `SendInput` 发键，不上传内容，也不读写游戏内存。

</div>

---

## ✨ 界面预览

### 浅色 Fluent 默认界面
<p align="center">
  <img src="docs/screenshot-light.png" alt="52KouQing Light Mode" width="820" />
</p>

### 深色护眼模式 & 设置 / 更多资源
<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshot-dark.png" alt="52KouQing Dark Mode" /><br/>
      <sub>深色模式一键切换</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshot-resources.png" alt="52KouQing Settings & Resources" /><br/>
      <sub>设置面板 · 集成环境诊断与 MidiShow 曲谱站直达</sub>
    </td>
  </tr>
</table>

---

## 🚀 核心特性

- **纯原生 GPU 渲染（零 WebView2）**：基于 [MyGo](https://github.com/egoist/mygo) 原生 Direct3D 11 渲染引擎构建，不依赖浏览器内核，启动秒开、文字清晰、丝滑 150ms 过渡动效，彻底告别传统 Win32 控件闪烁问题。
- **三角洲口琴精准映射**：
  - 音阶键位：`1–7 / ^1` → `Z X C V B N M ,`（`VkKeyScanExW` + `MapVirtualKeyExW` 硬件扫描码发键）
  - 鼠标变调键：`左键` 降八度 · `中键` 升半音 · `右键` 升八度
  - 严格按键时序：先按鼠标修饰键 → 再按音阶键 → 保持时长 → 先松音阶键 → 逆序释放鼠标修饰键，暂停/急停瞬间零残留释放。
- **内置原声大钢琴试听引擎**：调用 Windows 原生 GM 音源（`winmm.dll` Acoustic Grand Piano + 音乐厅混响），试听手感媲美 MidiShow，支持随时打断与静音清理。
- **多格式曲库管理**：
  - 支持直接导入 `.mid` / `.midi`（内置零依赖 SMF 旋律提取器，自动跳过鼓轨并折叠和弦为高音旋律）、简谱 `.txt` 与 `.json` 曲库。
  - 将曲谱放入 `data\songs\` 目录后点击「刷新」即可自动扫描入库。
- **多重安全演奏守卫**：
  - 默认 `0.75×` 舒适倍速（`0.50× – 2.00×` 可调，支持左栏与底栏倍速胶囊实时联动）。
  - 3 秒可中断倒计时、前台窗口锁定守卫（切窗立即停键）、UIPI 管理员权限预检、系统修饰键防误触检测、0.25s 卡顿迟滞保护。
  - 非独占 `GetAsyncKeyState` 全局热键（默认 `F1` 开始/暂停、`F2` 断点续播、`F10` 急停，均可在设置中自定义且自动防冲突）。
  - 设置内置「环境诊断」面板，一键运行 `SendInput → GetAsyncKeyState` 环回自检。
- **纯便携绿色架构**：所有配置与曲库均原子化保存在程序同级 `data\` 目录（含 `.bak` 备份与损坏文件自动隔离），拷贝即走，不写注册表。

---

## 📦 便携版目录结构

本工具仅发布便携绿色版，解压后直接双击 `52KouQing.exe` 即可运行：

```text
52KouQing\
├─ 52KouQing.exe        # 主程序（单文件独立可执行程序）
└─ data\
   ├─ settings.json     # 演奏设置、主题与全局热键配置
   ├─ library.json      # 我的曲库索引与简谱数据
   └─ songs\            # 曲谱目录（放入 .mid / .midi / .txt / .json 后点「刷新」自动导入）
```

---

## 🎹 简谱语法速查

在「粘贴简谱」或 `.txt` 文件中，支持简洁直观的数字简谱语法：

```text
// 曲名 · 110 BPM
1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2
_5 _6 _7 1 | 2 3 4 #4 | 5 6 7 ^1 | ^2:1.5 ^1:0.5 0:1
```

| 记号 | 含义 | 示例 |
| :--- | :--- | :--- |
| `1` – `7` | 中音区音阶（对应 `Z X C V B N M`） | `1 3 5` |
| `^1` – `^7` | 升八度（`^1` 走 `,` 键，其余按住鼠标右键） | `^1 ^2 ^3` |
| `_1` – `_7` | 降八度（按住鼠标左键） | `_5 _6 _7` |
| `#` / `b` | 升半音 / 降半音（按住鼠标中键，需勾选「允许半音」） | `#4`、`b7` |
| `0` | 休止符 | `0`、`0:2` |
| `:拍数` | 音符时值（支持小数与分数，默认 `1` 拍） | `5:2`、`3:0.5`、`1:1/4` |
| `|` / `//` | 小节分隔线（自动忽略）/ 行注释（首行自动提取曲名与 BPM） | `// 小星星 · 110 BPM` |

---

## 🛠️ 从源码编译

需要 **Go 1.27.3+**（Windows x64，纯 Go 零 CGO，无需 Visual Studio 或 GCC）：

```powershell
# 克隆仓库
git clone https://github.com/hengxin007/52KouQing.git
cd 52KouQing

# 一键运行单元测试并编译便携版 dist\52KouQing\52KouQing.exe
.\build.bat
```

手动编译命令：

```powershell
$env:CGO_ENABLED = "0"
go test -v ./...
go build -trimpath -tags mygo_noinspector -ldflags "-s -w -H=windowsgui -X github.com/egoist/mygo.production=1" -o dist\52KouQing\52KouQing.exe .
```

---

## 🔗 更多资源

- **曲谱素材**：[MidiShow 曲谱站](https://www.midishow.com/) — 丰富的流行、游戏、动漫与纯音乐 MIDI 乐谱
- **开源仓库**：[github.com/hengxin007/52KouQing](https://github.com/hengxin007/52KouQing)

## 📄 开源协议

本项目基于 [MIT License](LICENSE) 开源。
