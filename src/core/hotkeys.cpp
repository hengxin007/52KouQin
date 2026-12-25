#include "hotkeys.h"
#include <map>

namespace kq {

const std::vector<std::string>& supportedHotkeyNames() {
    static const std::vector<std::string> NAMES = {
        "F1","F2","F3","F4","F5","F6","F7","F8","F9","F10","F11","F12","Esc"
    };
    return NAMES;
}

int hotkeyNameToVk(const std::string& name) {
    if (name == "Esc") return VK_ESCAPE;
    if (name.size() >= 2 && name[0] == 'F') {
        int n = std::atoi(name.c_str() + 1);
        if (n >= 1 && n <= 12) return VK_F1 + (n - 1);
    }
    return 0;
}

HotkeyValidation validateHotkeyConfig(const HotkeyConfig& cfg) {
    HotkeyValidation res;
    struct Item { const char* label; std::string key; };
    Item items[3] = {
        { "开始 / 暂停", cfg.playPause },
        { "断点继续", cfg.resume },
        { "紧急停止", cfg.stop },
    };
    std::map<std::string, const char*> seen;
    for (const auto& it : items) {
        if (hotkeyNameToVk(it.key) == 0) {
            res.error = std::string("「") + it.label + "」绑定了不支持的按键：" + it.key;
            return res;
        }
        auto f = seen.find(it.key);
        if (f != seen.end()) {
            res.error = std::string("热键冲突：「") + f->second + "」与「" + it.label + "」不能同时绑定 " + it.key;
            return res;
        }
        seen[it.key] = it.label;
    }
    res.ok = true;
    return res;
}

void GlobalHotkeyPoller::start(const HotkeyConfig& cfg, Callback cb) {
    stop();
    {
        std::lock_guard<std::mutex> lk(mu_);
        cfg_ = cfg;
        cb_ = std::move(cb);
        prevPlay_ = true;   // prevent spurious trigger if already held on launch
        prevResume_ = true;
        prevStop_ = true;
    }
    running_ = true;
    worker_ = std::thread(&GlobalHotkeyPoller::loop, this);
}

void GlobalHotkeyPoller::reconfigure(const HotkeyConfig& cfg) {
    std::lock_guard<std::mutex> lk(mu_);
    cfg_ = cfg;
    // Reset edge states so currently held keys do not misfire after rebinding
    int vkP = hotkeyNameToVk(cfg.playPause);
    int vkR = hotkeyNameToVk(cfg.resume);
    int vkS = hotkeyNameToVk(cfg.stop);
    prevPlay_ = vkP ? ((GetAsyncKeyState(vkP) & 0x8000) != 0) : false;
    prevResume_ = vkR ? ((GetAsyncKeyState(vkR) & 0x8000) != 0) : false;
    prevStop_ = vkS ? ((GetAsyncKeyState(vkS) & 0x8000) != 0) : false;
}

void GlobalHotkeyPoller::stop() {
    running_ = false;
    if (worker_.joinable()) worker_.join();
}

void GlobalHotkeyPoller::loop() {
    while (running_) {
        HotkeyAction fired{};
        bool hasFire = false;
        Callback cbCopy;

        {
            std::lock_guard<std::mutex> lk(mu_);
            if (cfg_.enabled && cb_) {
                int vkP = hotkeyNameToVk(cfg_.playPause);
                int vkR = hotkeyNameToVk(cfg_.resume);
                int vkS = hotkeyNameToVk(cfg_.stop);

                bool curP = vkP ? ((GetAsyncKeyState(vkP) & 0x8000) != 0) : false;
                bool curR = vkR ? ((GetAsyncKeyState(vkR) & 0x8000) != 0) : false;
                bool curS = vkS ? ((GetAsyncKeyState(vkS) & 0x8000) != 0) : false;

                if (curS && !prevStop_) { fired = HotkeyAction::Stop; hasFire = true; cbCopy = cb_; }
                else if (curP && !prevPlay_) { fired = HotkeyAction::PlayPause; hasFire = true; cbCopy = cb_; }
                else if (curR && !prevResume_) { fired = HotkeyAction::Resume; hasFire = true; cbCopy = cb_; }

                prevPlay_ = curP;
                prevResume_ = curR;
                prevStop_ = curS;
            }
        }

        if (hasFire && cbCopy) cbCopy(fired);
        Sleep(20);
    }
}

} // namespace kq
