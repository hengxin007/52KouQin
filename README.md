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

- **Kano 极简桌面美学 × 原生 Direct3D 11 GPU UI（零 WebView2）**：
  - 基于 [MyGo](https://github.com/egoist/mygo) 纯 Go 原生 GPU 渲染引擎（`CGO_ENABLED=0`），不依赖浏览器内核。
  - 五段式桌面架构：`#f3f3f5` / `#131315` 外壳 + `44px` 自定义无边框标题栏（居中 `Ctrl+K` 命令胶囊）+ `58px` 左侧导航栏（`3×18px` 垂直激活指示条）+ 左上角 `12px` 圆角浮起工作区画布 + 底部常驻极简播控坞。
  - Multi-DPI 1K / 2K / 4K 清晰度规范：内嵌 `PerMonitorV2` DPI 感知清单 + 统一字号阶梯（底线不低于 `12.5`），并在设置中提供 `90% / 100% / 110% / 125%` 界面缩放。
  - 精致排版体系：`Noto Serif SC` 衬线主标题 + `Noto Sans SC` 正文 + `Cascadia Mono` 等宽节拍/时长/热键，搭配 `cubic-bezier(0.16, 1, 0.3, 1)` expo-out 动效，支持浅/深色与 5 组低饱和强调色。
- **三角洲口琴精准映射与防吞键时序引擎**：
  - 音阶键位：`1–7 / ^1` → `Z X C V B N M ,`（`VkKeyScanExW` + `MapVirtualKeyExW` 硬件扫描码发键）
  - 鼠标变调键：`左键` 降八度 · `中键` 升半音 · `右键` 升八度
  - **游戏级防吞键时序**：鼠标修饰键提前稳定（左/右键 `12ms`、中键 `8ms`）→ 按下音阶键（最小保持 `35ms`）→ 同键连击自动留出 `30ms` 间隔；连续同方向高音/半音在 `≤ 0.50s` 间隙内智能保持右键/中键（左键严格单音即松，避免误操作）；每次 `SendInput` 校验返回值，被拦截立即安全停键并提示。
  - **强制管理员清单**：内置 `requireAdministrator` 应用清单，确保在高权限游戏窗口下稳定发键。
- **智能 MIDI 解析与多轨工作台**：
  - 支持直接导入 `.mid` / `.midi`、简谱 `.txt` 与 `.json` 曲库，**支持全局拖拽文件到窗口任意位置直接导入**。
  - **智能调性寻优**：自动枚举 12 个大调主音，挑选折八度与半音最少的最顺手调性；并支持演奏区一键「推荐移调」（`-6` 到 `+6` 半音）。
  - **智能主旋律选轨 + 手动挑轨**：自动识别 MIDI 音轨名称（`melody / lead / vocal / solo / 主旋律 / 人声`）并过滤鼓轨；多轨 MIDI 可在「导入工作台」预览音域与音符数后手动指定音轨导入。
  - **多段变速与三连音支持**：完整解析多条 `set_tempo` 变速事件做分段秒数积分，精确还原三连音（`:1/3`、`:2/3`），超长曲目截断时明确提示。
- **原声大钢琴试听与副歌断点定位**：
  - 调用 Windows 原生 GM 音源（`winmm.dll` Acoustic Grand Piano + 音乐厅混响），**双击曲目行即可试听/停止**，试听进度实时同步到底部进度条。
  - **点击底部进度条任意位置可预设播放断点**（显示琥珀色定位刻度），切回游戏按 `F2` 直接从副歌段落开吹。
  - 曲目行右键菜单支持「钢琴试听 / 推荐最顺手移调 / 重命名曲目 / 复制简谱 / 在资源管理器中显示 / 删除曲目」，并自动记忆上次选中的曲目。
- **多重安全演奏守卫与纯便携绿色架构**：
  - 默认 `0.75×` 舒适倍速（`0.50× – 2.00×`）、3 秒可中断倒计时、前台窗口锁定守卫、系统修饰键防误触检测、非独占 `GetAsyncKeyState` 全局热键（无低级钩子、无游戏浮窗绘制）。
  - 独立「环境诊断」视图，一键运行 `SendInput → GetAsyncKeyState` 环回自检。
  - 所有配置与曲库原子化保存在程序同级 `data\` 目录（含 `.bak` 备份与坏文件自动隔离），拷贝即走，不写注册表。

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

## 🔗 更多资源

- **曲谱素材**：[MidiShow 曲谱站](https://www.midishow.com/)
- **开源仓库**：[github.com/hengxin007/52KouQing](https://github.com/hengxin007/52KouQing)

## 📄 开源协议

本项目基于 [MIT License](LICENSE) 开源。
