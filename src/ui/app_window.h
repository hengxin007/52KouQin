#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <d2d1.h>
#include <dwrite.h>
#include <wrl/client.h>
#include <string>
#include <unordered_map>
#include <vector>
#include "../core/audition.h"
#include "../core/hotkeys.h"
#include "../core/library.h"
#include "../core/player.h"
#include "d2d_helpers.h"
#include "theme.h"

namespace kq {

class AppWindow {
public:
    AppWindow() = default;
    ~AppWindow();

    bool create(HINSTANCE hInst, int nCmdShow);
    int runMessageLoop();

    static constexpr UINT WM_APP_PLAY_STATE   = WM_APP + 1;
    static constexpr UINT WM_APP_HOTKEY       = WM_APP + 2;
    static constexpr UINT WM_APP_AUDITION_END = WM_APP + 3;
    static constexpr UINT WM_APP_PLAY_FINISH  = WM_APP + 4;

private:
    static LRESULT CALLBACK wndProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp);
    LRESULT handleMessage(UINT msg, WPARAM wp, LPARAM lp);

    void initD2D();
    void ensureRT();
    void ensureBackbuffer(HDC refHdc, int w, int h);
    void releaseBackbuffer();
    void updateThemeObjects();
    void updateLayout();
    void paint(HDC hdc);

    void onLeftDown(float x, float y);
    void onMouseWheel(int delta);
    void onHotkeyAction(HotkeyAction act, bool fromUiBtn);
    void startSelectedPlay(bool fromBp);
    void toggleAudition(const Song* targetSong = nullptr);
    void selectSongById(const std::string& id);
    void stepTrack(int delta);
    void openTransposeMenu();
    void showToast(const std::string& msg, bool warn = false, bool err = false);

    std::vector<const Song*> filteredSongs() const;
    const Song* selectedSong() const;
    std::string readClipboardUtf8() const;

    HWND hwnd_ = nullptr;
    HWND hSearchEdit_ = nullptr;
    HFONT hSearchFont_ = nullptr;
    HBRUSH hSearchBrush_ = nullptr;

    ComPtr<ID2D1Factory> d2d_;
    ComPtr<IDWriteFactory> dwrite_;
    ComPtr<ID2D1DCRenderTarget> rt_;
    ComPtr<ID2D1SolidColorBrush> brush_;
    HDC memDc_ = nullptr;
    HBITMAP memBmp_ = nullptr;
    HBITMAP oldBmp_ = nullptr;
    int bufW_ = 0, bufH_ = 0;
    D2DFonts fonts_;
    ThemePalette th_;

    LibraryStore store_;
    HarmonicaPlayer player_;
    HarmonicaAudition audition_;
    GlobalHotkeyPoller hotkeyPoller_;

    std::string selectedId_;
    std::string searchQuery_;
    PlaySnapshot playSnap_;

    int hitTestHoverKey(float x, float y) const;
    float hoverAmt(int key) const;
    void startAnimTimer();
    void stepAnimations();

    float dpiScale_ = 1.0f;
    float winW_ = 960.0f;
    float winH_ = 600.0f;
    float mx_ = -1.0f, my_ = -1.0f;
    int lastHoverKey_ = -1;
    bool trackingMouse_ = false;
    float listScrollY_ = 0.0f;
    float targetScrollY_ = 0.0f;

    // Smooth CSS-like transition state (~150ms ease-out)
    std::unordered_map<int, float> hoverAlpha_;
    float displayProgress_ = 0.0f;
    float targetProgress_ = 0.0f;
    float toastAlpha_ = 0.0f;
    bool animRunning_ = false;
    ULONGLONG lastAnimTick_ = 0;

    std::string toastText_;
    bool toastWarn_ = false;
    bool toastErr_ = false;
    ULONGLONG toastUntil_ = 0;

    // Layout rects (DIPs)
    D2D1_RECT_F rcTitlebar_{};
    D2D1_RECT_F rcSearchPill_{};
    D2D1_RECT_F rcBtnTheme_{}, rcBtnSettings_{};
    D2D1_RECT_F rcCapMin_{}, rcCapMax_{}, rcCapClose_{};

    D2D1_RECT_F rcWarnStrip_{};
    D2D1_RECT_F rcLeftPane_{}, rcRightPane_{}, rcPlayerBar_{};

    // Left controls
    D2D1_RECT_F rcDropTranspose_{};
    D2D1_RECT_F rcSpeedMinus_{}, rcSpeedVal_{}, rcSpeedPlus_{};
    D2D1_RECT_F rcChkHalf_{}, rcChkLoop_{};

    // Right library toolbar & table
    D2D1_RECT_F rcBtnImport_{}, rcBtnPaste_{}, rcBtnRefresh_{}, rcBtnFolder_{};
    D2D1_RECT_F rcTableViewport_{};

    // Bottom player bar controls
    D2D1_RECT_F rcBtnPrev_{}, rcBtnPlay_{}, rcBtnStop_{}, rcBtnNext_{};
    D2D1_RECT_F rcProgressTrack_{};
    D2D1_RECT_F rcBtnSpeedQuick_{}, rcBtnAudition_{};

    // Cached visible song row hitboxes
    struct RowHit {
        std::string songId;
        D2D1_RECT_F rowRect;
        D2D1_RECT_F audBtnRect;
    };
    std::vector<RowHit> rowHits_;
};

} // namespace kq
