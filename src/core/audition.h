#pragma once
#include "jianpu.h"
#include <atomic>
#include <functional>
#include <mutex>
#include <thread>
#include <vector>

namespace kq {

class HarmonicaAudition {
public:
    HarmonicaAudition() = default;
    ~HarmonicaAudition() { stop(); }

    void start(const std::vector<PlanNote>& notes, double totalSec, double speed, std::function<void()> onFinished);
    void stop();
    bool isPlaying() const { return playing_.load(); }

private:
    std::atomic<bool> playing_{ false };
    std::atomic<bool> cancel_{ false };
    std::mutex mu_;
    std::thread worker_;
};

} // namespace kq
