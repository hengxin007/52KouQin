#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <atomic>
#include <functional>
#include <mutex>
#include <string>
#include <thread>
#include <vector>

namespace kq {

enum class HotkeyAction {
    PlayPause,
    Resume,
    Stop
};

struct HotkeyConfig {
    std::string playPause = "F1";
    std::string resume = "F2";
    std::string stop = "F10";
    bool enabled = true;
};

struct HotkeyValidation {
    bool ok = false;
    std::string error;
};

const std::vector<std::string>& supportedHotkeyNames();
int hotkeyNameToVk(const std::string& name);
HotkeyValidation validateHotkeyConfig(const HotkeyConfig& cfg);

class GlobalHotkeyPoller {
public:
    using Callback = std::function<void(HotkeyAction)>;

    GlobalHotkeyPoller() = default;
    ~GlobalHotkeyPoller() { stop(); }

    void start(const HotkeyConfig& cfg, Callback cb);
    void reconfigure(const HotkeyConfig& cfg);
    void stop();

private:
    void loop();

    std::mutex mu_;
    HotkeyConfig cfg_;
    Callback cb_;
    bool prevPlay_ = false;
    bool prevResume_ = false;
    bool prevStop_ = false;
    std::atomic<bool> running_{ false };
    std::thread worker_;
};

} // namespace kq
