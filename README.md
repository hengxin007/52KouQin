<div align="center">

# 🎵 52KouQing · 三角洲口琴播放器

**极简、极致轻量的原生 C++20 Win32 + Direct2D《三角洲行动》口琴自动演奏器**

[![Platform](https://img.shields.io/badge/Platform-Windows%2010%2F11%20x64-0078D6?style=flat-square&logo=windows)](https://github.com/hengxin007/52KouQing)
[![Language](https://img.shields.io/badge/C%2B%2B-20%20Native%20Win32-00599C?style=flat-square&logo=cplusplus)](https://github.com/hengxin007/52KouQing)
[![UI](https://img.shields.io/badge/UI-Direct2D%20%2F%20DirectWrite-1A73E8?style=flat-square)](https://github.com/hengxin007/52KouQing)
[![Size](https://img.shields.io/badge/Portable%20EXE-~606%20KB-10B981?style=flat-square)](https://github.com/hengxin007/52KouQing)
[![License](https://img.shields.io/badge/License-MIT-6366F1?style=flat-square)](LICENSE)

*零 WebView2 · 零第三方框架 · 无置顶浮窗绘制 · 单文件便携免安装*

</div>

---

## ✨ 界面预览

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshot-main.png" alt="52KouQing 浅色主界面" width="100%" /><br/>
      <sub><b>默认浅色 Fluent 界面</b>（左侧演奏设置 · 右侧宽敞曲库 · 底部统一播放条）</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshot-dark.png" alt="52KouQing 深色主界面" width="100%" /><br/>
      <sub><b>一键切换深色模式</b>（夜间切屏柔和护眼）</sub>
    </td>
  </tr>
</table>

<p align="center">
  <img src="docs/screenshot-resources.png" alt="设置与更多资源" width="52%" /><br/>
  <sub><b>设置弹窗</b>：热键与常规 · 环境诊断与环回自检 · 更多资源（直达 MidiShow 与 GitHub）</sub>
</p>

---

## 🚀 核心特点

| 特性 | 说明 |
|---|---|
| **极致轻量原生 UI** | 纯 C++20 + Win32 + Direct2D / DirectWrite 自绘，静态链接 CRT，主程序仅 **~606 KB**，无 WebView / Electron / Qt 负担 |
| **无浮窗纯净运行** | 仅一个标准桌面主窗口，不创建任何游戏层置顶/透明覆盖窗口；仅通过标准 Windows `SendInput` 发键，不注入进程、不读写游戏内存 |
| **支持 MIDI 与简谱** | 内置零依赖 Standard MIDI (`.mid` / `.midi`) 主旋律解析器，搭配 [MidiShow](https://www.midishow.com/) 下载即弹；同时支持 `.txt` / `.json` 与剪贴板粘贴简谱 |
| **默认 0.75× 顺手倍速** | 支持 `0.50× – 2.00×` 自由调速、移调、允许半音、单曲循环与大钢琴音色试听（Windows 原生 GM 钢琴音源，与 MidiShow 同款听感） |
| **多重安全守卫** | 前台窗口锁定（切窗即停并松键）、暂停立即松键 + 断点续播、UIPI 管理员权限检测、0.25s 迟滞保护、桌面修饰键保护 |
| **便携免安装** | 全部配置与曲库落在程序同级 `data\` 目录，采用原子写入 + `.bak` 自动备份 + 损坏隔离机制 |

---

## 📦 便携版目录结构

仅发布绿色便携版，解压后双击 `52KouQing.exe` 即可使用，不写注册表、不污染系统目录：

```text
52KouQing\
├─ 52KouQing.exe          # 主程序（单文件 x64 静态链接）
└─ data\
   ├─ settings.json       # 主题 / 倍速 / 热键 / 倒计时 / 可选窗口关键字
   ├─ library.json        # 曲库缓存（自动生成 .bak 备份）
   └─ songs\              # 把 .mid / .txt / .json 曲谱丢进来，点「刷新」即可载入
```

---

## 🎹 键位映射与快捷键

### 《三角洲行动》口琴输入映射

| 游戏内操作 | 模拟输入 |
|---|---|
| 8 个音阶孔（`1 2 3 4 5 6 7 ^1`） | 键盘 `Z X C V B N M ,`（物理扫描码 `0x2C – 0x33`） |
| 降八度（低音 `_1 – _7`） | 按住 **鼠标左键** |
| 升半音（`#1` 等半音） | 按住 **鼠标中键** |
| 升八度（高音 `^2 – ^7`） | 按住 **鼠标右键** |

### 全局控制热键（可在「设置 → 热键与常规」中自定义）

| 默认热键 | 功能 |
|---|---|
| `F1` | **开始 / 暂停**（首次按倒计时 3 秒后演奏；演奏中按下立刻松键暂停） |
| `F2` | **断点继续**（从上次暂停或急停的位置倒计时后接续演奏） |
| `F10` | **紧急停止**（倒计时与演奏全程有效，立即停止并彻底释放所有按键） |

> 💡 **提示**：若游戏以**管理员身份**运行，Windows UIPI 会拦截普通权限进程的模拟输入——右键 `52KouQing.exe` 选择「以管理员身份运行」即可（可在「设置 → 环境诊断」中一键查看权限状态并运行 `SendInput` 环回自检）。

---

## 🎼 简谱语法速查

```text
// 曲名 · 110 BPM
1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2
_5 _6 _7 1 | 2 3 4 #4 | 5 6 7 ^1 | ^2:1/2 ^1:1.5 0
```

- `1–7`：中音音阶，`0`：休止符
- `^` / `_`：升 / 降八度（`^1` 直接映射到第 8 孔 `,` 键）
- `#` / `b`：升 / 降半音
- `:时值`：拍数，支持整数、小数与分数（如 `:2`、`:1.5`、`:1/2`），省略默认 1 拍
- `//`：行注释（首行注释支持自动提取曲名与 BPM），`|`：小节线（视作空白）

---

## 🛠️ 从源码编译

需要 **Windows 10/11 x64** 与 **Visual Studio 2022 Build Tools**（含 MSVC C++ 工具集与 Windows 10/11 SDK）：

```bat
git clone https://github.com/hengxin007/52KouQing.git
cd 52KouQing
build.bat
```

`build.bat` 会自动完成：
1. 编译并运行 36 项 C++ 核心单元测试（`tests/test_core.cpp`）
2. 编译 Win32 图标与 DPI 清单资源（`assets/app.rc`）
3. 静态链接编译便携版主程序至 `dist\52KouQing\52KouQing.exe`

---

## ⚠️ 免责声明

本项目仅供个人技术学习与离线娱乐使用。自动化键鼠输入可能违反游戏用户协议，请自行评估并承担账号风险，**切勿在竞技对局中使用**。

---

## 📄 开源协议

基于 [MIT License](LICENSE) 开源。
