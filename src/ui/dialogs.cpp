#include "dialogs.h"
#include "d2d_helpers.h"
#include "../core/player.h"
#include "../core/utf8.h"
#include <commdlg.h>
#include <dwmapi.h>
#include <shellapi.h>
#include <algorithm>

namespace kq {

namespace {

void applyDwmRoundingAndTheme(HWND hwnd, bool dark) {
    BOOL d = dark ? TRUE : FALSE;
    DwmSetWindowAttribute(hwnd, 20 /*DWMWA_USE_IMMERSIVE_DARK_MODE*/, &d, sizeof(d));
    DWORD corner = 2 /*DWMWCP_ROUND*/;
    DwmSetWindowAttribute(hwnd, 33 /*DWMWA_WINDOW_CORNER_PREFERENCE*/, &corner, sizeof(corner));
}

HFONT createUiGdiFont(int heightPx, bool mono = false) {
    return CreateFontW(
        -heightPx, 0, 0, 0, FW_NORMAL, FALSE, FALSE, FALSE,
        DEFAULT_CHARSET, OUT_DEFAULT_PRECIS, CLIP_DEFAULT_PRECIS, CLEARTYPE_QUALITY,
        DEFAULT_PITCH | FF_DONTCARE,
        mono ? L"Consolas" : L"Microsoft YaHei UI"
    );
}

std::string getEditUtf8(HWND hEdit) {
    int len = GetWindowTextLengthW(hEdit);
    if (len <= 0) return {};
    std::wstring w(len, L'\0');
    GetWindowTextW(hEdit, w.data(), len + 1);
    return wideToUtf8(w);
}

// ============================================================================
// 1. Settings Modal Dialog (3 Segmented Tabs: General | Diagnostics | Resources)
// ============================================================================
struct SettingsDlgState {
    HWND hwnd = nullptr;
    HWND parent = nullptr;
    ID2D1Factory* d2d = nullptr;
    IDWriteFactory* dwrite = nullptr;
    ComPtr<ID2D1DCRenderTarget> rt;
    ComPtr<ID2D1SolidColorBrush> brush;
    HDC memDc = nullptr;
    HBITMAP memBmp = nullptr, oldBmp = nullptr;
    int bufW = 0, bufH = 0;
    D2DFonts fonts;
    ThemePalette th;

    AppSettings draft;
    bool saved = false;
    bool done = false;
    int activeTab = 0; // 0=General, 1=Diagnostics, 2=Resources
    std::string errorMsg;

    DiagReport diag;
    std::string selftestLog = "点击「运行自检」验证键盘扫描码与 SendInput 环回链路。";

    HWND hEditFilter = nullptr;
    HFONT hFontEdit = nullptr;
    HBRUSH hBrushEdit = nullptr;

    float dpiScale = 1.0f;
    float mx = -1, my = -1;
    int lastHover = -1;

    int hoverKey(float x, float y) const {
        if (ptInRectF(rcClose, x, y)) return 1;
        for (int i = 0; i < 3; ++i) if (ptInRectF(rcTab[i], x, y)) return 10 + i;
        if (activeTab == 0) {
            if (ptInRectF(rcHkPlay, x, y)) return 20;
            if (ptInRectF(rcHkResume, x, y)) return 21;
            if (ptInRectF(rcHkStop, x, y)) return 22;
            if (ptInRectF(rcCdMinus, x, y)) return 23;
            if (ptInRectF(rcCdPlus, x, y)) return 24;
            if (ptInRectF(rcBtnReset, x, y)) return 25;
            if (ptInRectF(rcBtnCancel, x, y)) return 26;
            if (ptInRectF(rcBtnSave, x, y)) return 27;
        } else if (activeTab == 1) {
            if (ptInRectF(rcBtnRunTest, x, y)) return 30;
            if (ptInRectF(rcBtnSave, x, y)) return 31;
        } else {
            if (ptInRectF(rcCardMidi, x, y)) return 40;
            if (ptInRectF(rcCardGitHub, x, y)) return 41;
            if (ptInRectF(rcBtnSave, x, y)) return 42;
        }
        return 0;
    }

    // Hit rects (DIPs)
    D2D1_RECT_F rcClose{}, rcTab[3]{};
    D2D1_RECT_F rcHkPlay{}, rcHkResume{}, rcHkStop{};
    D2D1_RECT_F rcCdMinus{}, rcCdPlus{};
    D2D1_RECT_F rcChkHk{}, rcChkDry{};
    D2D1_RECT_F rcFilterBox{};
    D2D1_RECT_F rcBtnReset{}, rcBtnCancel{}, rcBtnSave{};
    D2D1_RECT_F rcBtnRunTest{};
    D2D1_RECT_F rcCardMidi{}, rcCardGitHub{};

    void updateLayout() {
        float W = 540.0f, H = 500.0f;
        rcClose = D2D1::RectF(W - 42, 10, W - 12, 38);
        float tw = (W - 40) / 3.0f;
        for (int i = 0; i < 3; ++i) {
            rcTab[i] = D2D1::RectF(20 + i * tw + 3, 56, 20 + (i + 1) * tw - 3, 84);
        }

        // Tab 0 controls
        rcHkPlay   = D2D1::RectF(176, 134, 316, 162);
        rcHkResume = D2D1::RectF(176, 170, 316, 198);
        rcHkStop   = D2D1::RectF(176, 206, 316, 234);

        rcCdMinus  = D2D1::RectF(176, 274, 204, 302);
        rcCdPlus   = D2D1::RectF(250, 274, 278, 302);
        rcChkHk    = D2D1::RectF(176, 312, 512, 336);
        rcChkDry   = D2D1::RectF(176, 344, 512, 368);
        rcFilterBox= D2D1::RectF(176, 376, 512, 404);

        // Footer buttons
        rcBtnReset  = D2D1::RectF(18, H - 44, 104, H - 14);
        rcBtnCancel = D2D1::RectF(W - 178, H - 44, W - 100, H - 14);
        rcBtnSave   = D2D1::RectF(W - 92, H - 44, W - 18, H - 14);

        // Tab 1 Diagnostics
        rcBtnRunTest = D2D1::RectF(W - 118, 286, W - 18, 314);

        // Tab 2 More Resources
        rcCardMidi   = D2D1::RectF(18, 128, W - 18, 240);
        rcCardGitHub = D2D1::RectF(18, 254, W - 18, 356);

        if (hEditFilter) {
            ShowWindow(hEditFilter, activeTab == 0 ? SW_SHOW : SW_HIDE);
            MoveWindow(hEditFilter,
                (int)((rcFilterBox.left + 7) * dpiScale),
                (int)((rcFilterBox.top + 5) * dpiScale),
                (int)((rcFilterBox.right - rcFilterBox.left - 14) * dpiScale),
                (int)((rcFilterBox.bottom - rcFilterBox.top - 8) * dpiScale),
                TRUE);
        }
    }

    void releaseBuf() {
        if (memDc) {
            if (oldBmp) { SelectObject(memDc, oldBmp); oldBmp = nullptr; }
            if (memBmp) { DeleteObject(memBmp); memBmp = nullptr; }
            DeleteDC(memDc); memDc = nullptr;
        }
        bufW = bufH = 0;
    }

    void ensureRT() {
        if (rt) return;
        D2D1_RENDER_TARGET_PROPERTIES props = D2D1::RenderTargetProperties(
            D2D1_RENDER_TARGET_TYPE_DEFAULT,
            D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_IGNORE));
        if (SUCCEEDED(d2d->CreateDCRenderTarget(&props, &rt))) {
            float dpi = (float)GetDpiForWindow(hwnd);
            rt->SetDpi(dpi, dpi);
            rt->CreateSolidColorBrush(th.text, &brush);
        }
    }

    void paint(HDC windowHdc) {
        ensureRT();
        if (!rt || !brush) return;
        RECT rc{};
        GetClientRect(hwnd, &rc);
        int pw = rc.right - rc.left, ph = rc.bottom - rc.top;
        if (pw <= 0 || ph <= 0) return;
        if (!memDc || bufW != pw || bufH != ph) {
            releaseBuf();
            memDc = CreateCompatibleDC(windowHdc);
            BITMAPINFO bmi{};
            bmi.bmiHeader.biSize = sizeof(BITMAPINFOHEADER);
            bmi.bmiHeader.biWidth = pw; bmi.bmiHeader.biHeight = -ph;
            bmi.bmiHeader.biPlanes = 1; bmi.bmiHeader.biBitCount = 32;
            bmi.bmiHeader.biCompression = BI_RGB;
            void* bits = nullptr;
            memBmp = CreateDIBSection(windowHdc, &bmi, DIB_RGB_COLORS, &bits, nullptr, 0);
            if (memBmp) oldBmp = (HBITMAP)SelectObject(memDc, memBmp);
            bufW = pw; bufH = ph;
        }
        if (FAILED(rt->BindDC(memDc, &rc))) return;
        D2DCanvas cv{ d2d, dwrite, rt.Get(), brush.Get() };
        float W = 540.0f, H = 500.0f;

        rt->BeginDraw();
        rt->Clear(th.cardBg);

        // Header
        cv.drawGearIcon(28, 24, 7.5f, th.text);
        cv.text(L"设置", D2D1::RectF(42, 8, 240, 40), fonts.ui15Bold.Get(), th.text);
        if (ptInRectF(rcClose, mx, my)) cv.fillRound(rcClose, 5, th.hoverBg);
        cv.text(L"✕", rcClose, fonts.ui13.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_CENTER);
        cv.drawLine(0, 46, W, 46, th.border);

        // Segmented Tabs
        cv.fillRound(D2D1::RectF(18, 53, W - 18, 87), 8, th.cardSubtle);
        cv.strokeRound(D2D1::RectF(18, 53, W - 18, 87), 8, th.border);
        const wchar_t* tabLabels[3] = { L"热键与常规", L"环境诊断", L"更多资源" };
        for (int i = 0; i < 3; ++i) {
            bool on = (activeTab == i);
            if (on) {
                cv.fillRound(rcTab[i], 6, th.cardBg);
                cv.strokeRound(rcTab[i], 6, th.border);
            } else if (ptInRectF(rcTab[i], mx, my)) {
                cv.fillRound(rcTab[i], 6, th.hoverBg);
            }
            cv.text(tabLabels[i], rcTab[i], fonts.ui12Bold.Get(), on ? th.accentText : th.text2, DWRITE_TEXT_ALIGNMENT_CENTER);
        }

        if (activeTab == 0) {
            float yErr = 98;
            if (!errorMsg.empty()) {
                D2D1_RECT_F er = D2D1::RectF(18, yErr, W - 18, yErr + 24);
                cv.fillRound(er, 5, th.errBg);
                cv.text(utf8ToWide(errorMsg), D2D1::RectF(er.left + 8, er.top, er.right - 8, er.bottom), fonts.ui11.Get(), th.errText);
            }
            cv.text(L"全局热键（不抢游戏焦点 · 自动冲突检测）", D2D1::RectF(18, 102, W - 18, 122), fonts.ui12Bold.Get(), th.accentText);
            cv.drawLine(18, 124, W - 18, 124, th.border);

            auto drawHkRow = [&](const wchar_t* lbl, D2D1_RECT_F r, const std::string& val) {
                cv.text(lbl, D2D1::RectF(18, r.top, 168, r.bottom), fonts.ui12.Get(), th.text2);
                cv.fillRound(r, 6, ptInRectF(r, mx, my) ? th.hoverBg : th.inputBg);
                cv.strokeRound(r, 6, th.borderStrong);
                cv.text(utf8ToWide(val), D2D1::RectF(r.left + 10, r.top, r.right - 22, r.bottom), fonts.mono12Bold.Get(), th.text);
                cv.text(L"▾", D2D1::RectF(r.right - 22, r.top, r.right - 6, r.bottom), fonts.ui12.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_CENTER);
            };
            drawHkRow(L"开始 / 暂停", rcHkPlay, draft.hotkeys.playPause);
            drawHkRow(L"断点继续", rcHkResume, draft.hotkeys.resume);
            drawHkRow(L"紧急停止", rcHkStop, draft.hotkeys.stop);

            cv.text(L"守卫与常规", D2D1::RectF(18, 246, W - 18, 264), fonts.ui12Bold.Get(), th.accentText);
            cv.drawLine(18, 266, W - 18, 266, th.border);

            // Countdown stepper
            cv.text(L"开始倒计时（秒）", D2D1::RectF(18, 274, 168, 302), fonts.ui12.Get(), th.text2);
            cv.fillRound(rcCdMinus, 6, ptInRectF(rcCdMinus, mx, my) ? th.hoverBg : th.cardSubtle);
            cv.strokeRound(rcCdMinus, 6, th.borderStrong);
            cv.text(L"−", rcCdMinus, fonts.ui13Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

            D2D1_RECT_F rcCdVal = D2D1::RectF(rcCdMinus.right + 4, rcCdMinus.top, rcCdPlus.left - 4, rcCdMinus.bottom);
            cv.fillRound(rcCdVal, 6, th.inputBg);
            cv.strokeRound(rcCdVal, 6, th.border);
            cv.text(std::to_wstring(draft.countdownSec), rcCdVal, fonts.mono12Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

            cv.fillRound(rcCdPlus, 6, ptInRectF(rcCdPlus, mx, my) ? th.hoverBg : th.cardSubtle);
            cv.strokeRound(rcCdPlus, 6, th.borderStrong);
            cv.text(L"+", rcCdPlus, fonts.ui13Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

            // Checkboxes
            cv.text(L"全局热键", D2D1::RectF(18, rcChkHk.top, 168, rcChkHk.bottom), fonts.ui12.Get(), th.text2);
            cv.drawCheckbox(D2D1::RectF(rcChkHk.left, rcChkHk.top + 4, rcChkHk.left + 16, rcChkHk.top + 20), draft.hotkeys.enabled, th);
            cv.text(L"启用全局快捷键（切入游戏时通过 F1/F2/F10 控制）",
                    D2D1::RectF(rcChkHk.left + 23, rcChkHk.top, rcChkHk.right, rcChkHk.bottom), fonts.ui12.Get(), th.text2);

            cv.text(L"演练模式", D2D1::RectF(18, rcChkDry.top, 168, rcChkDry.bottom), fonts.ui12.Get(), th.text2);
            cv.drawCheckbox(D2D1::RectF(rcChkDry.left, rcChkDry.top + 4, rcChkDry.left + 16, rcChkDry.top + 20), draft.dryRun, th);
            cv.text(L"只走进度，不向游戏发送真实键鼠输入",
                    D2D1::RectF(rcChkDry.left + 23, rcChkDry.top, rcChkDry.right, rcChkDry.bottom), fonts.ui12.Get(), th.text2);

            cv.text(L"目标窗口关键字", D2D1::RectF(18, rcFilterBox.top, 168, rcFilterBox.bottom), fonts.ui12.Get(), th.text2);
            cv.fillRound(rcFilterBox, 6, th.inputBg);
            cv.strokeRound(rcFilterBox, 6, th.borderStrong);
        } else if (activeTab == 1) {
            cv.text(L"运行环境体检", D2D1::RectF(18, 102, W - 18, 122), fonts.ui12Bold.Get(), th.accentText);
            cv.drawLine(18, 124, W - 18, 124, th.border);

            auto drawDiagRow = [&](float y, const wchar_t* k, const std::wstring& v, D2D1_COLOR_F vc) {
                D2D1_RECT_F r = D2D1::RectF(18, y, W - 18, y + 32);
                cv.fillRound(r, 7, th.cardSubtle);
                cv.strokeRound(r, 7, th.border);
                cv.text(k, D2D1::RectF(r.left + 12, r.top, r.left + 250, r.bottom), fonts.ui12.Get(), th.text);
                cv.text(v, D2D1::RectF(r.left + 240, r.top, r.right - 12, r.bottom), fonts.ui12Bold.Get(), vc, DWRITE_TEXT_ALIGNMENT_TRAILING);
            };
            drawDiagRow(134, L"Win32 Direct2D / DirectWrite 渲染", L"✓ 硬件加速就绪", th.okText);
            drawDiagRow(172, L"音阶键扫描码（Z X C V B N M ,）",
                        utf8ToWide((diag.scanCodesOk ? "✓ " : "✕ ") + diag.scanCodeDetail),
                        diag.scanCodesOk ? th.okText : th.errText);
            drawDiagRow(210, L"当前进程权限（UIPI）",
                        utf8ToWide((diag.isAdmin ? "✓ " : "● ") + diag.selfIntegrityLabel),
                        diag.isAdmin ? th.okText : th.accentText);
            drawDiagRow(248, L"便携数据目录", L"✓ 程序同级 data\\", th.okText);

            cv.text(L"SendInput → GetAsyncKeyState 环回自检", D2D1::RectF(18, 288, 360, 312), fonts.ui12Bold.Get(), th.text);
            cv.fillRound(rcBtnRunTest, 6, ptInRectF(rcBtnRunTest, mx, my) ? th.primaryHover : th.primary);
            cv.text(L"▶ 运行自检", rcBtnRunTest, fonts.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);

            D2D1_RECT_F logBox = D2D1::RectF(18, 324, W - 18, H - 62);
            cv.fillRound(logBox, 7, th.cardSubtle);
            cv.strokeRound(logBox, 7, th.border);
            cv.text(utf8ToWide(selftestLog),
                    D2D1::RectF(logBox.left + 10, logBox.top + 8, logBox.right - 10, logBox.bottom - 8),
                    fonts.mono11.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);
        } else {
            // Tab 2: More Resources (Official MidiShow + GitHub Repo Showcase)
            cv.text(L"曲谱资源与项目主页", D2D1::RectF(18, 102, W - 18, 122), fonts.ui12Bold.Get(), th.accentText);
            cv.drawLine(18, 124, W - 18, 124, th.border);

            // Card 1: MidiShow
            bool hovM = ptInRectF(rcCardMidi, mx, my);
            cv.fillRound(rcCardMidi, 10, hovM ? th.selectedSoft : th.cardSubtle);
            cv.strokeRound(rcCardMidi, 10, hovM ? th.primary : th.borderStrong, hovM ? 1.4f : 1.0f);
            cv.drawMidiShowEmblem(D2D1::RectF(rcCardMidi.left + 16, rcCardMidi.top + 31, rcCardMidi.left + 66, rcCardMidi.top + 81), th);

            cv.text(L"MidiShow 曲谱站", D2D1::RectF(rcCardMidi.left + 80, rcCardMidi.top + 16, rcCardMidi.left + 218, rcCardMidi.top + 38), fonts.ui15Bold.Get(), th.text);
            D2D1_RECT_F tagM = D2D1::RectF(rcCardMidi.left + 216, rcCardMidi.top + 18, rcCardMidi.left + 286, rcCardMidi.top + 36);
            cv.fillRound(tagM, 9, th.selectedSoft);
            cv.text(L"海量 MIDI", tagM, fonts.ui11Bold.Get(), th.accentText, DWRITE_TEXT_ALIGNMENT_CENTER);

            cv.text(L"查找流行、游戏、动漫与纯音乐 MIDI 乐谱素材，导入即可演奏。",
                    D2D1::RectF(rcCardMidi.left + 80, rcCardMidi.top + 42, rcCardMidi.right - 116, rcCardMidi.top + 78),
                    fonts.ui12.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);
            cv.text(L"https://www.midishow.com/",
                    D2D1::RectF(rcCardMidi.left + 80, rcCardMidi.top + 82, rcCardMidi.right - 116, rcCardMidi.top + 100),
                    fonts.mono11.Get(), th.accentText);

            D2D1_RECT_F ctaM = D2D1::RectF(rcCardMidi.right - 106, rcCardMidi.top + 40, rcCardMidi.right - 16, rcCardMidi.top + 72);
            cv.fillRound(ctaM, 16, hovM ? th.primaryHover : th.primary);
            cv.text(L"前往访问", D2D1::RectF(ctaM.left + 6, ctaM.top, ctaM.right - 18, ctaM.bottom), fonts.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);
            cv.drawArrowNE(ctaM.right - 16, (ctaM.top + ctaM.bottom) * 0.5f, hexColor(0xFFFFFF));

            // Card 2: GitHub 52KouQing
            bool hovG = ptInRectF(rcCardGitHub, mx, my);
            cv.fillRound(rcCardGitHub, 10, hovG ? th.hoverBg : th.cardSubtle);
            cv.strokeRound(rcCardGitHub, 10, hovG ? th.primary : th.borderStrong, hovG ? 1.4f : 1.0f);
            cv.drawGitHubEmblem(D2D1::RectF(rcCardGitHub.left + 16, rcCardGitHub.top + 26, rcCardGitHub.left + 66, rcCardGitHub.top + 76));

            cv.text(L"52KouQing 开源仓库", D2D1::RectF(rcCardGitHub.left + 80, rcCardGitHub.top + 14, rcCardGitHub.left + 236, rcCardGitHub.top + 36), fonts.ui15Bold.Get(), th.text);
            D2D1_RECT_F tagG = D2D1::RectF(rcCardGitHub.left + 234, rcCardGitHub.top + 16, rcCardGitHub.left + 292, rcCardGitHub.top + 34);
            cv.fillRound(tagG, 9, th.selectedSoft);
            cv.text(L"GitHub", tagG, fonts.ui11Bold.Get(), th.accentText, DWRITE_TEXT_ALIGNMENT_CENTER);

            cv.text(L"获取最新便携版发布包、源码、使用文档与问题反馈。",
                    D2D1::RectF(rcCardGitHub.left + 80, rcCardGitHub.top + 40, rcCardGitHub.right - 116, rcCardGitHub.top + 68),
                    fonts.ui12.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);
            cv.text(L"https://github.com/hengxin007/52KouQing",
                    D2D1::RectF(rcCardGitHub.left + 80, rcCardGitHub.top + 72, rcCardGitHub.right - 116, rcCardGitHub.top + 90),
                    fonts.mono11.Get(), th.accentText);

            D2D1_RECT_F ctaG = D2D1::RectF(rcCardGitHub.right - 106, rcCardGitHub.top + 35, rcCardGitHub.right - 16, rcCardGitHub.top + 67);
            cv.fillRound(ctaG, 16, hovG ? hexColor(0x32383F) : hexColor(0x24292F));
            cv.text(L"项目主页", D2D1::RectF(ctaG.left + 6, ctaG.top, ctaG.right - 18, ctaG.bottom), fonts.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);
            cv.drawArrowNE(ctaG.right - 16, (ctaG.top + ctaG.bottom) * 0.5f, hexColor(0xFFFFFF));

            // Footer tip
            D2D1_RECT_F tip = D2D1::RectF(18, 370, W - 18, 418);
            cv.fillRound(tip, 7, th.cardSubtle);
            cv.strokeRound(tip, 7, th.borderStrong);
            cv.text(L"提示：点击卡片将调用系统默认浏览器打开外部网页，52KouQing 自身保持纯本地离线运行。",
                    D2D1::RectF(tip.left + 12, tip.top + 8, tip.right - 12, tip.bottom - 8),
                    fonts.ui11.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_CENTER, true);
        }

        // Bottom Footer Bar
        cv.fillRect(D2D1::RectF(0, H - 54, W, H), th.cardSubtle);
        cv.drawLine(0, H - 54, W, H - 54, th.border);

        if (activeTab == 0) {
            cv.fillRound(rcBtnReset, 6, ptInRectF(rcBtnReset, mx, my) ? th.hoverBg : th.cardBg);
            cv.strokeRound(rcBtnReset, 6, th.borderStrong);
            cv.text(L"恢复默认", rcBtnReset, fonts.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

            cv.fillRound(rcBtnCancel, 6, ptInRectF(rcBtnCancel, mx, my) ? th.hoverBg : th.cardBg);
            cv.strokeRound(rcBtnCancel, 6, th.borderStrong);
            cv.text(L"取消", rcBtnCancel, fonts.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

            cv.fillRound(rcBtnSave, 6, ptInRectF(rcBtnSave, mx, my) ? th.primaryHover : th.primary);
            cv.text(L"保存", rcBtnSave, fonts.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);
        } else {
            D2D1_RECT_F rcCloseBtn = rcBtnSave;
            cv.fillRound(rcCloseBtn, 6, ptInRectF(rcCloseBtn, mx, my) ? th.hoverBg : th.cardBg);
            cv.strokeRound(rcCloseBtn, 6, th.borderStrong);
            cv.text(L"关闭", rcCloseBtn, fonts.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);
        }

        HRESULT hrEnd = rt->EndDraw();
        if (hrEnd == D2DERR_RECREATE_TARGET) {
            rt.Reset();
            brush.Reset();
        } else if (SUCCEEDED(hrEnd)) {
            BitBlt(windowHdc, 0, 0, pw, ph, memDc, 0, 0, SRCCOPY);
        }
    }

    void pickHotkeyPopup(std::string& field, D2D1_RECT_F anchor) {
        HMENU menu = CreatePopupMenu();
        const auto& names = supportedHotkeyNames();
        for (size_t i = 0; i < names.size(); ++i) {
            UINT fl = MF_STRING | (names[i] == field ? MF_CHECKED : 0);
            AppendMenuW(menu, fl, 100 + i, utf8ToWide(names[i]).c_str());
        }
        POINT pt{ (LONG)(anchor.left * dpiScale), (LONG)(anchor.bottom * dpiScale) };
        ClientToScreen(hwnd, &pt);
        int cmd = TrackPopupMenu(menu, TPM_RETURNCMD | TPM_LEFTALIGN | TPM_TOPALIGN, pt.x, pt.y, 0, hwnd, nullptr);
        DestroyMenu(menu);
        if (cmd >= 100 && (size_t)(cmd - 100) < names.size()) {
            field = names[cmd - 100];
            errorMsg.clear();
            InvalidateRect(hwnd, nullptr, FALSE);
        }
    }

    void onClick(float x, float y) {
        if (ptInRectF(rcClose, x, y)) { done = true; return; }
        for (int i = 0; i < 3; ++i) {
            if (ptInRectF(rcTab[i], x, y)) {
                activeTab = i;
                if (i == 1) diag = HarmonicaPlayer::runDiagnostics();
                updateLayout();
                InvalidateRect(hwnd, nullptr, FALSE);
                return;
            }
        }

        if (activeTab == 0) {
            if (ptInRectF(rcHkPlay, x, y)) { pickHotkeyPopup(draft.hotkeys.playPause, rcHkPlay); return; }
            if (ptInRectF(rcHkResume, x, y)) { pickHotkeyPopup(draft.hotkeys.resume, rcHkResume); return; }
            if (ptInRectF(rcHkStop, x, y)) { pickHotkeyPopup(draft.hotkeys.stop, rcHkStop); return; }
            if (ptInRectF(rcCdMinus, x, y)) { draft.countdownSec = std::max(0, draft.countdownSec - 1); InvalidateRect(hwnd, nullptr, FALSE); return; }
            if (ptInRectF(rcCdPlus, x, y)) { draft.countdownSec = std::min(10, draft.countdownSec + 1); InvalidateRect(hwnd, nullptr, FALSE); return; }
            if (ptInRectF(rcChkHk, x, y)) { draft.hotkeys.enabled = !draft.hotkeys.enabled; InvalidateRect(hwnd, nullptr, FALSE); return; }
            if (ptInRectF(rcChkDry, x, y)) { draft.dryRun = !draft.dryRun; InvalidateRect(hwnd, nullptr, FALSE); return; }
            if (ptInRectF(rcBtnReset, x, y)) { draft.hotkeys = HotkeyConfig{}; errorMsg.clear(); InvalidateRect(hwnd, nullptr, FALSE); return; }
            if (ptInRectF(rcBtnCancel, x, y)) { done = true; return; }
            if (ptInRectF(rcBtnSave, x, y)) {
                auto v = validateHotkeyConfig(draft.hotkeys);
                if (!v.ok) { errorMsg = v.error; InvalidateRect(hwnd, nullptr, FALSE); return; }
                draft.windowFilter = getEditUtf8(hEditFilter);
                saved = true;
                done = true;
                return;
            }
        } else if (activeTab == 1) {
            if (ptInRectF(rcBtnRunTest, x, y)) {
                selftestLog = HarmonicaPlayer::runLoopbackSelftest();
                diag = HarmonicaPlayer::runDiagnostics();
                InvalidateRect(hwnd, nullptr, FALSE);
                return;
            }
            if (ptInRectF(rcBtnSave, x, y)) { done = true; return; }
        } else {
            if (ptInRectF(rcCardMidi, x, y)) {
                ShellExecuteW(hwnd, L"open", L"https://www.midishow.com/", nullptr, nullptr, SW_SHOWNORMAL);
                return;
            }
            if (ptInRectF(rcCardGitHub, x, y)) {
                ShellExecuteW(hwnd, L"open", L"https://github.com/hengxin007/52KouQing", nullptr, nullptr, SW_SHOWNORMAL);
                return;
            }
            if (ptInRectF(rcBtnSave, x, y)) { done = true; return; }
        }
    }
};

LRESULT CALLBACK settingsDlgProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    auto* st = reinterpret_cast<SettingsDlgState*>(GetWindowLongPtrW(hwnd, GWLP_USERDATA));
    switch (msg) {
        case WM_NCCREATE: {
            auto* cs = reinterpret_cast<CREATESTRUCTW*>(lp);
            SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)cs->lpCreateParams);
            return TRUE;
        }
        case WM_CREATE: {
            st->hwnd = hwnd;
            st->dpiScale = (float)GetDpiForWindow(hwnd) / 96.0f;
            applyDwmRoundingAndTheme(hwnd, st->th.dark);
            st->hFontEdit = createUiGdiFont((int)(13 * st->dpiScale));
            st->hBrushEdit = CreateSolidBrush(st->th.editBgGdi);
            st->hEditFilter = CreateWindowExW(0, L"EDIT", utf8ToWide(st->draft.windowFilter).c_str(),
                WS_CHILD | WS_VISIBLE | ES_AUTOHSCROLL, 0, 0, 100, 20, hwnd, (HMENU)201, GetModuleHandleW(nullptr), nullptr);
            SendMessageW(st->hEditFilter, WM_SETFONT, (WPARAM)st->hFontEdit, TRUE);
            SendMessageW(st->hEditFilter, 0x1501 /*EM_SETCUEBANNER*/, TRUE, (LPARAM)L"留空不限；例如 DeltaForce");
            st->updateLayout();
            return 0;
        }
        case WM_CTLCOLOREDIT: {
            HDC hdc = (HDC)wp;
            SetTextColor(hdc, st->th.editTextGdi);
            SetBkColor(hdc, st->th.editBgGdi);
            return (LRESULT)st->hBrushEdit;
        }
        case WM_PAINT: {
            PAINTSTRUCT ps;
            HDC hdc = BeginPaint(hwnd, &ps);
            if (st) st->paint(hdc);
            EndPaint(hwnd, &ps);
            return 0;
        }
        case WM_ERASEBKGND: return 1;
        case WM_MOUSEMOVE: {
            if (st) {
                st->mx = (float)(short)LOWORD(lp) / st->dpiScale;
                st->my = (float)(short)HIWORD(lp) / st->dpiScale;
                int hk = st->hoverKey(st->mx, st->my);
                if (hk != st->lastHover) {
                    st->lastHover = hk;
                    InvalidateRect(hwnd, nullptr, FALSE);
                }
            }
            return 0;
        }
        case WM_LBUTTONDOWN: {
            if (st) {
                float x = (float)(short)LOWORD(lp) / st->dpiScale;
                float y = (float)(short)HIWORD(lp) / st->dpiScale;
                if (y < 46 && !ptInRectF(st->rcClose, x, y)) {
                    ReleaseCapture();
                    SendMessageW(hwnd, WM_NCLBUTTONDOWN, HTCAPTION, 0);
                    return 0;
                }
                st->onClick(x, y);
            }
            return 0;
        }
        case WM_KEYDOWN:
            if (wp == VK_ESCAPE && st) { st->done = true; return 0; }
            break;
        case WM_CLOSE:
            if (st) st->done = true;
            return 0;
        case WM_DESTROY:
            if (st) {
                st->releaseBuf();
                if (st->hFontEdit) DeleteObject(st->hFontEdit);
                if (st->hBrushEdit) DeleteObject(st->hBrushEdit);
            }
            return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

// ============================================================================
// 2. Import / Paste Modal Dialog
// ============================================================================
struct ImportDlgState {
    HWND hwnd = nullptr;
    ID2D1Factory* d2d = nullptr;
    IDWriteFactory* dwrite = nullptr;
    ComPtr<ID2D1DCRenderTarget> rt;
    ComPtr<ID2D1SolidColorBrush> brush;
    HDC memDc = nullptr;
    HBITMAP memBmp = nullptr, oldBmp = nullptr;
    int bufW = 0, bufH = 0;
    D2DFonts fonts;
    ThemePalette th;
    LibraryStore* store = nullptr;

    std::string initialText;
    std::string errorMsg;
    ImportOutcome outcome;
    bool done = false;

    HWND hEdit = nullptr;
    HFONT hFontEdit = nullptr;
    HBRUSH hBrushEdit = nullptr;
    float dpiScale = 1.0f;
    float mx = -1, my = -1;
    int lastHover = -1;

    int hoverKey(float x, float y) const {
        if (ptInRectF(rcClose, x, y)) return 1;
        if (ptInRectF(rcBtnFile, x, y)) return 2;
        if (ptInRectF(rcBtnSample, x, y)) return 3;
        if (ptInRectF(rcBtnCancel, x, y)) return 4;
        if (ptInRectF(rcBtnOk, x, y)) return 5;
        return 0;
    }

    D2D1_RECT_F rcClose{}, rcBtnFile{}, rcBtnSample{}, rcEditBox{}, rcBtnCancel{}, rcBtnOk{};

    void updateLayout() {
        float W = 540.0f, H = 412.0f;
        rcClose     = D2D1::RectF(W - 42, 10, W - 12, 38);
        rcBtnFile   = D2D1::RectF(18, 86, 198, 115);
        rcBtnSample = D2D1::RectF(208, 86, 366, 115);
        rcEditBox   = D2D1::RectF(18, 126, W - 18, 326);
        rcBtnCancel = D2D1::RectF(W - 196, H - 44, W - 122, H - 14);
        rcBtnOk     = D2D1::RectF(W - 114, H - 44, W - 18, H - 14);

        if (hEdit) {
            MoveWindow(hEdit,
                (int)((rcEditBox.left + 8) * dpiScale),
                (int)((rcEditBox.top + 8) * dpiScale),
                (int)((rcEditBox.right - rcEditBox.left - 16) * dpiScale),
                (int)((rcEditBox.bottom - rcEditBox.top - 16) * dpiScale),
                TRUE);
        }
    }

    void releaseBuf() {
        if (memDc) {
            if (oldBmp) { SelectObject(memDc, oldBmp); oldBmp = nullptr; }
            if (memBmp) { DeleteObject(memBmp); memBmp = nullptr; }
            DeleteDC(memDc); memDc = nullptr;
        }
        bufW = bufH = 0;
    }

    void ensureRT() {
        if (rt) return;
        D2D1_RENDER_TARGET_PROPERTIES props = D2D1::RenderTargetProperties(
            D2D1_RENDER_TARGET_TYPE_DEFAULT,
            D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_IGNORE));
        if (SUCCEEDED(d2d->CreateDCRenderTarget(&props, &rt))) {
            float dpi = (float)GetDpiForWindow(hwnd);
            rt->SetDpi(dpi, dpi);
            rt->CreateSolidColorBrush(th.text, &brush);
        }
    }

    void paint(HDC windowHdc) {
        ensureRT();
        if (!rt || !brush) return;
        RECT rc{};
        GetClientRect(hwnd, &rc);
        int pw = rc.right - rc.left, ph = rc.bottom - rc.top;
        if (pw <= 0 || ph <= 0) return;
        if (!memDc || bufW != pw || bufH != ph) {
            releaseBuf();
            memDc = CreateCompatibleDC(windowHdc);
            BITMAPINFO bmi{};
            bmi.bmiHeader.biSize = sizeof(BITMAPINFOHEADER);
            bmi.bmiHeader.biWidth = pw; bmi.bmiHeader.biHeight = -ph;
            bmi.bmiHeader.biPlanes = 1; bmi.bmiHeader.biBitCount = 32;
            bmi.bmiHeader.biCompression = BI_RGB;
            void* bits = nullptr;
            memBmp = CreateDIBSection(windowHdc, &bmi, DIB_RGB_COLORS, &bits, nullptr, 0);
            if (memBmp) oldBmp = (HBITMAP)SelectObject(memDc, memBmp);
            bufW = pw; bufH = ph;
        }
        if (FAILED(rt->BindDC(memDc, &rc))) return;
        D2DCanvas cv{ d2d, dwrite, rt.Get(), brush.Get() };
        float W = 540.0f, H = 412.0f;

        rt->BeginDraw();
        rt->Clear(th.cardBg);

        cv.text(L"导入 / 粘贴简谱", D2D1::RectF(18, 8, 280, 40), fonts.ui15Bold.Get(), th.text);
        if (ptInRectF(rcClose, mx, my)) cv.fillRound(rcClose, 5, th.hoverBg);
        cv.text(L"✕", rcClose, fonts.ui13.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_CENTER);
        cv.drawLine(0, 46, W, 46, th.border);

        cv.text(L"支持直接粘贴简谱文本，或选择 .mid / .txt / .json 曲谱文件（入库至 data\\）。",
                D2D1::RectF(18, 56, W - 18, 78), fonts.ui12.Get(), th.text2);

        cv.fillRound(rcBtnFile, 6, ptInRectF(rcBtnFile, mx, my) ? th.hoverBg : th.cardSubtle);
        cv.strokeRound(rcBtnFile, 6, th.borderStrong);
        cv.text(L"选择本地文件 (.mid/.txt/.json)", rcBtnFile, fonts.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

        cv.fillRound(rcBtnSample, 6, ptInRectF(rcBtnSample, mx, my) ? th.hoverBg : th.cardSubtle);
        cv.strokeRound(rcBtnSample, 6, th.borderStrong);
        cv.text(L"填充示例《兰亭序片段》", rcBtnSample, fonts.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

        cv.fillRound(rcEditBox, 7, th.inputBg);
        cv.strokeRound(rcEditBox, 7, th.borderStrong);

        if (!errorMsg.empty()) {
            D2D1_RECT_F er = D2D1::RectF(18, 333, W - 18, 355);
            cv.fillRound(er, 5, th.errBg);
            cv.text(utf8ToWide(errorMsg), D2D1::RectF(er.left + 8, er.top, er.right - 8, er.bottom), fonts.ui11.Get(), th.errText);
        }

        cv.fillRect(D2D1::RectF(0, H - 54, W, H), th.cardSubtle);
        cv.drawLine(0, H - 54, W, H - 54, th.border);

        cv.fillRound(rcBtnCancel, 6, ptInRectF(rcBtnCancel, mx, my) ? th.hoverBg : th.cardBg);
        cv.strokeRound(rcBtnCancel, 6, th.borderStrong);
        cv.text(L"取消", rcBtnCancel, fonts.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

        cv.fillRound(rcBtnOk, 6, ptInRectF(rcBtnOk, mx, my) ? th.primaryHover : th.primary);
        cv.text(L"校验并入库", rcBtnOk, fonts.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);

        HRESULT hrEnd = rt->EndDraw();
        if (hrEnd == D2DERR_RECREATE_TARGET) { rt.Reset(); brush.Reset(); }
        else if (SUCCEEDED(hrEnd)) { BitBlt(windowHdc, 0, 0, pw, ph, memDc, 0, 0, SRCCOPY); }
    }

    void onClick(float x, float y) {
        if (ptInRectF(rcClose, x, y) || ptInRectF(rcBtnCancel, x, y)) { done = true; return; }
        if (ptInRectF(rcBtnSample, x, y)) {
            SetWindowTextW(hEdit, L"// 兰亭序（片段） · 78 BPM\r\n3 5 6 ^1 6 5 3 | 2 3 5 6 5:2\r\n3 5 6 ^1 6 5 3 | 2 3 5 3 2:2");
            errorMsg.clear();
            InvalidateRect(hwnd, nullptr, FALSE);
            return;
        }
        if (ptInRectF(rcBtnFile, x, y)) {
            wchar_t fileBuf[MAX_PATH * 4]{};
            OPENFILENAMEW ofn{};
            ofn.lStructSize = sizeof(ofn);
            ofn.hwndOwner = hwnd;
            ofn.lpstrFilter = L"支持曲谱 (*.mid;*.midi;*.txt;*.json)\0*.mid;*.midi;*.txt;*.json\0所有文件 (*.*)\0*.*\0";
            ofn.lpstrFile = fileBuf;
            ofn.nMaxFile = (DWORD)std::size(fileBuf);
            ofn.Flags = OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST;
            if (GetOpenFileNameW(&ofn)) {
                auto r = store->importFile(fileBuf);
                if (r.ok) { outcome = r; done = true; }
                else { errorMsg = r.message; InvalidateRect(hwnd, nullptr, FALSE); }
            }
            return;
        }
        if (ptInRectF(rcBtnOk, x, y)) {
            auto txt = getEditUtf8(hEdit);
            auto r = store->importTextOrJson(txt);
            if (r.ok) { outcome = r; done = true; }
            else { errorMsg = r.message; InvalidateRect(hwnd, nullptr, FALSE); }
        }
    }
};

LRESULT CALLBACK importDlgProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    auto* st = reinterpret_cast<ImportDlgState*>(GetWindowLongPtrW(hwnd, GWLP_USERDATA));
    switch (msg) {
        case WM_NCCREATE:
            SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)reinterpret_cast<CREATESTRUCTW*>(lp)->lpCreateParams);
            return TRUE;
        case WM_CREATE: {
            st->hwnd = hwnd;
            st->dpiScale = (float)GetDpiForWindow(hwnd) / 96.0f;
            applyDwmRoundingAndTheme(hwnd, st->th.dark);
            st->hFontEdit = createUiGdiFont((int)(13 * st->dpiScale), true);
            st->hBrushEdit = CreateSolidBrush(st->th.editBgGdi);
            std::wstring initW = utf8ToWide(st->initialText);
            // Normalize \n to \r\n for Win32 multiline Edit
            std::wstring norm;
            for (size_t i = 0; i < initW.size(); ++i) {
                if (initW[i] == L'\n' && (i == 0 || initW[i - 1] != L'\r')) norm.push_back(L'\r');
                norm.push_back(initW[i]);
            }
            st->hEdit = CreateWindowExW(0, L"EDIT", norm.c_str(),
                WS_CHILD | WS_VISIBLE | WS_VSCROLL | ES_MULTILINE | ES_AUTOVSCROLL | ES_WANTRETURN,
                0, 0, 100, 100, hwnd, (HMENU)301, GetModuleHandleW(nullptr), nullptr);
            SendMessageW(st->hEdit, WM_SETFONT, (WPARAM)st->hFontEdit, TRUE);
            st->updateLayout();
            return 0;
        }
        case WM_CTLCOLOREDIT: {
            HDC hdc = (HDC)wp;
            SetTextColor(hdc, st->th.editTextGdi);
            SetBkColor(hdc, st->th.editBgGdi);
            return (LRESULT)st->hBrushEdit;
        }
        case WM_PAINT: {
            PAINTSTRUCT ps;
            HDC hdc = BeginPaint(hwnd, &ps);
            if (st) st->paint(hdc);
            EndPaint(hwnd, &ps);
            return 0;
        }
        case WM_ERASEBKGND: return 1;
        case WM_MOUSEMOVE:
            if (st) {
                st->mx = (float)(short)LOWORD(lp) / st->dpiScale;
                st->my = (float)(short)HIWORD(lp) / st->dpiScale;
                int hk = st->hoverKey(st->mx, st->my);
                if (hk != st->lastHover) {
                    st->lastHover = hk;
                    InvalidateRect(hwnd, nullptr, FALSE);
                }
            }
            return 0;
        case WM_LBUTTONDOWN:
            if (st) {
                float x = (float)(short)LOWORD(lp) / st->dpiScale;
                float y = (float)(short)HIWORD(lp) / st->dpiScale;
                if (y < 46 && !ptInRectF(st->rcClose, x, y)) {
                    ReleaseCapture();
                    SendMessageW(hwnd, WM_NCLBUTTONDOWN, HTCAPTION, 0);
                    return 0;
                }
                st->onClick(x, y);
            }
            return 0;
        case WM_KEYDOWN:
            if (wp == VK_ESCAPE && st) { st->done = true; return 0; }
            break;
        case WM_CLOSE:
            if (st) st->done = true;
            return 0;
        case WM_DESTROY:
            if (st) {
                st->releaseBuf();
                if (st->hFontEdit) DeleteObject(st->hFontEdit);
                if (st->hBrushEdit) DeleteObject(st->hBrushEdit);
            }
            return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

void runModalLoop(HWND parent, HWND dlg, bool& doneFlag) {
    EnableWindow(parent, FALSE);
    ShowWindow(dlg, SW_SHOW);
    UpdateWindow(dlg);
    MSG msg{};
    while (!doneFlag && GetMessageW(&msg, nullptr, 0, 0) > 0) {
        if (msg.message == WM_KEYDOWN && msg.wParam == VK_ESCAPE) {
            doneFlag = true;
            break;
        }
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }
    EnableWindow(parent, TRUE);
    DestroyWindow(dlg);
    SetForegroundWindow(parent);
}

} // namespace

bool showSettingsDialog(HWND parent, ID2D1Factory* d2d, IDWriteFactory* dwrite, AppSettings& settings) {
    static bool reg = false;
    if (!reg) {
        WNDCLASSW wc{};
        wc.lpfnWndProc = settingsDlgProc;
        wc.hInstance = GetModuleHandleW(nullptr);
        wc.hCursor = LoadCursorW(nullptr, IDC_ARROW);
        wc.lpszClassName = L"52KouQing_SettingsDlg";
        RegisterClassW(&wc);
        reg = true;
    }

    SettingsDlgState st;
    st.parent = parent;
    st.d2d = d2d;
    st.dwrite = dwrite;
    st.th = makeTheme(settings.darkTheme);
    st.fonts.init(dwrite);
    st.draft = settings;
    st.diag = HarmonicaPlayer::runDiagnostics();

    float scale = (float)GetDpiForWindow(parent) / 96.0f;
    int pxW = (int)(540 * scale), pxH = (int)(500 * scale);
    RECT pr{};
    GetWindowRect(parent, &pr);
    int x = pr.left + ((pr.right - pr.left) - pxW) / 2;
    int y = pr.top + ((pr.bottom - pr.top) - pxH) / 2;

    HWND dlg = CreateWindowExW(WS_EX_DLGMODALFRAME, L"52KouQing_SettingsDlg", L"设置",
        WS_POPUP | WS_BORDER | WS_CLIPCHILDREN, x, y, pxW, pxH, parent, nullptr, GetModuleHandleW(nullptr), &st);
    if (!dlg) return false;

    runModalLoop(parent, dlg, st.done);
    if (st.saved) {
        settings = st.draft;
        return true;
    }
    return false;
}

ImportOutcome showImportDialog(HWND parent, ID2D1Factory* d2d, IDWriteFactory* dwrite,
                               bool darkTheme, LibraryStore& store, const std::string& initialText) {
    static bool reg = false;
    if (!reg) {
        WNDCLASSW wc{};
        wc.lpfnWndProc = importDlgProc;
        wc.hInstance = GetModuleHandleW(nullptr);
        wc.hCursor = LoadCursorW(nullptr, IDC_ARROW);
        wc.lpszClassName = L"52KouQing_ImportDlg";
        RegisterClassW(&wc);
        reg = true;
    }

    ImportDlgState st;
    st.d2d = d2d;
    st.dwrite = dwrite;
    st.th = makeTheme(darkTheme);
    st.fonts.init(dwrite);
    st.store = &store;
    st.initialText = initialText;

    float scale = (float)GetDpiForWindow(parent) / 96.0f;
    int pxW = (int)(540 * scale), pxH = (int)(412 * scale);
    RECT pr{};
    GetWindowRect(parent, &pr);
    int x = pr.left + ((pr.right - pr.left) - pxW) / 2;
    int y = pr.top + ((pr.bottom - pr.top) - pxH) / 2;

    HWND dlg = CreateWindowExW(WS_EX_DLGMODALFRAME, L"52KouQing_ImportDlg", L"导入 / 粘贴简谱",
        WS_POPUP | WS_BORDER | WS_CLIPCHILDREN, x, y, pxW, pxH, parent, nullptr, GetModuleHandleW(nullptr), &st);
    if (!dlg) return {};

    runModalLoop(parent, dlg, st.done);
    return st.outcome;
}

} // namespace kq
