#include "player.h"
#include "utf8.h"
#include <mmsystem.h>
#include <algorithm>
#include <cmath>
#include <sstream>

namespace kq {

namespace {

double qpcNow() {
    static double invFreq = []() {
        LARGE_INTEGER f{};
        QueryPerformanceFrequency(&f);
        return f.QuadPart > 0 ? (1.0 / static_cast<double>(f.QuadPart)) : 0.0;
    }();
    LARGE_INTEGER c{};
    QueryPerformanceCounter(&c);
    return static_cast<double>(c.QuadPart) * invFreq;
}

bool charToScanCode(char ch, WORD& outScan, WORD& outVk) {
    HKL hkl = GetKeyboardLayout(0);
    SHORT vkRes = VkKeyScanExW((WCHAR)(unsigned char)ch, hkl);
    if (vkRes == -1) return false;
    outVk = LOBYTE(vkRes);
    UINT sc = MapVirtualKeyExW(outVk, MAPVK_VK_TO_VSC, hkl);
    if (sc == 0) return false;
    outScan = static_cast<WORD>(sc);
    return true;
}

void sendKeyScan(WORD scan, bool down) {
    INPUT in{};
    in.type = INPUT_KEYBOARD;
    in.ki.wScan = scan;
    in.ki.dwFlags = KEYEVENTF_SCANCODE | (down ? 0 : KEYEVENTF_KEYUP);
    SendInput(1, &in, sizeof(INPUT));
}

void sendMouseButton(MouseMod btn, bool down) {
    INPUT in{};
    in.type = INPUT_MOUSE;
    switch (btn) {
        case MOUSE_LEFT:  in.mi.dwFlags = down ? MOUSEEVENTF_LEFTDOWN   : MOUSEEVENTF_LEFTUP;   break;
        case MOUSE_MID:   in.mi.dwFlags = down ? MOUSEEVENTF_MIDDLEDOWN : MOUSEEVENTF_MIDDLEUP; break;
        case MOUSE_RIGHT: in.mi.dwFlags = down ? MOUSEEVENTF_RIGHTDOWN  : MOUSEEVENTF_RIGHTUP;  break;
        default: return;
    }
    SendInput(1, &in, sizeof(INPUT));
}

struct HeldGuard {
    bool dryRun = false;
    WORD heldScan = 0;
    std::vector<MouseMod> heldMouse;

    void press(uint8_t mouseMask, WORD scan) {
        if (dryRun) return;
        // Order: Mouse modifiers first -> Scale key second
        static constexpr MouseMod ORDER[3] = { MOUSE_LEFT, MOUSE_RIGHT, MOUSE_MID };
        for (auto m : ORDER) {
            if (mouseMask & m) {
                sendMouseButton(m, true);
                heldMouse.push_back(m);
            }
        }
        if (scan != 0) {
            sendKeyScan(scan, true);
            heldScan = scan;
        }
    }

    void releaseAll() {
        if (dryRun) { heldScan = 0; heldMouse.clear(); return; }
        // Order: Scale key first -> Mouse modifiers in reverse order
        if (heldScan != 0) {
            sendKeyScan(heldScan, false);
            heldScan = 0;
        }
        for (auto it = heldMouse.rbegin(); it != heldMouse.rend(); ++it) {
            sendMouseButton(*it, false);
        }
        heldMouse.clear();
    }

    ~HeldGuard() { releaseAll(); }
};

DWORD queryProcessIntegrityRid(HANDLE hProcess) {
    HANDLE hToken = nullptr;
    if (!OpenProcessToken(hProcess, TOKEN_QUERY, &hToken)) return 0;
    DWORD needed = 0;
    GetTokenInformation(hToken, TokenIntegrityLevel, nullptr, 0, &needed);
    DWORD rid = 0;
    if (needed > 0) {
        std::vector<BYTE> buf(needed);
        if (GetTokenInformation(hToken, TokenIntegrityLevel, buf.data(), needed, &needed)) {
            auto* til = reinterpret_cast<TOKEN_MANDATORY_LABEL*>(buf.data());
            if (til && til->Label.Sid) {
                PUCHAR cnt = GetSidSubAuthorityCount(til->Label.Sid);
                if (cnt && *cnt > 0) {
                    rid = *GetSidSubAuthority(til->Label.Sid, *cnt - 1);
                }
            }
        }
    }
    CloseHandle(hToken);
    return rid;
}

std::string integrityLabel(DWORD rid) {
    if (rid >= SECURITY_MANDATORY_SYSTEM_RID) return "System (0x4000)";
    if (rid >= SECURITY_MANDATORY_HIGH_RID) return "High / 管理员 (0x3000)";
    if (rid >= SECURITY_MANDATORY_MEDIUM_RID) return "Medium / 标准用户 (0x2000)";
    if (rid > 0) return "Low (0x1000)";
    return "未知";
}

bool desktopModifierHeld() {
    return ((GetAsyncKeyState(VK_SHIFT) & 0x8000) != 0) ||
           ((GetAsyncKeyState(VK_CONTROL) & 0x8000) != 0) ||
           ((GetAsyncKeyState(VK_MENU) & 0x8000) != 0) ||
           ((GetAsyncKeyState(VK_LWIN) & 0x8000) != 0) ||
           ((GetAsyncKeyState(VK_RWIN) & 0x8000) != 0);
}

std::string getWindowTitleUtf8(HWND hwnd) {
    if (!hwnd) return {};
    wchar_t buf[512]{};
    int n = GetWindowTextW(hwnd, buf, (int)std::size(buf));
    if (n <= 0) return {};
    return wideToUtf8(std::wstring(buf, n));
}

bool containsCaseInsensitive(const std::string& hay, const std::string& needle) {
    if (needle.empty()) return true;
    auto lo = [](std::string s) {
        for (char& c : s) if (c >= 'A' && c <= 'Z') c = (char)(c - 'A' + 'a');
        return s;
    };
    return lo(hay).find(lo(needle)) != std::string::npos;
}

} // namespace

void HarmonicaPlayer::setCallbacks(StateCallback onState, FinishCallback onFinish) {
    std::lock_guard<std::mutex> lk(mu_);
    onState_ = std::move(onState);
    onFinish_ = std::move(onFinish);
}

PlaySnapshot HarmonicaPlayer::snapshot() const {
    std::lock_guard<std::mutex> lk(mu_);
    PlaySnapshot s;
    s.state = state_;
    s.songId = currentSongId_;
    s.countdownLeft = countdownLeft_;
    s.elapsedSec = elapsedSec_;
    s.totalSec = totalSec_;
    s.hasBreakpoint = hasBreakpoint_;
    s.breakpointSec = bpSec_;
    s.statusMessage = statusMsg_;
    return s;
}

void HarmonicaPlayer::emitState() {
    StateCallback cb;
    PlaySnapshot snap;
    {
        std::lock_guard<std::mutex> lk(mu_);
        cb = onState_;
        snap.state = state_;
        snap.songId = currentSongId_;
        snap.countdownLeft = countdownLeft_;
        snap.elapsedSec = elapsedSec_;
        snap.totalSec = totalSec_;
        snap.hasBreakpoint = hasBreakpoint_;
        snap.breakpointSec = bpSec_;
        snap.statusMessage = statusMsg_;
    }
    if (cb) cb(snap);
}

void HarmonicaPlayer::stopAndJoin() {
    stopReq_ = true;
    pauseReq_ = false;
    if (worker_.joinable()) worker_.join();
}

void HarmonicaPlayer::clearBreakpoint() {
    {
        std::lock_guard<std::mutex> lk(mu_);
        hasBreakpoint_ = false;
        bpSongId_.clear();
        bpSec_ = 0.0;
        if (state_ == PlayState::Idle) statusMsg_ = "就绪 · 切入游戏即可演奏";
    }
    emitState();
}

void HarmonicaPlayer::pause() {
    pauseReq_ = true;
}

void HarmonicaPlayer::stop(bool keepBreakpoint, const std::string& reason) {
    {
        std::lock_guard<std::mutex> lk(mu_);
        stopReason_ = reason;
    }
    keepBpOnStop_ = keepBreakpoint;
    stopReq_ = true;
}

bool HarmonicaPlayer::start(const std::string& songId,
                            const std::vector<PlanNote>& plan,
                            double totalDurationSec,
                            double speed,
                            int countdownSec,
                            bool dryRun,
                            const std::string& windowFilter,
                            bool fromBreakpoint) {
    if (plan.empty()) return false;
    stopAndJoin();

    double startAt = 0.0;
    {
        std::lock_guard<std::mutex> lk(mu_);
        if (fromBreakpoint) {
            if (!hasBreakpoint_ || bpSongId_ != songId) {
                statusMsg_ = "当前无断点，请按 F1 从头开始";
                emitState();
                return false;
            }
            startAt = bpSec_;
        } else {
            hasBreakpoint_ = false;
            bpSongId_.clear();
            bpSec_ = 0.0;
        }
        currentSongId_ = songId;
        totalSec_ = totalDurationSec;
        elapsedSec_ = startAt;
        countdownLeft_ = std::max(0, countdownSec);
        state_ = countdownSec > 0 ? PlayState::Countdown : PlayState::Playing;
        statusMsg_ = countdownSec > 0
            ? ("倒计时 " + std::to_string(countdownSec) + " 秒… 请切到游戏")
            : "准备演奏…";
    }

    stopReq_ = false;
    pauseReq_ = false;
    keepBpOnStop_ = true;
    emitState();

    worker_ = std::thread(&HarmonicaPlayer::workerThread, this,
                          songId, plan, totalDurationSec, std::clamp(speed, 0.5, 2.0),
                          std::max(0, countdownSec), dryRun, windowFilter, startAt);
    return true;
}

void HarmonicaPlayer::workerThread(std::string songId,
                                   std::vector<PlanNote> plan,
                                   double totalDurationSec,
                                   double speed,
                                   int countdownSec,
                                   bool dryRun,
                                   std::string windowFilter,
                                   double startAtSec) {
    timeBeginPeriod(1);
    auto endPeriod = [&]() { timeEndPeriod(1); };

    // 1. Countdown phase (interruptible cleanly with zero keys sent)
    if (countdownSec > 0) {
        double cdEnd = qpcNow() + countdownSec;
        int lastShown = countdownSec;
        while (!stopReq_) {
            double rem = cdEnd - qpcNow();
            if (rem <= 0.0) break;
            int secLeft = static_cast<int>(std::ceil(rem));
            if (secLeft != lastShown) {
                lastShown = secLeft;
                {
                    std::lock_guard<std::mutex> lk(mu_);
                    countdownLeft_ = secLeft;
                    statusMsg_ = "倒计时 " + std::to_string(secLeft) + " 秒… 请切到游戏";
                }
                emitState();
            }
            Sleep(15);
        }
        if (stopReq_) {
            {
                std::lock_guard<std::mutex> lk(mu_);
                state_ = PlayState::Idle;
                statusMsg_ = "已取消倒计时，未发出任何按键";
            }
            emitState();
            endPeriod();
            return;
        }
    }

    // 2. Pre-flight guards (Foreground Lock, Optional Window Filter, UIPI, Desktop Modifiers)
    HWND targetHwnd = GetForegroundWindow();
    if (!dryRun) {
        if (!targetHwnd) {
            std::lock_guard<std::mutex> lk(mu_);
            state_ = PlayState::Idle;
            statusMsg_ = "未检测到前台窗口，已停止";
            emitState();
            endPeriod();
            return;
        }
        if (!windowFilter.empty()) {
            std::string title = getWindowTitleUtf8(targetHwnd);
            if (!containsCaseInsensitive(title, windowFilter)) {
                std::lock_guard<std::mutex> lk(mu_);
                state_ = PlayState::Idle;
                statusMsg_ = "前台窗口不匹配 \"" + windowFilter + "\"，已取消发键";
                emitState();
                endPeriod();
                return;
            }
        }
        // UIPI check
        DWORD targetPid = 0;
        GetWindowThreadProcessId(targetHwnd, &targetPid);
        DWORD selfRid = queryProcessIntegrityRid(GetCurrentProcess());
        if (targetPid != 0 && targetPid != GetCurrentProcessId()) {
            HANDLE hTarget = OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, FALSE, targetPid);
            if (!hTarget) {
                if (GetLastError() == ERROR_ACCESS_DENIED && selfRid < SECURITY_MANDATORY_HIGH_RID) {
                    std::lock_guard<std::mutex> lk(mu_);
                    state_ = PlayState::Idle;
                    statusMsg_ = "权限不足(UIPI)：目标以管理员运行，请右键以管理员运行 52KouQing";
                    emitState();
                    endPeriod();
                    return;
                }
            } else {
                DWORD targetRid = queryProcessIntegrityRid(hTarget);
                CloseHandle(hTarget);
                if (targetRid > selfRid && targetRid >= SECURITY_MANDATORY_HIGH_RID) {
                    std::lock_guard<std::mutex> lk(mu_);
                    state_ = PlayState::Idle;
                    statusMsg_ = "权限不足(UIPI)：请右键以管理员身份运行 52KouQing";
                    emitState();
                    endPeriod();
                    return;
                }
            }
        }
        // Desktop modifier guard
        if (desktopModifierHeld()) {
            std::lock_guard<std::mutex> lk(mu_);
            state_ = PlayState::Idle;
            statusMsg_ = "检测到 Shift/Ctrl/Alt/Win 正被按住，已保护性取消";
            emitState();
            endPeriod();
            return;
        }
    }

    // Pre-resolve scan codes
    std::vector<WORD> scanCodes(plan.size(), 0);
    if (!dryRun) {
        for (size_t i = 0; i < plan.size(); ++i) {
            WORD sc = 0, vk = 0;
            if (!charToScanCode(plan[i].keyChar, sc, vk)) {
                std::lock_guard<std::mutex> lk(mu_);
                state_ = PlayState::Idle;
                statusMsg_ = std::string("键盘布局无法映射按键：") + plan[i].keyChar;
                emitState();
                endPeriod();
                return;
            }
            scanCodes[i] = sc;
        }
    }

    {
        std::lock_guard<std::mutex> lk(mu_);
        state_ = PlayState::Playing;
        statusMsg_ = dryRun ? "演练演奏中（不发键）" : "正在自动演奏 · 前台守卫开启";
    }
    emitState();

    // 3. Timed Playback Loop
    HeldGuard held;
    held.dryRun = dryRun;

    double wallStart = qpcNow();
    double lastUiEmit = wallStart;
    bool completedNaturally = true;
    constexpr double MAX_NOTE_LATENESS_SEC = 0.25;

    auto waitUntilSongTime = [&](double targetSongSec, bool releaseOnInterrupt) -> bool {
        while (true) {
            if (stopReq_ || pauseReq_) {
                if (releaseOnInterrupt) held.releaseAll();
                return false;
            }
            if (!dryRun && GetForegroundWindow() != targetHwnd) {
                if (releaseOnInterrupt) held.releaseAll();
                {
                    std::lock_guard<std::mutex> lk(mu_);
                    stopReason_ = "前台窗口切换，已自动停止并释放按键";
                }
                keepBpOnStop_ = true;
                stopReq_ = true;
                return false;
            }

            double now = qpcNow();
            double curSongSec = startAtSec + (now - wallStart) * speed;
            if (now - lastUiEmit >= 0.06) {
                lastUiEmit = now;
                {
                    std::lock_guard<std::mutex> lk(mu_);
                    elapsedSec_ = std::min(totalDurationSec, curSongSec);
                }
                emitState();
            }

            double remWall = (targetSongSec - curSongSec) / speed;
            if (remWall <= 0.001) return true;
            Sleep(remWall > 0.015 ? 8 : 1);
        }
    };

    for (size_t i = 0; i < plan.size(); ++i) {
        const auto& n = plan[i];
        if (n.startSec + n.holdSec <= startAtSec + 0.005) continue;

        double noteStart = std::max(startAtSec, n.startSec);
        if (!waitUntilSongTime(noteStart, true)) {
            completedNaturally = false;
            break;
        }

        // Lateness guard
        double nowSong = startAtSec + (qpcNow() - wallStart) * speed;
        if (nowSong - noteStart > MAX_NOTE_LATENESS_SEC) {
            held.releaseAll();
            {
                std::lock_guard<std::mutex> lk(mu_);
                stopReason_ = "系统卡顿迟滞超过 0.25s，已保护性停止";
            }
            keepBpOnStop_ = true;
            stopReq_ = true;
            completedNaturally = false;
            break;
        }

        held.press(n.mouseMask, scanCodes[i]);
        double noteEnd = n.startSec + n.holdSec;
        if (!waitUntilSongTime(noteEnd, true)) {
            completedNaturally = false;
            break;
        }
        held.releaseAll();
    }

    if (completedNaturally && totalDurationSec > startAtSec) {
        waitUntilSongTime(totalDurationSec, true);
    }

    held.releaseAll();

    double finalSongSec = std::min(totalDurationSec, startAtSec + (qpcNow() - wallStart) * speed);
    FinishCallback finishCb;
    {
        std::lock_guard<std::mutex> lk(mu_);
        finishCb = onFinish_;
        if (pauseReq_) {
            state_ = PlayState::Paused;
            elapsedSec_ = finalSongSec;
            hasBreakpoint_ = true;
            bpSongId_ = songId;
            bpSec_ = finalSongSec;
            statusMsg_ = "已暂停于 " + formatDurationMMSS(finalSongSec / speed) + "（已立即松键）";
            completedNaturally = false;
        } else if (!completedNaturally || stopReq_) {
            state_ = PlayState::Idle;
            if (keepBpOnStop_ && finalSongSec > 0.1 && finalSongSec < totalDurationSec - 0.1) {
                hasBreakpoint_ = true;
                bpSongId_ = songId;
                bpSec_ = finalSongSec;
                elapsedSec_ = finalSongSec;
                statusMsg_ = stopReason_.empty() ? "已停止（可按 F2 续播）" : stopReason_;
            } else {
                hasBreakpoint_ = false;
                elapsedSec_ = 0.0;
                statusMsg_ = stopReason_.empty() ? "已停止" : stopReason_;
            }
            completedNaturally = false;
        } else {
            state_ = PlayState::Idle;
            hasBreakpoint_ = false;
            elapsedSec_ = 0.0;
            statusMsg_ = "演奏完成，全部按键已安全释放";
        }
    }

    emitState();
    endPeriod();
    if (finishCb) finishCb(completedNaturally);
}

DiagReport HarmonicaPlayer::runDiagnostics() {
    DiagReport r;
    std::ostringstream scStream;
    bool allOk = true;
    for (char c : DEFAULT_SCALE_KEYS) {
        WORD sc = 0, vk = 0;
        if (!charToScanCode(c, sc, vk)) {
            allOk = false;
            scStream << c << "(失败) ";
        }
    }
    r.scanCodesOk = allOk;
    r.scanCodeDetail = allOk ? "0x2C – 0x33 全部就绪" : ("异常: " + scStream.str());
    r.selfIntegrityRid = queryProcessIntegrityRid(GetCurrentProcess());
    r.selfIntegrityLabel = integrityLabel(r.selfIntegrityRid);
    r.isAdmin = r.selfIntegrityRid >= SECURITY_MANDATORY_HIGH_RID;
    r.foregroundTitle = getWindowTitleUtf8(GetForegroundWindow());
    return r;
}

std::string HarmonicaPlayer::runLoopbackSelftest() {
    std::ostringstream log;
    log << "=== 52KouQing SendInput 环回自检 ===\n";
    log << "结构体尺寸: INPUT=" << sizeof(INPUT) << " KEYBDINPUT=" << sizeof(KEYBDINPUT)
        << " MOUSEINPUT=" << sizeof(MOUSEINPUT) << "\n";

    // Create a clean temporary self-test window to receive keys safely
    WNDCLASSW wc{};
    wc.lpfnWndProc = DefWindowProcW;
    wc.hInstance = GetModuleHandleW(nullptr);
    wc.lpszClassName = L"52KouQing_Selftest_Wnd";
    RegisterClassW(&wc);

    HWND testWnd = CreateWindowExW(WS_EX_TOPMOST, wc.lpszClassName, L"52KouQing Selftest",
                                   WS_POPUP | WS_VISIBLE, 80, 80, 220, 120, nullptr, nullptr, wc.hInstance, nullptr);
    if (!testWnd) {
        log << "FAIL: 无法创建自检窗口\n";
        return log.str();
    }

    SetForegroundWindow(testWnd);
    Sleep(80);
    if (GetForegroundWindow() != testWnd) {
        DestroyWindow(testWnd);
        log << "SKIP: 当前前台窗口拒绝交出焦点，未发送任何模拟输入。\n";
        return log.str();
    }

    WORD scZ = 0, vkZ = 0;
    WORD scComma = 0, vkComma = 0;
    bool okMap = charToScanCode('Z', scZ, vkZ) && charToScanCode(',', scComma, vkComma);
    if (!okMap) {
        DestroyWindow(testWnd);
        log << "FAIL: 当前键盘布局无法解析 Z 或 ,\n";
        return log.str();
    }

    auto verifyKey = [&](const char* name, WORD sc, WORD vk) -> bool {
        sendKeyScan(sc, true);
        Sleep(25);
        bool downSeen = (GetAsyncKeyState(vk) & 0x8000) != 0;
        sendKeyScan(sc, false);
        Sleep(25);
        bool upSeen = (GetAsyncKeyState(vk) & 0x8000) == 0;
        log << "  键 " << name << " (scan=0x" << std::hex << sc << std::dec << "): "
            << (downSeen ? "按下✓ " : "按下✕ ") << (upSeen ? "释放✓" : "释放✕") << "\n";
        return downSeen && upSeen;
    };

    bool pass1 = verifyKey("Z", scZ, vkZ);
    bool pass2 = verifyKey(",", scComma, vkComma);

    DestroyWindow(testWnd);

    if (pass1 && pass2) {
        log << "PASS: SendInput → GetAsyncKeyState 环回验证通过，按键零残留 ✓";
    } else {
        log << "WARN: 部分按键状态未观测到，可能被安全策略拦截。";
    }
    return log.str();
}

} // namespace kq
