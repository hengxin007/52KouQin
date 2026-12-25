#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <commctrl.h>
#include <objbase.h>
#include "ui/app_window.h"

int WINAPI wWinMain(HINSTANCE hInst, HINSTANCE, LPWSTR, int nCmdShow) {
    // Per-Monitor V2 DPI Awareness & Common Controls v6 (for crisp EM_SETCUEBANNER)
    SetProcessDpiAwarenessContext(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2);
    INITCOMMONCONTROLSEX icc{ sizeof(icc), ICC_STANDARD_CLASSES };
    InitCommonControlsEx(&icc);

    // Single-instance guard: focus existing window instead of spawning duplicate hotkey pollers
    HANDLE hMutex = CreateMutexW(nullptr, TRUE, L"Local\\52KouQing_SingleInstance_Mutex");
    if (GetLastError() == ERROR_ALREADY_EXISTS) {
        if (HWND existing = FindWindowW(L"52KouQing_MainWindowClass", nullptr)) {
            if (IsIconic(existing)) ShowWindow(existing, SW_RESTORE);
            SetForegroundWindow(existing);
        }
        if (hMutex) CloseHandle(hMutex);
        return 0;
    }

    HRESULT hrCo = CoInitializeEx(nullptr, COINIT_APARTMENTTHREADED);

    int exitCode = 0;
    {
        kq::AppWindow app;
        if (app.create(hInst, nCmdShow)) {
            exitCode = app.runMessageLoop();
        } else {
            MessageBoxW(nullptr, L"52KouQing 启动失败：无法初始化 Win32 / Direct2D 窗口。", L"52KouQing", MB_ICONERROR);
            exitCode = 1;
        }
    }

    if (SUCCEEDED(hrCo)) CoUninitialize();
    if (hMutex) CloseHandle(hMutex);
    return exitCode;
}
