<div align="center">

<img src="assets/52KouQing.ico" width="76" height="76" alt="52KouQing Logo" />

# 52KouQing · 三角洲口琴播放器

**极简原生 GPU 渲染的《三角洲行动》自动口琴演奏器（Kano 极简桌面美学 · 零 WebView2 · 纯便携绿色版）**

[![Platform](https://img.shields.io/badge/Platform-Windows%20x64-242426?style=flat-square&logo=windows)](https://github.com/hengxin007/52KouQing)
[![Go](https://img.shields.io/badge/Go-1.27%2B%20(CGO%3D0)-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![UI](https://img.shields.io/badge/UI-MyGo%20Native%20D3D11-5865f2?style=flat-square)](https://github.com/egoist/mygo)
[![License](https://img.shields.io/badge/License-MIT-18794e?style=flat-square)](LICENSE)

> ⚠️ **风险提示**：自动按键和鼠标输入可能违反游戏规则并导致封禁。请自行承担风险，切勿在对局中使用。本工具仅通过标准 Windows `SendInput` 发键，不上传内容，也不读写游戏内存。

</div>

---

## ✨ 界面预览

### 极简中性 Zinc 浅色默认界面
<p align="center">
  <img src="docs/screenshot-light.png" alt="52KouQing Light Mode" width="840" />
</p>

### 深色模式 · `Ctrl+K` 快捷命令面板 · 资源与偏好设置
<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshot-dark.png" alt="52KouQing Dark Mode" /><br/>
      <sub>深色护眼模式（Layered Zinc Dark）</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshot-palette.png" alt="52KouQing Command Palette" /><br/>
      <sub><code>Ctrl+K</code> 全局曲目检索与快捷命令面板</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshot-resources.png" alt="52KouQing Resources" /><br/>
      <sub>曲谱资源 · 集成官方 MidiShow 入口与键位速查</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshot-settings.png" alt="52KouQing Settings" /><br/>
      <sub>偏好设置 · 五组极简强调色、全局热键与守卫</sub>
    </td>
  </tr>
</table>

---

## 🚀 核心特性

- **Kano 极简桌面美学 × 原生 Direct3D 11 GPU UI（零 WebView2）**：基于 [MyGo](https://github.com/egoist/mygo) 纯 Go 原生 GPU 渲染引擎（`CGO_ENABLED=0`），不依赖浏览器内核；支持浅/深色切换、多组强调色、`Ctrl+K` 快捷搜索与 1K / 2K / 4K 界面缩放。
- **三角洲口琴精准映射与防吞键时序**：完整适配 `Z X C V B N M ,` 音阶与鼠标左/中/右变调键，内置修饰键提前稳定与连击防吞键时序，并默认以管理员权限运行确保游戏内稳定发键。
- **智能 MIDI 导入与多轨选轨**：支持 `.mid / .midi / .txt / .json`（支持直接拖拽文件到窗口导入），自动寻优最顺手调性与主旋律音轨，多轨 MIDI 可手动挑轨，同时支持一键「推荐移调」。
- **大钢琴试听与副歌断点续播**：内置 Windows 原生大钢琴试听（双击曲目行即可试听），点击底部进度条可预设断点，切回游戏按 `F2` 直接从指定段落开吹。
- **多重演奏守卫与便捷管理**：支持 `0.50× – 2.00×` 变速（默认 `0.75×`）、3 秒倒计时、切窗自动停键、非独占全局热键（`F1 / F2 / F10`）、右键曲目管理与环境自检，无浮窗绘制。
- **纯便携绿色版**：单文件 `52KouQing.exe` + 同级 `data\` 目录保存所有配置与曲库，解压即用，不写注册表。

---

## 📦 便携版目录结构

本工具仅发布便携绿色版，解压后直接双击 `52KouQing.exe` 即可运行：

```text
52KouQing\
├─ 52KouQing.exe        # 主程序（单文件独立可执行程序）
└─ data\
   ├─ settings.json     # 外观主题、演奏设置与全局热键配置
   ├─ library.json      # 我的曲库索引与简谱数据
   └─ songs\            # 曲谱目录（放入 .mid / .midi / .txt / .json 后点刷新自动导入）
```

---

## 🎹 简谱语法速查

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
| `#` / `b` | 升半音 / 降半音（按住鼠标中键，需开启「半音」） | `#4`、`b7` |
| `0` | 休止符 | `0`、`0:2` |
| `:拍数` | 音符时值（支持小数与分数，默认 `1` 拍） | `5:2`、`3:0.5`、`1:1/4` |
| `|` / `//` | 小节分隔线 / 行注释（首行自动提取曲名与 BPM） | `// 小星星 · 110 BPM` |

---

## 🛠️ 从源码编译

需要 **Go 1.27.3+**（Windows x64，纯 Go 零 CGO，无需 Visual Studio 或 GCC）：

```powershell
git clone https://github.com/hengxin007/52KouQing.git
cd 52KouQing
.\build.bat
```

---

## 🔗 更多资源与社区

- **交流社区**：[LINUX DO](https://linux.do/)（真诚、友善、团结、专业）
- **曲谱素材**：[MidiShow 曲谱站](https://www.midishow.com/)
- **开源仓库**：[github.com/hengxin007/52KouQing](https://github.com/hengxin007/52KouQing)

## 📄 开源协议

本项目基于 [MIT License](LICENSE) 开源。
