#include "audition.h"
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <mmsystem.h>
#include <algorithm>
#include <cmath>
#include <cstdint>

namespace kq {

void HarmonicaAudition::stop() {
    cancel_ = true;
    std::thread toJoin;
    {
        std::lock_guard<std::mutex> lk(mu_);
        if (worker_.joinable()) toJoin = std::move(worker_);
    }
    if (toJoin.joinable()) toJoin.join();
    playing_ = false;
}

void HarmonicaAudition::start(const std::vector<PlanNote>& notes, double totalSec, double speed, std::function<void()> onFinished) {
    stop();
    if (notes.empty()) return;

    double spd = std::clamp(speed, 0.5, 2.0);
    // Synthesize warm reed-harmonica 44.1kHz mono 16-bit PCM into a single buffer (capped cleanly at 90s)
    constexpr int SR = 44100;
    double renderSec = std::min(90.0, totalSec / spd + 0.25);
    size_t numSamples = static_cast<size_t>(renderSec * SR);
    std::vector<float> mix(numSamples, 0.0f);

    constexpr double TWO_PI = 6.28318530717958647692;
    for (const auto& n : notes) {
        double startT = n.startSec / spd;
        if (startT >= renderSec) break;
        double holdT = std::max(0.05, n.holdSec / spd);
        double endT = std::min(renderSec, startT + holdT + 0.045);

        double freq = 440.0 * std::pow(2.0, (n.midi - 69) / 12.0);
        size_t s0 = static_cast<size_t>(startT * SR);
        size_t s1 = std::min(numSamples, static_cast<size_t>(endT * SR));
        size_t len = (s1 > s0) ? (s1 - s0) : 0;
        if (len == 0) continue;

        double attack = 0.022;
        double release = 0.045;
        double totalNote = (double)len / SR;

        for (size_t i = 0; i < len; ++i) {
            double t = (double)i / SR;
            double env = 1.0;
            if (t < attack) env = t / attack;
            else if (t > totalNote - release) env = std::max(0.0, (totalNote - t) / release);

            // Warm free-reed harmonica timbre: fundamental + gentle 2nd/3rd/5th harmonics + tiny vibrato
            double vib = 1.0 + 0.0022 * std::sin(TWO_PI * 5.2 * t);
            double ph = TWO_PI * freq * vib * t;
            double wave = 0.62 * std::sin(ph)
                        + 0.22 * std::sin(2.0 * ph)
                        + 0.11 * std::sin(3.0 * ph)
                        + 0.05 * std::sin(5.0 * ph);
            mix[s0 + i] += static_cast<float>(wave * env * 0.28);
        }
    }

    // Soft limiter -> 16-bit PCM
    auto pcm = std::make_shared<std::vector<int16_t>>(numSamples);
    for (size_t i = 0; i < numSamples; ++i) {
        float x = std::tanh(mix[i]);
        (*pcm)[i] = static_cast<int16_t>(std::clamp(x, -1.0f, 1.0f) * 30000.0f);
    }

    cancel_ = false;
    playing_ = true;

    std::lock_guard<std::mutex> lk(mu_);
    worker_ = std::thread([this, pcm, onFinished = std::move(onFinished)]() {
        WAVEFORMATEX wf{};
        wf.wFormatTag = WAVE_FORMAT_PCM;
        wf.nChannels = 1;
        wf.nSamplesPerSec = 44100;
        wf.wBitsPerSample = 16;
        wf.nBlockAlign = 2;
        wf.nAvgBytesPerSec = 44100 * 2;

        HWAVEOUT hwo = nullptr;
        if (waveOutOpen(&hwo, WAVE_MAPPER, &wf, 0, 0, CALLBACK_NULL) == MMSYSERR_NOERROR) {
            WAVEHDR hdr{};
            hdr.lpData = reinterpret_cast<LPSTR>(pcm->data());
            hdr.dwBufferLength = static_cast<DWORD>(pcm->size() * sizeof(int16_t));
            waveOutPrepareHeader(hwo, &hdr, sizeof(hdr));
            waveOutWrite(hwo, &hdr, sizeof(hdr));

            while (!cancel_ && (hdr.dwFlags & WHDR_DONE) == 0) {
                Sleep(15);
            }
            if (cancel_) waveOutReset(hwo);
            waveOutUnprepareHeader(hwo, &hdr, sizeof(hdr));
            waveOutClose(hwo);
        }

        playing_ = false;
        if (onFinished) onFinished();
    });
}

} // namespace kq
