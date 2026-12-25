#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include "jianpu.h"
#include <atomic>
#include <functional>
#include <mutex>
#include <string>
#include <thread>
#include <vector>

namespace kq {

enum class PlayState {
    Idle,
    Countdown,
    Playing,
    Paused
};

struct PlaySnapshot {
    PlayState state = PlayState::Idle;
    std::string songId;
    int countdownLeft = 0;
    double elapsedSec = 0.0;
    double totalSec = 0.0;
    bool hasBreakpoint = false;
    double breakpointSec = 0.0;
    std::string statusMessage;
};

struct DiagReport {
    bool scanCodesOk = false;
    std::string scanCodeDetail;
    DWORD selfIntegrityRid = 0;
    std::string selfIntegrityLabel;
    bool isAdmin = false;
    std::string foregroundTitle;
};

class HarmonicaPlayer {
public:
    using StateCallback = std::function<void(const PlaySnapshot&)>;
    using FinishCallback = std::function<void(bool completedNaturally)>;

    HarmonicaPlayer() = default;
    ~HarmonicaPlayer() { stopAndJoin(); }

    void setCallbacks(StateCallback onState, FinishCallback onFinish);

    bool start(const std::string& songId,
               const std::vector<PlanNote>& plan,
               double totalDurationSec,
               double speed,
               int countdownSec,
               bool dryRun,
               const std::string& windowFilter,
               bool fromBreakpoint);

    void pause();
    void stop(bool keepBreakpoint = true, const std::string& reason = "已停止并释放所有按键");
    void clearBreakpoint();
    void stopAndJoin();

    PlaySnapshot snapshot() const;

    static DiagReport runDiagnostics();
    static std::string runLoopbackSelftest();

private:
    void workerThread(std::string songId,
                      std::vector<PlanNote> plan,
                      double totalDurationSec,
                      double speed,
                      int countdownSec,
                      bool dryRun,
                      std::string windowFilter,
                      double startAtSec);

    void emitState();

    mutable std::mutex mu_;
    StateCallback onState_;
    FinishCallback onFinish_;

    PlayState state_ = PlayState::Idle;
    std::string currentSongId_;
    int countdownLeft_ = 0;
    double elapsedSec_ = 0.0;
    double totalSec_ = 0.0;
    bool hasBreakpoint_ = false;
    std::string bpSongId_;
    double bpSec_ = 0.0;
    std::string statusMsg_ = "就绪 · 切入游戏即可演奏";

    std::atomic<bool> stopReq_{ false };
    std::atomic<bool> pauseReq_{ false };
    std::atomic<bool> keepBpOnStop_{ true };
    std::string stopReason_;
    std::thread worker_;
};

} // namespace kq
