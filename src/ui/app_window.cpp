#include "app_window.h"
#include "dialogs.h"
#include "../core/utf8.h"
#include <dwmapi.h>
#include <shellapi.h>
#include <windowsx.h>
#include <algorithm>
#include <cmath>
#include <cstdio>

namespace kq {

namespace {
constexpr wchar_t MAIN_WND_CLASS[] = L"52KouQing_MainWindowClass";
constexpr UINT_PTR TIMER_TOAST = 1001;
constexpr UINT_PTR TIMER_ANIM  = 1002;
constexpr int ID_SEARCH_EDIT = 101;

inline D2D1_COLOR_F lerpColor(D2D1_COLOR_F a, D2D1_COLOR_F b, float t) {
    t = std::clamp(t, 0.0f, 1.0f);
    return D2D1::ColorF(
        a.r + (b.r - a.r) * t,
        a.g + (b.g - a.g) * t,
        a.b + (b.b - a.b) * t,
        a.a + (b.a - a.a) * t
    );
}
} // namespace

AppWindow::~AppWindow() {
    hotkeyPoller_.stop();
    audition_.stop();
    player_.stopAndJoin();
    releaseBackbuffer();
    if (hSearchFont_) DeleteObject(hSearchFont_);
    if (hSearchBrush_) DeleteObject(hSearchBrush_);
}

void AppWindow::releaseBackbuffer() {
    if (memDc_) {
        if (oldBmp_) { SelectObject(memDc_, oldBmp_); oldBmp_ = nullptr; }
        if (memBmp_) { DeleteObject(memBmp_); memBmp_ = nullptr; }
        DeleteDC(memDc_);
        memDc_ = nullptr;
    }
    bufW_ = bufH_ = 0;
}

void AppWindow::ensureBackbuffer(HDC refHdc, int w, int h) {
    if (w <= 0 || h <= 0) return;
    if (memDc_ && bufW_ == w && bufH_ == h) return;
    releaseBackbuffer();
    memDc_ = CreateCompatibleDC(refHdc);
    BITMAPINFO bmi{};
    bmi.bmiHeader.biSize = sizeof(BITMAPINFOHEADER);
    bmi.bmiHeader.biWidth = w;
    bmi.bmiHeader.biHeight = -h;
    bmi.bmiHeader.biPlanes = 1;
    bmi.bmiHeader.biBitCount = 32;
    bmi.bmiHeader.biCompression = BI_RGB;
    void* bits = nullptr;
    memBmp_ = CreateDIBSection(refHdc, &bmi, DIB_RGB_COLORS, &bits, nullptr, 0);
    if (memBmp_) oldBmp_ = (HBITMAP)SelectObject(memDc_, memBmp_);
    bufW_ = w;
    bufH_ = h;
}

void AppWindow::initD2D() {
    D2D1CreateFactory(D2D1_FACTORY_TYPE_SINGLE_THREADED, d2d_.GetAddressOf());
    DWriteCreateFactory(DWRITE_FACTORY_TYPE_SHARED, __uuidof(IDWriteFactory),
                        reinterpret_cast<IUnknown**>(dwrite_.GetAddressOf()));
    if (dwrite_) fonts_.init(dwrite_.Get());
}

void AppWindow::ensureRT() {
    if (rt_ || !hwnd_ || !d2d_) return;
    D2D1_RENDER_TARGET_PROPERTIES props = D2D1::RenderTargetProperties(
        D2D1_RENDER_TARGET_TYPE_DEFAULT,
        D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_IGNORE),
        0, 0, D2D1_RENDER_TARGET_USAGE_NONE, D2D1_FEATURE_LEVEL_DEFAULT);
    if (SUCCEEDED(d2d_->CreateDCRenderTarget(&props, &rt_))) {
        float dpi = (float)GetDpiForWindow(hwnd_);
        rt_->SetDpi(dpi, dpi);
        rt_->CreateSolidColorBrush(th_.text, &brush_);
    }
}

void AppWindow::updateThemeObjects() {
    th_ = makeTheme(store_.settings.darkTheme);
    if (hSearchBrush_) DeleteObject(hSearchBrush_);
    hSearchBrush_ = CreateSolidBrush(th_.searchBgGdi);
    if (hwnd_) {
        BOOL dark = th_.dark ? TRUE : FALSE;
        DwmSetWindowAttribute(hwnd_, 20 /*DWMWA_USE_IMMERSIVE_DARK_MODE*/, &dark, sizeof(dark));
        DWORD corner = 2 /*DWMWCP_ROUND*/;
        DwmSetWindowAttribute(hwnd_, 33 /*DWMWA_WINDOW_CORNER_PREFERENCE*/, &corner, sizeof(corner));
        if (hSearchEdit_) InvalidateRect(hSearchEdit_, nullptr, TRUE);
        InvalidateRect(hwnd_, nullptr, FALSE);
    }
}

bool AppWindow::create(HINSTANCE hInst, int nCmdShow) {
    initD2D();
    std::string loadWarn;
    store_.loadAll(&loadWarn);
    if (!store_.songs.empty()) selectedId_ = store_.songs.front().id;

    WNDCLASSEXW wc{};
    wc.cbSize = sizeof(wc);
    wc.style = CS_HREDRAW | CS_VREDRAW | CS_DBLCLKS;
    wc.lpfnWndProc = wndProc;
    wc.hInstance = hInst;
    wc.hCursor = LoadCursorW(nullptr, IDC_ARROW);
    wc.hIcon = LoadIconW(hInst, MAKEINTRESOURCEW(1));
    wc.hIconSm = wc.hIcon;
    wc.lpszClassName = MAIN_WND_CLASS;
    RegisterClassExW(&wc);

    // Center 960x600 DIP window on primary monitor work area
    HDC hdc = GetDC(nullptr);
    int sysDpi = GetDeviceCaps(hdc, LOGPIXELSX);
    ReleaseDC(nullptr, hdc);
    float scale = (sysDpi > 0 ? sysDpi : 96) / 96.0f;
    int pxW = (int)std::lround(960.0f * scale);
    int pxH = (int)std::lround(600.0f * scale);

    RECT wa{};
    SystemParametersInfoW(SPI_GETWORKAREA, 0, &wa, 0);
    int x = wa.left + ((wa.right - wa.left) - pxW) / 2;
    int y = wa.top + ((wa.bottom - wa.top) - pxH) / 2;

    hwnd_ = CreateWindowExW(
        0, MAIN_WND_CLASS, L"52KouQing · 三角洲口琴播放器",
        WS_POPUP | WS_THICKFRAME | WS_MINIMIZEBOX | WS_MAXIMIZEBOX | WS_SYSMENU | WS_CLIPCHILDREN,
        x, y, pxW, pxH, nullptr, nullptr, hInst, this);
    if (!hwnd_) return false;

    // Subtle DWM shadow & Win11 rounded corners without native titlebar
    MARGINS m{ 0, 0, 0, 1 };
    DwmExtendFrameIntoClientArea(hwnd_, &m);
    SetWindowPos(hwnd_, nullptr, 0, 0, 0, 0, SWP_FRAMECHANGED | SWP_NOMOVE | SWP_NOSIZE | SWP_NOZORDER);
    updateThemeObjects();
    playSnap_ = player_.snapshot();

    // Wire callbacks cleanly to UI thread via PostMessageW
    player_.setCallbacks(
        [this](const PlaySnapshot&) {
            if (hwnd_) PostMessageW(hwnd_, WM_APP_PLAY_STATE, 0, 0);
        },
        [this](bool completedNaturally) {
            if (hwnd_) PostMessageW(hwnd_, WM_APP_PLAY_FINISH, completedNaturally ? 1 : 0, 0);
        }
    );

    hotkeyPoller_.start(store_.settings.hotkeys, [this](HotkeyAction act) {
        if (hwnd_) PostMessageW(hwnd_, WM_APP_HOTKEY, static_cast<WPARAM>(act), 0);
    });

    ShowWindow(hwnd_, nCmdShow);
    UpdateWindow(hwnd_);
    if (!loadWarn.empty()) showToast(loadWarn, true, false);
    return true;
}

int AppWindow::runMessageLoop() {
    MSG msg{};
    while (GetMessageW(&msg, nullptr, 0, 0) > 0) {
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }
    return (int)msg.wParam;
}

std::vector<const Song*> AppWindow::filteredSongs() const {
    std::vector<const Song*> out;
    auto lo = [](std::string s) {
        for (char& c : s) if (c >= 'A' && c <= 'Z') c = (char)(c - 'A' + 'a');
        return s;
    };
    std::string q = lo(searchQuery_);
    for (const auto& s : store_.songs) {
        if (q.empty() || lo(s.title).find(q) != std::string::npos) {
            out.push_back(&s);
        }
    }
    return out;
}

const Song* AppWindow::selectedSong() const {
    for (const auto& s : store_.songs) {
        if (s.id == selectedId_) return &s;
    }
    return store_.songs.empty() ? nullptr : &store_.songs.front();
}

void AppWindow::showToast(const std::string& msg, bool warn, bool err) {
    toastText_ = msg;
    toastWarn_ = warn;
    toastErr_ = err;
    toastUntil_ = GetTickCount64() + 2600;
    if (hwnd_) {
        SetTimer(hwnd_, TIMER_TOAST, 2700, nullptr);
        startAnimTimer();
        InvalidateRect(hwnd_, nullptr, FALSE);
    }
}

float AppWindow::hoverAmt(int key) const {
    auto it = hoverAlpha_.find(key);
    return (it != hoverAlpha_.end()) ? it->second : 0.0f;
}

void AppWindow::startAnimTimer() {
    if (!hwnd_ || animRunning_) return;
    animRunning_ = true;
    lastAnimTick_ = GetTickCount64();
    SetTimer(hwnd_, TIMER_ANIM, 16, nullptr);
}

void AppWindow::stepAnimations() {
    ULONGLONG now = GetTickCount64();
    float dt = std::clamp((float)(now - lastAnimTick_) / 1000.0f, 0.004f, 0.05f);
    lastAnimTick_ = now;
    // Matches prototype ~150-180ms smooth ease-out CSS transition
    float kHover = 1.0f - std::exp(-dt / 0.055f);
    float kGlide = 1.0f - std::exp(-dt / 0.065f);
    bool anyActive = false;

    // 1. Hover fade transitions
    if (lastHoverKey_ > 0) {
        hoverAlpha_[lastHoverKey_]; // ensure key exists
    }
    for (auto it = hoverAlpha_.begin(); it != hoverAlpha_.end(); ) {
        float target = (it->first == lastHoverKey_) ? 1.0f : 0.0f;
        float diff = target - it->second;
        if (std::fabs(diff) < 0.008f) {
            it->second = target;
            if (target == 0.0f) { it = hoverAlpha_.erase(it); continue; }
        } else {
            it->second += diff * kHover;
            anyActive = true;
        }
        ++it;
    }

    // 2. Smooth wheel scroll glide
    float sDiff = targetScrollY_ - listScrollY_;
    if (std::fabs(sDiff) < 0.35f) {
        listScrollY_ = targetScrollY_;
    } else {
        listScrollY_ += sDiff * kGlide;
        anyActive = true;
    }

    // 3. Smooth progress bar interpolation
    float pDiff = targetProgress_ - displayProgress_;
    if (std::fabs(pDiff) < 0.001f) {
        displayProgress_ = targetProgress_;
    } else {
        displayProgress_ += pDiff * kGlide;
        anyActive = true;
    }

    // 4. Smooth toast fade & slide
    float toastTarget = (!toastText_.empty() && now < toastUntil_) ? 1.0f : 0.0f;
    float tDiff = toastTarget - toastAlpha_;
    if (std::fabs(tDiff) < 0.01f) {
        toastAlpha_ = toastTarget;
        if (toastTarget == 0.0f) toastText_.clear();
    } else {
        toastAlpha_ += tDiff * kHover;
        anyActive = true;
    }

    InvalidateRect(hwnd_, nullptr, FALSE);
    if (!anyActive) {
        KillTimer(hwnd_, TIMER_ANIM);
        animRunning_ = false;
    }
}

void AppWindow::updateLayout() {
    if (!hwnd_) return;
    RECT rc{};
    GetClientRect(hwnd_, &rc);
    dpiScale_ = (float)GetDpiForWindow(hwnd_) / 96.0f;
    winW_ = std::max(720.0f, (rc.right - rc.left) / dpiScale_);
    winH_ = std::max(460.0f, (rc.bottom - rc.top) / dpiScale_);

    // 1. Titlebar (40px)
    rcTitlebar_   = D2D1::RectF(0, 0, winW_, 40);
    rcCapClose_   = D2D1::RectF(winW_ - 42, 0, winW_, 40);
    rcCapMax_     = D2D1::RectF(winW_ - 84, 0, winW_ - 42, 40);
    rcCapMin_     = D2D1::RectF(winW_ - 126, 0, winW_ - 84, 40);
    rcBtnSettings_= D2D1::RectF(rcCapMin_.left - 66, 7, rcCapMin_.left - 6, 33);
    rcBtnTheme_   = D2D1::RectF(rcBtnSettings_.left - 64, 7, rcBtnSettings_.left - 4, 33);
    rcSearchPill_ = D2D1::RectF(rcBtnTheme_.left - 222, 6.5f, rcBtnTheme_.left - 10, 33.5f);

    if (hSearchEdit_) {
        MoveWindow(hSearchEdit_,
            (int)((rcSearchPill_.left + 28) * dpiScale_),
            (int)((rcSearchPill_.top + 5) * dpiScale_),
            (int)((rcSearchPill_.right - rcSearchPill_.left - 38) * dpiScale_),
            (int)((rcSearchPill_.bottom - rcSearchPill_.top - 8) * dpiScale_),
            TRUE);
    }

    // 2. Warning strip (28px)
    rcWarnStrip_ = D2D1::RectF(0, 40, winW_, 68);

    // 3. Split Body & Bottom Player Bar (68px)
    float bodyTop = 68.0f;
    float bodyBot = winH_ - 68.0f;
    float leftW = 292.0f;
    rcLeftPane_  = D2D1::RectF(0, bodyTop, leftW, bodyBot);
    rcRightPane_ = D2D1::RectF(leftW, bodyTop, winW_, bodyBot);
    rcPlayerBar_ = D2D1::RectF(0, bodyBot, winW_, winH_);

    // Left controls
    float lx = 16.0f, ly = bodyTop + 44.0f;
    rcDropTranspose_ = D2D1::RectF(lx + 72, ly, leftW - 16, ly + 30);
    ly += 40.0f;
    rcSpeedMinus_    = D2D1::RectF(lx + 72, ly, lx + 100, ly + 30);
    rcSpeedVal_      = D2D1::RectF(lx + 104, ly, lx + 168, ly + 30);
    rcSpeedPlus_     = D2D1::RectF(lx + 172, ly, lx + 200, ly + 30);
    ly += 40.0f;
    rcChkHalf_       = D2D1::RectF(lx, ly, lx + 92, ly + 28);
    rcChkLoop_       = D2D1::RectF(lx + 102, ly, lx + 194, ly + 28);

    // Right library toolbar
    float ry = bodyTop + 11.0f;
    float rx = winW_ - 18.0f;
    rcBtnFolder_  = D2D1::RectF(rx - 52, ry, rx, ry + 29);
    rx = rcBtnFolder_.left - 6;
    rcBtnRefresh_ = D2D1::RectF(rx - 52, ry, rx, ry + 29);
    rx = rcBtnRefresh_.left - 6;
    rcBtnPaste_   = D2D1::RectF(rx - 74, ry, rx, ry + 29);
    rx = rcBtnPaste_.left - 6;
    rcBtnImport_  = D2D1::RectF(rx - 94, ry, rx, ry + 29);

    rcTableViewport_ = D2D1::RectF(leftW, bodyTop + 82.0f, winW_, bodyBot);

    // Bottom Player Bar controls
    float py = bodyBot;
    float centerMid = winW_ * 0.5f + 12.0f;
    float playW = 152.0f, stopW = 104.0f;
    float grpW = 30 + 8 + playW + 8 + stopW + 8 + 30;
    float gx = centerMid - grpW * 0.5f;
    rcBtnPrev_ = D2D1::RectF(gx, py + 9, gx + 30, py + 39);
    rcBtnPlay_ = D2D1::RectF(rcBtnPrev_.right + 8, py + 8, rcBtnPrev_.right + 8 + playW, py + 40);
    rcBtnStop_ = D2D1::RectF(rcBtnPlay_.right + 8, py + 8, rcBtnPlay_.right + 8 + stopW, py + 40);
    rcBtnNext_ = D2D1::RectF(rcBtnStop_.right + 8, py + 9, rcBtnStop_.right + 38, py + 39);

    float progW = std::min(430.0f, winW_ - 500.0f);
    rcProgressTrack_ = D2D1::RectF(centerMid - progW * 0.5f, py + 51, centerMid + progW * 0.5f, py + 56);

    rcBtnAudition_   = D2D1::RectF(winW_ - 98, py + 18, winW_ - 18, py + 49);
    rcBtnSpeedQuick_ = D2D1::RectF(rcBtnAudition_.left - 70, py + 18, rcBtnAudition_.left - 8, py + 49);
}

void AppWindow::paint(HDC windowHdc) {
    ensureRT();
    if (!rt_ || !brush_) return;
    RECT rcClient{};
    GetClientRect(hwnd_, &rcClient);
    int pxW = rcClient.right - rcClient.left;
    int pxH = rcClient.bottom - rcClient.top;
    if (pxW <= 0 || pxH <= 0) return;

    ensureBackbuffer(windowHdc, pxW, pxH);
    if (!memDc_ || !memBmp_) return;
    if (FAILED(rt_->BindDC(memDc_, &rcClient))) return;

    D2DCanvas cv{ d2d_.Get(), dwrite_.Get(), rt_.Get(), brush_.Get() };
    const auto& th = th_;

    rt_->BeginDraw();
    rt_->Clear(th.winBg);

    // ========================================================================
    // 1. Custom Fluent Titlebar (40px)
    // ========================================================================
    cv.fillRect(rcTitlebar_, th.cardBg);
    cv.drawLine(0, 40, winW_, 40, th.border);

    cv.drawHarmonicaLogo(D2D1::RectF(14, 9, 36, 31), th);
    cv.text(L"52KouQing · 三角洲口琴播放器", D2D1::RectF(45, 0, 290, 40), fonts_.ui13Bold.Get(), th.text);

    // Right-aligned search pill
    cv.fillRound(rcSearchPill_, 13.5f, th.cardSubtle);
    cv.strokeRound(rcSearchPill_, 13.5f, th.border);
    cv.drawSearchIcon(rcSearchPill_.left + 15, (rcSearchPill_.top + rcSearchPill_.bottom) * 0.5f, th.text3);

    // Theme button
    float hTheme = hoverAmt(5);
    if (hTheme > 0.01f) cv.fillRound(rcBtnTheme_, 5, lerpColor(D2D1::ColorF(0,0,0,0), th.hoverBg, hTheme));
    cv.drawMoonOrSun(rcBtnTheme_.left + 14, (rcBtnTheme_.top + rcBtnTheme_.bottom) * 0.5f, th.dark, lerpColor(th.text2, th.text, hTheme));
    cv.text(th.dark ? L"浅色" : L"深色",
            D2D1::RectF(rcBtnTheme_.left + 25, rcBtnTheme_.top, rcBtnTheme_.right - 4, rcBtnTheme_.bottom),
            fonts_.ui12.Get(), lerpColor(th.text2, th.text, hTheme));

    // Settings button with crisp 8-tooth gear SVG
    float hSet = hoverAmt(4);
    if (hSet > 0.01f) cv.fillRound(rcBtnSettings_, 5, lerpColor(D2D1::ColorF(0,0,0,0), th.hoverBg, hSet));
    cv.drawGearIcon(rcBtnSettings_.left + 14, (rcBtnSettings_.top + rcBtnSettings_.bottom) * 0.5f, 6.2f, lerpColor(th.text2, th.text, hSet));
    cv.text(L"设置",
            D2D1::RectF(rcBtnSettings_.left + 25, rcBtnSettings_.top, rcBtnSettings_.right - 4, rcBtnSettings_.bottom),
            fonts_.ui12.Get(), lerpColor(th.text2, th.text, hSet));

    // Native-style Caption Buttons (—, □, ×)
    float hMin = hoverAmt(3), hMax = hoverAmt(2), hClose = hoverAmt(1);
    if (hMin > 0.01f) cv.fillRect(rcCapMin_, lerpColor(D2D1::ColorF(0,0,0,0), th.hoverBg, hMin));
    cv.drawLine(rcCapMin_.left + 16, 20, rcCapMin_.left + 26, 20, th.text2, 1.2f);

    if (hMax > 0.01f) cv.fillRect(rcCapMax_, lerpColor(D2D1::ColorF(0,0,0,0), th.hoverBg, hMax));
    cv.strokeRound(D2D1::RectF(rcCapMax_.left + 16.5f, 15.5f, rcCapMax_.left + 25.5f, 24.5f), 0.5f, th.text2, 1.2f);

    if (hClose > 0.01f) cv.fillRect(rcCapClose_, lerpColor(D2D1::ColorF(0,0,0,0), hexColor(0xE81123), hClose));
    D2D1_COLOR_F closeCol = lerpColor(th.text2, hexColor(0xFFFFFF), hClose);
    cv.drawLine(rcCapClose_.left + 16.5f, 15.5f, rcCapClose_.left + 25.5f, 24.5f, closeCol, 1.25f);
    cv.drawLine(rcCapClose_.left + 25.5f, 15.5f, rcCapClose_.left + 16.5f, 24.5f, closeCol, 1.25f);

    // ========================================================================
    // 2. Calm Disclaimer Strip (28px)
    // ========================================================================
    cv.fillRect(rcWarnStrip_, th.warnBg);
    cv.drawLine(0, 68, winW_, 68, th.warnBorder);
    cv.text(L"⚠ 自动按键和鼠标输入可能违反游戏规则并导致封禁。请自行承担风险，切勿在对局中使用。",
            D2D1::RectF(14, 40, winW_ - 180, 68), fonts_.ui12.Get(), th.warnText);
    if (!store_.settings.hotkeys.enabled) {
        D2D1_RECT_F gp = D2D1::RectF(winW_ - 190, 44, winW_ - 12, 64);
        cv.fillRound(gp, 10, hexColor(0x000000, 0.08f));
        cv.text(L"全局热键已暂停（可在设置开启）", gp, fonts_.ui11.Get(), th.warnText, DWRITE_TEXT_ALIGNMENT_CENTER);
    }

    // ========================================================================
    // 3. LEFT SIDEBAR: 演奏设置 (292px)
    // ========================================================================
    cv.fillRect(rcLeftPane_, th.sidebarBg);
    cv.drawLine(rcLeftPane_.right, rcLeftPane_.top, rcLeftPane_.right, rcLeftPane_.bottom, th.border);

    float lx = 16.0f;
    cv.text(L"演奏设置", D2D1::RectF(lx, rcLeftPane_.top + 12, 240, rcLeftPane_.top + 36), fonts_.ui15Bold.Get(), th.text);

    // Row 1: Transpose dropdown
    float hDrop = hoverAmt(6);
    cv.text(L"调性移调", D2D1::RectF(lx, rcDropTranspose_.top, lx + 68, rcDropTranspose_.bottom), fonts_.ui12.Get(), th.text2);
    cv.fillRound(rcDropTranspose_, 6, lerpColor(th.inputBg, th.hoverBg, hDrop));
    cv.strokeRound(rcDropTranspose_, 6, lerpColor(th.borderStrong, th.primary, hDrop));
    std::wstring trText = L"原调（不移调）";
    if (store_.settings.transpose > 0) trText = L"升 " + std::to_wstring(store_.settings.transpose) + L" 半音（+" + std::to_wstring(store_.settings.transpose) + L"）";
    else if (store_.settings.transpose < 0) trText = L"降 " + std::to_wstring(-store_.settings.transpose) + L" 半音（" + std::to_wstring(store_.settings.transpose) + L"）";
    cv.text(trText, D2D1::RectF(rcDropTranspose_.left + 9, rcDropTranspose_.top, rcDropTranspose_.right - 22, rcDropTranspose_.bottom),
            fonts_.ui12.Get(), th.text);
    cv.text(L"▾", D2D1::RectF(rcDropTranspose_.right - 22, rcDropTranspose_.top, rcDropTranspose_.right - 6, rcDropTranspose_.bottom),
            fonts_.ui12.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_CENTER);

    // Row 2: Speed stepper (Default 0.75)
    float hSm = hoverAmt(7), hSp = hoverAmt(8);
    cv.text(L"演奏速度", D2D1::RectF(lx, rcSpeedVal_.top, lx + 68, rcSpeedVal_.bottom), fonts_.ui12.Get(), th.text2);
    cv.fillRound(rcSpeedMinus_, 6, lerpColor(th.cardBg, th.hoverBg, hSm));
    cv.strokeRound(rcSpeedMinus_, 6, lerpColor(th.borderStrong, th.primary, hSm));
    cv.text(L"−", rcSpeedMinus_, fonts_.ui13Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

    cv.fillRound(rcSpeedVal_, 6, th.inputBg);
    cv.strokeRound(rcSpeedVal_, 6, th.borderStrong);
    wchar_t spBuf[16];
    swprintf_s(spBuf, L"%.2f", store_.settings.speed);
    cv.text(spBuf, rcSpeedVal_, fonts_.mono12Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

    cv.fillRound(rcSpeedPlus_, 6, lerpColor(th.cardBg, th.hoverBg, hSp));
    cv.strokeRound(rcSpeedPlus_, 6, lerpColor(th.borderStrong, th.primary, hSp));
    cv.text(L"+", rcSpeedPlus_, fonts_.ui13Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);
    cv.text(L"倍速", D2D1::RectF(rcSpeedPlus_.right + 8, rcSpeedVal_.top, 276, rcSpeedVal_.bottom), fonts_.ui11.Get(), th.text3);

    // Row 3: Checkboxes
    auto drawChipChk = [&](D2D1_RECT_F r, const wchar_t* label, bool checked, int key) {
        float h = hoverAmt(key);
        cv.fillRound(r, 6, lerpColor(th.cardBg, th.hoverBg, h));
        cv.strokeRound(r, 6, lerpColor(th.border, th.primary, h * 0.7f));
        cv.drawCheckbox(D2D1::RectF(r.left + 8, r.top + 6, r.left + 23, r.top + 21), checked, th);
        cv.text(label, D2D1::RectF(r.left + 28, r.top, r.right - 4, r.bottom), fonts_.ui12.Get(), th.text2);
    };
    drawChipChk(rcChkHalf_, L"允许半音", store_.settings.halfStep, 9);
    drawChipChk(rcChkLoop_, L"单曲循环", store_.settings.loop, 10);

    // Song Summary & Keymap Info Card
    const Song* curSong = selectedSong();
    RenderResult curPlan;
    if (curSong) curPlan = renderSongPlan(*curSong, store_.settings.transpose, store_.settings.halfStep);

    D2D1_RECT_F infoCard = D2D1::RectF(lx, rcChkHalf_.bottom + 14, rcLeftPane_.right - 16, rcChkHalf_.bottom + 148);
    cv.fillRound(infoCard, 8, th.cardBg);
    cv.strokeRound(infoCard, 8, th.border);

    if (curSong && curPlan.ok) {
        double scaledDur = curPlan.totalDurationSec / store_.settings.speed;
        std::string trTag = store_.settings.transpose == 0 ? "不移调"
                          : (store_.settings.transpose > 0 ? ("移调 +" + std::to_string(store_.settings.transpose))
                                                           : ("移调 " + std::to_string(store_.settings.transpose)));
        std::string line1 = std::to_string(curPlan.notes.size()) + " 音符 · "
                          + formatDurationMMSS(scaledDur) + " · " + curSong->tonic + std::to_string(curSong->octave)
                          + " · " + std::to_string(curSong->bpm) + " BPM · " + trTag;

        std::string line2;
        if (curPlan.lowCount) line2 += std::to_string(curPlan.lowCount) + " 个低音用左键";
        if (curPlan.sharpCount) { if (!line2.empty()) line2 += "，"; line2 += std::to_string(curPlan.sharpCount) + " 个半音用中键"; }
        if (curPlan.highCount) { if (!line2.empty()) line2 += "，"; line2 += std::to_string(curPlan.highCount) + " 个高音用右键"; }
        line2 = line2.empty() ? "全部音符在中音区，仅使用键盘音阶键。" : ("其中 " + line2 + "。");

        cv.text(utf8ToWide(line1), D2D1::RectF(infoCard.left + 11, infoCard.top + 10, infoCard.right - 11, infoCard.top + 32),
                fonts_.ui12Bold.Get(), th.text, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);
        cv.text(utf8ToWide(line2), D2D1::RectF(infoCard.left + 11, infoCard.top + 36, infoCard.right - 11, infoCard.top + 76),
                fonts_.ui12.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);
    } else if (curSong) {
        cv.text(utf8ToWide("✕ " + curPlan.error), D2D1::RectF(infoCard.left + 11, infoCard.top + 10, infoCard.right - 11, infoCard.top + 76),
                fonts_.ui12.Get(), th.errText, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);
    }

    cv.drawLine(infoCard.left + 11, infoCard.top + 84, infoCard.right - 11, infoCard.top + 84, th.border);
    cv.text(L"按键 1–7/^1：Z X C V B N M ,\n鼠标：左键降八度 · 中键升半音 · 右键升八度",
            D2D1::RectF(infoCard.left + 11, infoCard.top + 91, infoCard.right - 11, infoCard.bottom - 6),
            fonts_.ui11.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_NEAR, true);

    // Blue Hotkey Card
    D2D1_RECT_F hkCard = D2D1::RectF(lx, infoCard.bottom + 12, rcLeftPane_.right - 16, infoCard.bottom + 66);
    cv.fillRound(hkCard, 8, th.selectedSoft);
    cv.strokeRound(hkCard, 8, hexColor(0x1A73E8, 0.24f));
    std::string hkLine1 = store_.settings.hotkeys.playPause + " 开始/暂停 · "
                        + store_.settings.hotkeys.resume + " 续播 · "
                        + store_.settings.hotkeys.stop + " 急停";
    std::string hkLine2 = store_.settings.countdownSec > 0
        ? ("点击底栏开始按钮：倒计时 " + std::to_string(store_.settings.countdownSec) + " 秒后自动演奏")
        : "点击底栏开始按钮：立即开始自动演奏";
    cv.text(utf8ToWide(hkLine1), D2D1::RectF(hkCard.left + 11, hkCard.top + 7, hkCard.right - 11, hkCard.top + 27),
            fonts_.ui12Bold.Get(), th.accentText);
    cv.text(utf8ToWide(hkLine2), D2D1::RectF(hkCard.left + 11, hkCard.top + 29, hkCard.right - 11, hkCard.bottom - 6),
            fonts_.ui11.Get(), th.text2);

    // Bottom-left Footnote (Exact user-approved phrasing)
    cv.text(L"仅通过标准 SendInput 发键，不上传内容，也不读写游戏内存。",
            D2D1::RectF(lx, rcLeftPane_.bottom - 44, rcLeftPane_.right - 16, rcLeftPane_.bottom - 10),
            fonts_.ui11.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_LEADING, DWRITE_PARAGRAPH_ALIGNMENT_FAR, true);

    // ========================================================================
    // 4. RIGHT PANEL: Wide NetEase/KuGou Song Library
    // ========================================================================
    cv.fillRect(rcRightPane_, th.cardBg);
    auto list = filteredSongs();

    cv.text(L"我的曲库", D2D1::RectF(rcRightPane_.left + 18, rcRightPane_.top + 10, rcRightPane_.left + 102, rcRightPane_.top + 42),
            fonts_.ui16Bold.Get(), th.text);
    cv.text(utf8ToWide("共 " + std::to_string(list.size()) + " 首"),
            D2D1::RectF(rcRightPane_.left + 94, rcRightPane_.top + 14, rcRightPane_.left + 170, rcRightPane_.top + 40),
            fonts_.mono11.Get(), th.text3);

    auto drawToolBtn = [&](D2D1_RECT_F r, const wchar_t* label, bool primary, int key) {
        float h = hoverAmt(key);
        if (primary) {
            cv.fillRound(r, 6, lerpColor(th.primary, th.primaryHover, h));
            cv.text(label, r, fonts_.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);
        } else {
            cv.fillRound(r, 6, lerpColor(th.cardBg, th.hoverBg, h));
            cv.strokeRound(r, 6, lerpColor(th.borderStrong, th.primary, h));
            cv.text(label, r, fonts_.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);
        }
    };
    drawToolBtn(rcBtnImport_,  L"＋ 导入曲谱", true, 11);
    drawToolBtn(rcBtnPaste_,   L"粘贴简谱", false, 12);
    drawToolBtn(rcBtnRefresh_, L"刷新", false, 13);
    drawToolBtn(rcBtnFolder_,  L"目录", false, 14);

    // Table Header
    D2D1_RECT_F tblHead = D2D1::RectF(rcRightPane_.left, rcRightPane_.top + 51, winW_, rcRightPane_.top + 82);
    cv.fillRect(tblHead, th.cardSubtle);
    cv.drawLine(tblHead.left, tblHead.top, tblHead.right, tblHead.top, th.border);
    cv.drawLine(tblHead.left, tblHead.bottom, tblHead.right, tblHead.bottom, th.border);

    // Column layout inside right panel
    float cNum = tblHead.left + 18;
    float cTitle = cNum + 34;
    float cAudR = winW_ - 14;
    float cAudL = cAudR - 44;
    float cDurL = cAudL - 56;
    float cModL = cDurL - 106;
    float cMetaL = cModL - 82;

    cv.text(L"#",         D2D1::RectF(cNum, tblHead.top, cTitle, tblHead.bottom), fonts_.ui11Bold.Get(), th.text3);
    cv.text(L"曲目名称",   D2D1::RectF(cTitle, tblHead.top, cMetaL - 8, tblHead.bottom), fonts_.ui11Bold.Get(), th.text3);
    cv.text(L"调式 / BPM", D2D1::RectF(cMetaL, tblHead.top, cModL - 6, tblHead.bottom), fonts_.ui11Bold.Get(), th.text3);
    cv.text(L"变调键提示", D2D1::RectF(cModL, tblHead.top, cDurL - 6, tblHead.bottom), fonts_.ui11Bold.Get(), th.text3);
    cv.text(L"时长",       D2D1::RectF(cDurL, tblHead.top, cAudL - 6, tblHead.bottom), fonts_.ui11Bold.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_TRAILING);
    cv.text(L"试听",       D2D1::RectF(cAudL, tblHead.top, cAudR, tblHead.bottom), fonts_.ui11Bold.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_CENTER);

    // Scrollable Song Rows
    rowHits_.clear();
    float rowH = 40.0f;
    float contentH = list.size() * rowH + 12.0f;
    float viewH = rcTableViewport_.bottom - rcTableViewport_.top;
    float maxScroll = std::max(0.0f, contentH - viewH);
    targetScrollY_ = std::clamp(targetScrollY_, 0.0f, maxScroll);
    listScrollY_ = std::clamp(listScrollY_, 0.0f, maxScroll);

    rt_->PushAxisAlignedClip(rcTableViewport_, D2D1_ANTIALIAS_MODE_PER_PRIMITIVE);
    for (size_t i = 0; i < list.size(); ++i) {
        const Song* s = list[i];
        float ry = rcTableViewport_.top + 6.0f + i * rowH - listScrollY_;
        if (ry + rowH < rcTableViewport_.top || ry > rcTableViewport_.bottom) continue;

        D2D1_RECT_F rr = D2D1::RectF(rcRightPane_.left + 8, ry, winW_ - 10, ry + rowH - 2);
        D2D1_RECT_F audR = D2D1::RectF(cAudL + 8, ry + 5, cAudR - 8, ry + 33);
        int hitIdx = (int)rowHits_.size();
        rowHits_.push_back({ s->id, rr, audR });

        bool isSel = (s->id == selectedId_);
        bool isPlaying = isSel && (playSnap_.state == PlayState::Playing);
        float hRow = std::max(hoverAmt(1000 + hitIdx), hoverAmt(2000 + hitIdx));
        float hAud = hoverAmt(2000 + hitIdx);

        if (isSel) {
            cv.fillRound(rr, 7, th.selectedSoft);
            cv.fillRound(D2D1::RectF(rr.left, rr.top + 8, rr.left + 3, rr.bottom - 8), 1.5f, th.primary);
        } else {
            D2D1_COLOR_F baseBg = (i % 2 == 1) ? th.rowZebra : D2D1::ColorF(0, 0, 0, 0);
            if (hRow > 0.01f) cv.fillRound(rr, 7, lerpColor(baseBg, th.hoverBg, hRow));
            else if (i % 2 == 1) cv.fillRound(rr, 7, th.rowZebra);
        }

        wchar_t numBuf[16];
        if (isPlaying) wcscpy_s(numBuf, L"▶");
        else swprintf_s(numBuf, L"%02zu", i + 1);
        cv.text(numBuf, D2D1::RectF(cNum, rr.top, cTitle, rr.bottom), fonts_.mono11.Get(), isSel ? th.accentText : th.text3);

        cv.text(utf8ToWide(s->title), D2D1::RectF(cTitle, rr.top, cMetaL - 10, rr.bottom),
                isSel ? fonts_.ui13Bold.Get() : fonts_.ui13.Get(), isSel ? th.accentText : th.text);

        std::string meta = s->tonic + std::to_string(s->octave) + " · " + std::to_string(s->bpm);
        cv.text(utf8ToWide(meta), D2D1::RectF(cMetaL, rr.top, cModL - 6, rr.bottom), fonts_.mono11.Get(), th.text2);

        // Compute modifier badges & duration cleanly
        auto pr = renderSongPlan(*s, store_.settings.transpose, store_.settings.halfStep);
        if (pr.ok) {
            float mxTag = cModL;
            auto drawTag = [&](const wchar_t* txt, float w) {
                D2D1_RECT_F tr = D2D1::RectF(mxTag, rr.top + 9, mxTag + w, rr.bottom - 9);
                cv.fillRound(tr, 4, th.cardSubtle);
                cv.strokeRound(tr, 4, th.border);
                cv.text(txt, tr, fonts_.ui11.Get(), th.text2, DWRITE_TEXT_ALIGNMENT_CENTER);
                mxTag += w + 4;
            };
            if (!pr.lowCount && !pr.sharpCount && !pr.highCount) {
                drawTag(L"纯键盘", 46);
            } else {
                if (pr.lowCount)   drawTag(L"左↓", 30);
                if (pr.sharpCount) drawTag(L"中#", 30);
                if (pr.highCount)  drawTag(L"右↑", 30);
            }
            cv.text(utf8ToWide(formatDurationMMSS(pr.totalDurationSec / store_.settings.speed)),
                    D2D1::RectF(cDurL, rr.top, cAudL - 6, rr.bottom), fonts_.mono12.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_TRAILING);
        } else {
            cv.text(L"需检查", D2D1::RectF(cModL, rr.top, cDurL - 6, rr.bottom), fonts_.ui11.Get(), th.errText);
            cv.text(L"--:--", D2D1::RectF(cDurL, rr.top, cAudL - 6, rr.bottom), fonts_.mono12.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_TRAILING);
        }

        // Single Audition Speaker Button (smooth hover fade)
        if (hAud > 0.01f) {
            cv.fillRound(audR, 6, lerpColor(D2D1::ColorF(0,0,0,0), th.cardBg, hAud));
            cv.strokeRound(audR, 6, lerpColor(D2D1::ColorF(0,0,0,0), th.borderStrong, hAud));
        }
        D2D1_COLOR_F spkCol = lerpColor(isSel ? th.text2 : lerpColor(th.text3, th.text2, hRow), th.primary, hAud);
        cv.drawSpeakerIcon((audR.left + audR.right) * 0.5f, (audR.top + audR.bottom) * 0.5f, spkCol);
    }

    if (list.empty()) {
        cv.text(L"没有匹配的曲目", rcTableViewport_, fonts_.ui13.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_CENTER);
    }
    rt_->PopAxisAlignedClip();

    // ========================================================================
    // 5. BOTTOM UNIFIED PLAYER BAR (68px)
    // ========================================================================
    cv.fillRect(rcPlayerBar_, th.cardBg);
    cv.drawLine(0, rcPlayerBar_.top, winW_, rcPlayerBar_.top, th.border);

    // Left: Music Disc + Title + Live Status
    cv.drawMusicDisc(D2D1::RectF(18, rcPlayerBar_.top + 15, 56, rcPlayerBar_.top + 53), th);
    cv.text(curSong ? utf8ToWide(curSong->title) : L"未选择曲目",
            D2D1::RectF(66, rcPlayerBar_.top + 13, 254, rcPlayerBar_.top + 33), fonts_.ui13Bold.Get(), th.text);

    D2D1_COLOR_F dotCol = th.text3;
    if (playSnap_.state == PlayState::Countdown) dotCol = hexColor(0xF59E0B);
    else if (playSnap_.state == PlayState::Playing) dotCol = hexColor(0x10B981);
    else if (playSnap_.state == PlayState::Paused || playSnap_.hasBreakpoint) dotCol = th.primary;

    brush_->SetColor(dotCol);
    rt_->FillEllipse(D2D1::Ellipse(D2D1::Point2F(70, rcPlayerBar_.top + 44), 3.5f, 3.5f), brush_.Get());
    cv.text(utf8ToWide(playSnap_.statusMessage),
            D2D1::RectF(79, rcPlayerBar_.top + 34, 258, rcPlayerBar_.top + 54), fonts_.ui11.Get(), th.text3);

    // Center: Prev / Play-Pause / Stop / Next
    auto drawRoundCtrl = [&](D2D1_RECT_F r, const wchar_t* sym, int key) {
        float h = hoverAmt(key);
        cv.fillRound(r, 15, lerpColor(th.cardBg, th.hoverBg, h));
        cv.strokeRound(r, 15, lerpColor(th.borderStrong, th.primary, h));
        cv.text(sym, r, fonts_.ui12.Get(), th.text, DWRITE_TEXT_ALIGNMENT_CENTER);
    };
    drawRoundCtrl(rcBtnPrev_, L"⏮", 15);
    drawRoundCtrl(rcBtnNext_, L"⏭", 18);

    std::string playLbl;
    if (playSnap_.state == PlayState::Countdown) {
        playLbl = "⏳ 倒计时 " + std::to_string(playSnap_.countdownLeft) + " 秒…";
    } else if (playSnap_.state == PlayState::Playing) {
        playLbl = "⏸ 暂停（" + store_.settings.hotkeys.playPause + "）";
    } else if (playSnap_.state == PlayState::Paused) {
        playLbl = "▶ 继续（" + store_.settings.hotkeys.resume + "）";
    } else if (store_.settings.countdownSec > 0) {
        playLbl = "▶ 开始演奏（" + std::to_string(store_.settings.countdownSec) + " 秒后）";
    } else {
        playLbl = "▶ 立即开始演奏";
    }
    cv.fillRound(rcBtnPlay_, 16, lerpColor(th.primary, th.primaryHover, hoverAmt(16)));
    cv.text(utf8ToWide(playLbl), rcBtnPlay_, fonts_.ui12Bold.Get(), hexColor(0xFFFFFF), DWRITE_TEXT_ALIGNMENT_CENTER);

    bool stopEnabled = (playSnap_.state != PlayState::Idle);
    float hStop = stopEnabled ? hoverAmt(17) : 0.0f;
    cv.fillRound(rcBtnStop_, 16, lerpColor(th.cardBg, th.hoverBg, hStop));
    cv.strokeRound(rcBtnStop_, 16, stopEnabled ? lerpColor(th.borderStrong, th.primary, hStop) : th.border);
    std::string stopLbl = "⏹ 停止（" + store_.settings.hotkeys.stop + "）";
    cv.text(utf8ToWide(stopLbl), rcBtnStop_, fonts_.ui12.Get(), stopEnabled ? th.text : th.text3, DWRITE_TEXT_ALIGNMENT_CENTER);

    // Center Progress Bar (smoothly glides via displayProgress_)
    double totalSec = (playSnap_.state == PlayState::Idle) ? (curPlan.ok ? curPlan.totalDurationSec : 0.0) : playSnap_.totalSec;
    double elapsedSec = (playSnap_.state == PlayState::Idle)
        ? ((playSnap_.hasBreakpoint && curSong && playSnap_.songId == curSong->id) ? playSnap_.breakpointSec : 0.0)
        : playSnap_.elapsedSec;
    float frac = (totalSec > 0.0) ? (float)std::clamp(elapsedSec / totalSec, 0.0, 1.0) : 0.0f;
    if (std::fabs(frac - targetProgress_) > 0.0005f) {
        targetProgress_ = frac;
        startAnimTimer();
    }

    cv.text(utf8ToWide(formatDurationMMSS(elapsedSec / store_.settings.speed)),
            D2D1::RectF(rcProgressTrack_.left - 44, rcPlayerBar_.top + 43, rcProgressTrack_.left - 6, rcPlayerBar_.top + 63),
            fonts_.mono11.Get(), th.text3, DWRITE_TEXT_ALIGNMENT_TRAILING);
    cv.text(utf8ToWide(formatDurationMMSS(totalSec / store_.settings.speed)),
            D2D1::RectF(rcProgressTrack_.right + 6, rcPlayerBar_.top + 43, rcProgressTrack_.right + 48, rcPlayerBar_.top + 63),
            fonts_.mono11.Get(), th.text3);

    cv.fillRound(rcProgressTrack_, 2.5f, th.trackBg);
    if (displayProgress_ > 0.002f) {
        D2D1_RECT_F fillR = rcProgressTrack_;
        fillR.right = fillR.left + (rcProgressTrack_.right - rcProgressTrack_.left) * displayProgress_;
        cv.fillRoundGrad(fillR, 2.5f, th.primary, th.primary2);
    }
    if (playSnap_.hasBreakpoint && curSong && playSnap_.songId == curSong->id && totalSec > 0.0) {
        float bx = rcProgressTrack_.left + (rcProgressTrack_.right - rcProgressTrack_.left) * (float)std::clamp(playSnap_.breakpointSec / totalSec, 0.0, 1.0);
        cv.fillRect(D2D1::RectF(bx - 1.2f, rcProgressTrack_.top - 1, bx + 1.2f, rcProgressTrack_.bottom + 1), hexColor(0xF59E0B));
    }

    // Right: Speed Quick Pill + Audition Pill
    float hSpd = hoverAmt(19);
    cv.fillRound(rcBtnSpeedQuick_, 15.5f, lerpColor(th.cardSubtle, th.hoverBg, hSpd));
    cv.strokeRound(rcBtnSpeedQuick_, 15.5f, lerpColor(th.borderStrong, th.primary, hSpd));
    wchar_t spPill[16];
    swprintf_s(spPill, L"%.2f×", store_.settings.speed);
    cv.text(spPill, rcBtnSpeedQuick_, fonts_.mono12Bold.Get(), lerpColor(th.text2, th.text, hSpd), DWRITE_TEXT_ALIGNMENT_CENTER);

    bool audOn = audition_.isPlaying();
    float hAudBtn = hoverAmt(20);
    cv.fillRound(rcBtnAudition_, 15.5f, audOn ? th.selectedSoft : lerpColor(th.cardBg, th.hoverBg, hAudBtn));
    cv.strokeRound(rcBtnAudition_, 15.5f, audOn ? th.primary : lerpColor(th.borderStrong, th.primary, hAudBtn));
    cv.drawSpeakerIcon(rcBtnAudition_.left + 18, (rcBtnAudition_.top + rcBtnAudition_.bottom) * 0.5f, audOn ? th.accentText : lerpColor(th.text2, th.primary, hAudBtn));
    cv.text(audOn ? L"停试听" : L"试听",
            D2D1::RectF(rcBtnAudition_.left + 26, rcBtnAudition_.top, rcBtnAudition_.right - 6, rcBtnAudition_.bottom),
            fonts_.ui12.Get(), audOn ? th.accentText : th.text, DWRITE_TEXT_ALIGNMENT_CENTER);

    // ========================================================================
    // 6. Floating Toast Pill (Smooth fade & slide transition)
    // ========================================================================
    if (!toastText_.empty() && toastAlpha_ > 0.01f) {
        float tw = std::min(winW_ - 80.0f, std::max(220.0f, (float)toastText_.size() * 6.5f + 44.0f));
        float slideY = (1.0f - toastAlpha_) * -6.0f;
        D2D1_RECT_F tr = D2D1::RectF((winW_ - tw) * 0.5f, 48 + slideY, (winW_ + tw) * 0.5f, 78 + slideY);
        cv.fillRound(tr, 8, hexColor(0x111722, 0.94f * toastAlpha_));
        D2D1_COLOR_F tb = toastErr_ ? hexColor(0xF87171, 0.7f * toastAlpha_) : (toastWarn_ ? hexColor(0xF59E0B, 0.7f * toastAlpha_) : hexColor(0x60A5FA, 0.55f * toastAlpha_));
        D2D1_COLOR_F tc = toastErr_ ? hexColor(0xFECACA, toastAlpha_) : (toastWarn_ ? hexColor(0xFDE68A, toastAlpha_) : hexColor(0xF8FAFC, toastAlpha_));
        cv.strokeRound(tr, 8, tb);
        cv.text(utf8ToWide(toastText_), D2D1::RectF(tr.left + 12, tr.top, tr.right - 12, tr.bottom),
                fonts_.ui12.Get(), tc, DWRITE_TEXT_ALIGNMENT_CENTER);
    }

    HRESULT hrEnd = rt_->EndDraw();
    if (hrEnd == D2DERR_RECREATE_TARGET) {
        rt_.Reset();
        brush_.Reset();
    } else if (SUCCEEDED(hrEnd)) {
        // WS_CLIPCHILDREN clips out hSearchEdit_ at BitBlt time -> ZERO Edit placeholder flicker!
        BitBlt(windowHdc, 0, 0, pxW, pxH, memDc_, 0, 0, SRCCOPY);
    }
}

void AppWindow::openTransposeMenu() {
    HMENU menu = CreatePopupMenu();
    static constexpr struct { int val; const wchar_t* label; } ITEMS[] = {
        {  0, L"原调（不移调）" },
        {  2, L"升 2 半音（+2）" },
        { -2, L"降 2 半音（-2）" },
        {  5, L"升 5 半音（+5）" },
        { -5, L"降 5 半音（-5）" },
    };
    for (int i = 0; i < 5; ++i) {
        UINT fl = MF_STRING | (store_.settings.transpose == ITEMS[i].val ? MF_CHECKED : 0);
        AppendMenuW(menu, fl, 500 + i, ITEMS[i].label);
    }
    POINT pt{ (LONG)(rcDropTranspose_.left * dpiScale_), (LONG)(rcDropTranspose_.bottom * dpiScale_) };
    ClientToScreen(hwnd_, &pt);
    int cmd = TrackPopupMenu(menu, TPM_RETURNCMD | TPM_LEFTALIGN | TPM_TOPALIGN, pt.x, pt.y, 0, hwnd_, nullptr);
    DestroyMenu(menu);
    if (cmd >= 500 && cmd < 505) {
        store_.settings.transpose = ITEMS[cmd - 500].val;
        player_.clearBreakpoint();
        store_.saveSettings();
        InvalidateRect(hwnd_, nullptr, FALSE);
    }
}

void AppWindow::selectSongById(const std::string& id) {
    if (selectedId_ == id) return;
    if (playSnap_.state != PlayState::Idle) {
        player_.stop(false, "已切换曲目并停止演奏");
    }
    audition_.stop();
    selectedId_ = id;
    player_.clearBreakpoint();
    InvalidateRect(hwnd_, nullptr, FALSE);
}

void AppWindow::stepTrack(int delta) {
    auto list = filteredSongs();
    if (list.empty()) return;
    int idx = 0;
    for (int i = 0; i < (int)list.size(); ++i) {
        if (list[i]->id == selectedId_) { idx = i; break; }
    }
    int next = (idx + delta + (int)list.size()) % (int)list.size();
    selectSongById(list[next]->id);
}

void AppWindow::startSelectedPlay(bool fromBp) {
    audition_.stop();
    const Song* s = selectedSong();
    if (!s) return;
    auto plan = renderSongPlan(*s, store_.settings.transpose, store_.settings.halfStep);
    if (!plan.ok) {
        showToast("无法演奏：" + plan.error, false, true);
        return;
    }
    if (!player_.start(s->id, plan.notes, plan.totalDurationSec,
                       store_.settings.speed, store_.settings.countdownSec,
                       store_.settings.dryRun, store_.settings.windowFilter, fromBp)) {
        playSnap_ = player_.snapshot();
        showToast(playSnap_.statusMessage, true, false);
    }
}

void AppWindow::toggleAudition(const Song* targetSong) {
    if (audition_.isPlaying() && !targetSong) {
        audition_.stop();
        showToast("已停止试听");
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    const Song* s = targetSong ? targetSong : selectedSong();
    if (!s) return;
    auto plan = renderSongPlan(*s, store_.settings.transpose, store_.settings.halfStep);
    if (!plan.ok) {
        showToast(plan.error, false, true);
        return;
    }
    audition_.start(plan.notes, plan.totalDurationSec, store_.settings.speed, [this]() {
        if (hwnd_) PostMessageW(hwnd_, WM_APP_AUDITION_END, 0, 0);
    });
    InvalidateRect(hwnd_, nullptr, FALSE);
}

void AppWindow::onHotkeyAction(HotkeyAction act, bool fromUiBtn) {
    if (!fromUiBtn && !store_.settings.hotkeys.enabled) return;
    playSnap_ = player_.snapshot();
    if (act == HotkeyAction::PlayPause) {
        if (playSnap_.state == PlayState::Playing) player_.pause();
        else if (playSnap_.state == PlayState::Paused) startSelectedPlay(true);
        else if (playSnap_.state == PlayState::Countdown) player_.stop(false, "已取消倒计时");
        else startSelectedPlay(false);
    } else if (act == HotkeyAction::Resume) {
        if (playSnap_.state != PlayState::Playing) startSelectedPlay(true);
    } else if (act == HotkeyAction::Stop) {
        if (playSnap_.state != PlayState::Idle) player_.stop(true, "紧急停止：已释放全部按键");
    }
}

std::string AppWindow::readClipboardUtf8() const {
    if (!OpenClipboard(hwnd_)) return {};
    std::string out;
    if (HANDLE h = GetClipboardData(CF_UNICODETEXT)) {
        if (const wchar_t* p = static_cast<const wchar_t*>(GlobalLock(h))) {
            out = wideToUtf8(p);
            GlobalUnlock(h);
        }
    }
    CloseClipboard();
    return out;
}

void AppWindow::onLeftDown(float x, float y) {
    // Caption buttons
    if (ptInRectF(rcCapClose_, x, y)) { SendMessageW(hwnd_, WM_CLOSE, 0, 0); return; }
    if (ptInRectF(rcCapMin_, x, y)) { ShowWindow(hwnd_, SW_MINIMIZE); return; }
    if (ptInRectF(rcCapMax_, x, y)) {
        ShowWindow(hwnd_, IsZoomed(hwnd_) ? SW_RESTORE : SW_MAXIMIZE);
        return;
    }

    // Titlebar Theme / Settings
    if (ptInRectF(rcBtnTheme_, x, y)) {
        store_.settings.darkTheme = !store_.settings.darkTheme;
        store_.saveSettings();
        updateThemeObjects();
        return;
    }
    if (ptInRectF(rcBtnSettings_, x, y)) {
        if (showSettingsDialog(hwnd_, d2d_.Get(), dwrite_.Get(), store_.settings)) {
            hotkeyPoller_.reconfigure(store_.settings.hotkeys);
            store_.saveSettings();
            showToast("设置已保存并立即生效");
        }
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }

    // Left controls
    if (ptInRectF(rcDropTranspose_, x, y)) { openTransposeMenu(); return; }
    if (ptInRectF(rcSpeedMinus_, x, y)) {
        store_.settings.speed = std::max(0.50, std::round((store_.settings.speed - 0.05) * 100.0) / 100.0);
        store_.saveSettings();
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    if (ptInRectF(rcSpeedPlus_, x, y)) {
        store_.settings.speed = std::min(2.00, std::round((store_.settings.speed + 0.05) * 100.0) / 100.0);
        store_.saveSettings();
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    if (ptInRectF(rcChkHalf_, x, y)) {
        store_.settings.halfStep = !store_.settings.halfStep;
        player_.clearBreakpoint();
        store_.saveSettings();
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    if (ptInRectF(rcChkLoop_, x, y)) {
        store_.settings.loop = !store_.settings.loop;
        store_.saveSettings();
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }

    // Right toolbar
    if (ptInRectF(rcBtnImport_, x, y)) {
        auto r = showImportDialog(hwnd_, d2d_.Get(), dwrite_.Get(), store_.settings.darkTheme, store_);
        if (r.ok) {
            if (!r.lastSongId.empty()) selectedId_ = r.lastSongId;
            showToast(r.message);
        }
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    if (ptInRectF(rcBtnPaste_, x, y)) {
        auto clip = readClipboardUtf8();
        auto r = showImportDialog(hwnd_, d2d_.Get(), dwrite_.Get(), store_.settings.darkTheme, store_, clip);
        if (r.ok) {
            if (!r.lastSongId.empty()) selectedId_ = r.lastSongId;
            showToast(r.message);
        }
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    if (ptInRectF(rcBtnRefresh_, x, y)) {
        int added = store_.scanSongsFolder();
        showToast(added > 0 ? ("刷新完成，新增 " + std::to_string(added) + " 首曲目") : "已刷新本地曲库");
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
    if (ptInRectF(rcBtnFolder_, x, y)) {
        ShellExecuteW(hwnd_, L"open", store_.songsDir().c_str(), nullptr, nullptr, SW_SHOWNORMAL);
        return;
    }

    // Song Table Rows
    if (ptInRectF(rcTableViewport_, x, y)) {
        for (const auto& rh : rowHits_) {
            if (ptInRectF(rh.audBtnRect, x, y)) {
                selectSongById(rh.songId);
                toggleAudition(selectedSong());
                return;
            }
            if (ptInRectF(rh.rowRect, x, y)) {
                selectSongById(rh.songId);
                return;
            }
        }
    }

    // Bottom Player Bar
    if (ptInRectF(rcBtnPrev_, x, y)) { stepTrack(-1); return; }
    if (ptInRectF(rcBtnNext_, x, y)) { stepTrack(1); return; }
    if (ptInRectF(rcBtnPlay_, x, y)) { onHotkeyAction(HotkeyAction::PlayPause, true); return; }
    if (ptInRectF(rcBtnStop_, x, y)) { onHotkeyAction(HotkeyAction::Stop, true); return; }
    if (ptInRectF(rcBtnAudition_, x, y)) { toggleAudition(nullptr); return; }
    if (ptInRectF(rcBtnSpeedQuick_, x, y)) {
        static constexpr double PRESETS[4] = { 0.75, 1.00, 1.25, 0.50 };
        int idx = 0;
        for (int i = 0; i < 4; ++i) {
            if (std::fabs(store_.settings.speed - PRESETS[i]) < 0.01) { idx = i; break; }
        }
        store_.settings.speed = PRESETS[(idx + 1) % 4];
        store_.saveSettings();
        char buf[64];
        snprintf(buf, sizeof(buf), "演奏速度已切换为 %.2f×", store_.settings.speed);
        showToast(buf);
        InvalidateRect(hwnd_, nullptr, FALSE);
        return;
    }
}

int AppWindow::hitTestHoverKey(float x, float y) const {
    if (ptInRectF(rcCapClose_, x, y)) return 1;
    if (ptInRectF(rcCapMax_, x, y)) return 2;
    if (ptInRectF(rcCapMin_, x, y)) return 3;
    if (ptInRectF(rcBtnSettings_, x, y)) return 4;
    if (ptInRectF(rcBtnTheme_, x, y)) return 5;
    if (ptInRectF(rcDropTranspose_, x, y)) return 6;
    if (ptInRectF(rcSpeedMinus_, x, y)) return 7;
    if (ptInRectF(rcSpeedPlus_, x, y)) return 8;
    if (ptInRectF(rcChkHalf_, x, y)) return 9;
    if (ptInRectF(rcChkLoop_, x, y)) return 10;
    if (ptInRectF(rcBtnImport_, x, y)) return 11;
    if (ptInRectF(rcBtnPaste_, x, y)) return 12;
    if (ptInRectF(rcBtnRefresh_, x, y)) return 13;
    if (ptInRectF(rcBtnFolder_, x, y)) return 14;
    if (ptInRectF(rcBtnPrev_, x, y)) return 15;
    if (ptInRectF(rcBtnPlay_, x, y)) return 16;
    if (ptInRectF(rcBtnStop_, x, y)) return 17;
    if (ptInRectF(rcBtnNext_, x, y)) return 18;
    if (ptInRectF(rcBtnSpeedQuick_, x, y)) return 19;
    if (ptInRectF(rcBtnAudition_, x, y)) return 20;
    if (ptInRectF(rcTableViewport_, x, y)) {
        for (size_t i = 0; i < rowHits_.size(); ++i) {
            if (ptInRectF(rowHits_[i].audBtnRect, x, y)) return 2000 + (int)i;
            if (ptInRectF(rowHits_[i].rowRect, x, y)) return 1000 + (int)i;
        }
    }
    return 0;
}

void AppWindow::onMouseWheel(int delta) {
    targetScrollY_ -= (delta / 120.0f) * 52.0f;
    startAnimTimer();
    InvalidateRect(hwnd_, nullptr, FALSE);
}

LRESULT CALLBACK AppWindow::wndProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    AppWindow* self = reinterpret_cast<AppWindow*>(GetWindowLongPtrW(hwnd, GWLP_USERDATA));
    if (msg == WM_NCCREATE) {
        auto* cs = reinterpret_cast<CREATESTRUCTW*>(lp);
        self = reinterpret_cast<AppWindow*>(cs->lpCreateParams);
        self->hwnd_ = hwnd;
        SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)self);
    }
    return self ? self->handleMessage(msg, wp, lp) : DefWindowProcW(hwnd, msg, wp, lp);
}

LRESULT AppWindow::handleMessage(UINT msg, WPARAM wp, LPARAM lp) {
    switch (msg) {
        case WM_NCCALCSIZE:
            if (wp == TRUE) {
                // Keep maximized window within monitor work area
                if (IsZoomed(hwnd_)) {
                    auto* p = reinterpret_cast<NCCALCSIZE_PARAMS*>(lp);
                    HMONITOR mon = MonitorFromWindow(hwnd_, MONITOR_DEFAULTTONEAREST);
                    MONITORINFO mi{ sizeof(mi) };
                    if (GetMonitorInfoW(mon, &mi)) p->rgrc[0] = mi.rcWork;
                }
                return 0;
            }
            break;

        case WM_NCHITTEST: {
            POINT pt{ GET_X_LPARAM(lp), GET_Y_LPARAM(lp) };
            RECT wr{};
            GetWindowRect(hwnd_, &wr);
            int border = (int)(6 * dpiScale_);
            if (!IsZoomed(hwnd_)) {
                bool L = pt.x < wr.left + border, R = pt.x >= wr.right - border;
                bool T = pt.y < wr.top + border,  B = pt.y >= wr.bottom - border;
                if (T && L) return HTTOPLEFT;
                if (T && R) return HTTOPRIGHT;
                if (B && L) return HTBOTTOMLEFT;
                if (B && R) return HTBOTTOMRIGHT;
                if (T) return HTTOP;
                if (B) return HTBOTTOM;
                if (L) return HTLEFT;
                if (R) return HTRIGHT;
            }
            ScreenToClient(hwnd_, &pt);
            float x = pt.x / dpiScale_, y = pt.y / dpiScale_;
            if (y <= 40.0f &&
                !ptInRectF(rcSearchPill_, x, y) &&
                !ptInRectF(rcBtnTheme_, x, y) &&
                !ptInRectF(rcBtnSettings_, x, y) &&
                !ptInRectF(rcCapMin_, x, y) &&
                !ptInRectF(rcCapMax_, x, y) &&
                !ptInRectF(rcCapClose_, x, y)) {
                return HTCAPTION;
            }
            return HTCLIENT;
        }

        case WM_GETMINMAXINFO: {
            auto* mmi = reinterpret_cast<MINMAXINFO*>(lp);
            float sc = dpiScale_ > 0 ? dpiScale_ : 1.0f;
            mmi->ptMinTrackSize.x = (LONG)(780 * sc);
            mmi->ptMinTrackSize.y = (LONG)(490 * sc);
            return 0;
        }

        case WM_CREATE: {
            dpiScale_ = (float)GetDpiForWindow(hwnd_) / 96.0f;
            hSearchFont_ = CreateFontW(-(int)(12.5f * dpiScale_), 0, 0, 0, FW_NORMAL, FALSE, FALSE, FALSE,
                                       DEFAULT_CHARSET, OUT_DEFAULT_PRECIS, CLIP_DEFAULT_PRECIS, CLEARTYPE_QUALITY,
                                       DEFAULT_PITCH | FF_DONTCARE, L"Microsoft YaHei UI");
            hSearchEdit_ = CreateWindowExW(0, L"EDIT", L"",
                WS_CHILD | WS_VISIBLE | ES_AUTOHSCROLL, 0, 0, 150, 20, hwnd_,
                (HMENU)(INT_PTR)ID_SEARCH_EDIT, GetModuleHandleW(nullptr), nullptr);
            SendMessageW(hSearchEdit_, WM_SETFONT, (WPARAM)hSearchFont_, TRUE);
            SendMessageW(hSearchEdit_, 0x1501 /*EM_SETCUEBANNER*/, TRUE, (LPARAM)L"搜索曲名…");
            updateLayout();
            return 0;
        }

        case WM_CTLCOLOREDIT: {
            HDC hdc = (HDC)wp;
            SetTextColor(hdc, th_.editTextGdi);
            SetBkColor(hdc, th_.searchBgGdi);
            return (LRESULT)hSearchBrush_;
        }

        case WM_COMMAND:
            if (LOWORD(wp) == ID_SEARCH_EDIT && HIWORD(wp) == EN_CHANGE) {
                int len = GetWindowTextLengthW(hSearchEdit_);
                std::wstring w(len, L'\0');
                if (len > 0) GetWindowTextW(hSearchEdit_, w.data(), len + 1);
                searchQuery_ = wideToUtf8(w);
                listScrollY_ = 0.0f;
                targetScrollY_ = 0.0f;
                InvalidateRect(hwnd_, nullptr, FALSE);
                return 0;
            }
            break;

        case WM_SIZE:
            updateLayout();
            InvalidateRect(hwnd_, nullptr, FALSE);
            return 0;

        case WM_DPICHANGED: {
            auto* prc = reinterpret_cast<RECT*>(lp);
            SetWindowPos(hwnd_, nullptr, prc->left, prc->top, prc->right - prc->left, prc->bottom - prc->top,
                         SWP_NOZORDER | SWP_NOACTIVATE);
            if (rt_) {
                float dpi = (float)LOWORD(wp);
                rt_->SetDpi(dpi, dpi);
            }
            updateLayout();
            InvalidateRect(hwnd_, nullptr, FALSE);
            return 0;
        }

        case WM_MOUSEMOVE: {
            if (!trackingMouse_) {
                TRACKMOUSEEVENT tme{ sizeof(tme), TME_LEAVE, hwnd_, 0 };
                TrackMouseEvent(&tme);
                trackingMouse_ = true;
            }
            mx_ = (float)GET_X_LPARAM(lp) / dpiScale_;
            my_ = (float)GET_Y_LPARAM(lp) / dpiScale_;
            int hk = hitTestHoverKey(mx_, my_);
            if (hk != lastHoverKey_) {
                lastHoverKey_ = hk;
                startAnimTimer();
            }
            return 0;
        }

        case WM_MOUSELEAVE:
            trackingMouse_ = false;
            mx_ = -1.0f;
            my_ = -1.0f;
            if (lastHoverKey_ != 0) {
                lastHoverKey_ = 0;
                startAnimTimer();
            }
            return 0;

        case WM_LBUTTONDOWN:
            onLeftDown((float)GET_X_LPARAM(lp) / dpiScale_, (float)GET_Y_LPARAM(lp) / dpiScale_);
            return 0;

        case WM_MOUSEWHEEL:
            onMouseWheel(GET_WHEEL_DELTA_WPARAM(wp));
            return 0;

        case WM_PAINT: {
            PAINTSTRUCT ps;
            HDC hdc = BeginPaint(hwnd_, &ps);
            paint(hdc);
            EndPaint(hwnd_, &ps);
            return 0;
        }

        case WM_ERASEBKGND:
            return 1;

        case WM_TIMER:
            if (wp == TIMER_TOAST) {
                KillTimer(hwnd_, TIMER_TOAST);
                startAnimTimer();
            } else if (wp == TIMER_ANIM) {
                stepAnimations();
            }
            return 0;

        case WM_APP_PLAY_STATE:
            playSnap_ = player_.snapshot();
            InvalidateRect(hwnd_, nullptr, FALSE);
            return 0;

        case WM_APP_PLAY_FINISH:
            playSnap_ = player_.snapshot();
            if (wp == 1 && store_.settings.loop) {
                startSelectedPlay(false);
            }
            InvalidateRect(hwnd_, nullptr, FALSE);
            return 0;

        case WM_APP_HOTKEY:
            onHotkeyAction(static_cast<HotkeyAction>(wp), false);
            return 0;

        case WM_APP_AUDITION_END:
            InvalidateRect(hwnd_, nullptr, FALSE);
            return 0;

        case WM_CLOSE:
            hotkeyPoller_.stop();
            audition_.stop();
            player_.stop(false, "正在退出…");
            player_.stopAndJoin();
            store_.saveSettings();
            DestroyWindow(hwnd_);
            return 0;

        case WM_DESTROY:
            PostQuitMessage(0);
            return 0;
    }
    return DefWindowProcW(hwnd_, msg, wp, lp);
}

} // namespace kq
