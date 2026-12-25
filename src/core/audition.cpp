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

namespace {

double qpcSec() {
    static double invFreq = []() {
        LARGE_INTEGER f{};
        QueryPerformanceFrequency(&f);
        return f.QuadPart > 0 ? (1.0 / static_cast<double>(f.QuadPart)) : 0.0;
    }();
    LARGE_INTEGER c{};
    QueryPerformanceCounter(&c);
    return static_cast<double>(c.QuadPart) * invFreq;
}

inline DWORD midiMsg(uint8_t status, uint8_t d1, uint8_t d2 = 0) {
    return static_cast<DWORD>(status) | (static_cast<DWORD>(d1) << 8) | (static_cast<DWORD>(d2) << 16);
}

// Fallback warm acoustic piano synthesizer via waveOut (if no Windows MIDI synth device exists)
void playWarmPianoFallback(const std::vector<PlanNote>& notes, double totalSec, double spd, std::atomic<bool>& cancel) {
    constexpr int SR = 44100;
    constexpr double TWO_PI = 6.28318530717958647692;
    double renderSec = std::min(90.0, totalSec / spd + 1.2);
    size_t numSamples = static_cast<size_t>(renderSec * SR);
    std::vector<float> mix(numSamples, 0.0f);

    for (const auto& n : notes) {
        double startT = n.startSec / spd;
        if (startT >= renderSec) break;
        double ringT = std::min(2.4, std::max(0.45, (n.durationSec / spd) * 1.45));
        double endT = std::min(renderSec, startT + ringT);
        double freq = 440.0 * std::pow(2.0, (n.midi - 69) / 12.0);
        size_t s0 = static_cast<size_t>(startT * SR);
        size_t s1 = std::min(numSamples, static_cast<size_t>(endT * SR));
        for (size_t i = s0; i < s1; ++i) {
            double t = static_cast<double>(i - s0) / SR;
            double attack = std::min(1.0, t / 0.008);
            // Acoustic piano: higher harmonics decay much faster than fundamental
            double e1 = std::exp(-t * 2.1);
            double e2 = std::exp(-t * 4.2);
            double e3 = std::exp(-t * 7.5);
            double e4 = std::exp(-t * 12.0);
            double ph = TWO_PI * freq * t;
            double sample = 0.64 * e1 * std::sin(ph)
                          + 0.24 * e2 * std::sin(2.0 * ph)
                          + 0.08 * e3 * std::sin(3.0 * ph)
                          + 0.04 * e4 * std::sin(4.0 * ph);
            mix[i] += static_cast<float>(sample * attack * 0.34);
        }
    }

    std::vector<int16_t> pcm(numSamples);
    for (size_t i = 0; i < numSamples; ++i) {
        pcm[i] = static_cast<int16_t>(std::clamp(std::tanh(mix[i]), -1.0f, 1.0f) * 30000.0f);
    }

    WAVEFORMATEX wf{};
    wf.wFormatTag = WAVE_FORMAT_PCM;
    wf.nChannels = 1;
    wf.nSamplesPerSec = SR;
    wf.wBitsPerSample = 16;
    wf.nBlockAlign = 2;
    wf.nAvgBytesPerSec = SR * 2;

    HWAVEOUT hwo = nullptr;
    if (waveOutOpen(&hwo, WAVE_MAPPER, &wf, 0, 0, CALLBACK_NULL) == MMSYSERR_NOERROR) {
        WAVEHDR hdr{};
        hdr.lpData = reinterpret_cast<LPSTR>(pcm.data());
        hdr.dwBufferLength = static_cast<DWORD>(pcm.size() * sizeof(int16_t));
        waveOutPrepareHeader(hwo, &hdr, sizeof(hdr));
        waveOutWrite(hwo, &hdr, sizeof(hdr));
        while (!cancel && (hdr.dwFlags & WHDR_DONE) == 0) Sleep(15);
        if (cancel) waveOutReset(hwo);
        waveOutUnprepareHeader(hwo, &hdr, sizeof(hdr));
        waveOutClose(hwo);
    }
}

} // namespace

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
    cancel_ = false;
    playing_ = true;

    std::lock_guard<std::mutex> lk(mu_);
    worker_ = std::thread([this, notes, totalSec, spd, onFinished = std::move(onFinished)]() {
        HMIDIOUT hmo = nullptr;
        bool openedMidi = (midiOutGetNumDevs() > 0) &&
                          (midiOutOpen(&hmo, MIDI_MAPPER, 0, 0, CALLBACK_NULL) == MMSYSERR_NOERROR);

        if (openedMidi && hmo) {
            timeBeginPeriod(1);
            // Configure Channel 0: Acoustic Grand Piano (Program 0) with concert hall warmth
            midiOutShortMsg(hmo, midiMsg(0xC0, 0));         // Program 0: Acoustic Grand Piano
            midiOutShortMsg(hmo, midiMsg(0xB0, 7, 114));    // Channel Volume
            midiOutShortMsg(hmo, midiMsg(0xB0, 11, 122));   // Expression
            midiOutShortMsg(hmo, midiMsg(0xB0, 91, 56));    // Warm Reverb Depth (MidiShow-like piano hall)
            midiOutShortMsg(hmo, midiMsg(0xB0, 93, 14));    // Subtle Chorus
            midiOutShortMsg(hmo, midiMsg(0xB0, 64, 0));     // Sustain off initially

            // Build sorted MIDI event timeline (NoteOn / NoteOff with natural piano legato overlap)
            struct Ev {
                double timeSec;
                bool isOn;
                uint8_t pitch;
                uint8_t vel;
            };
            std::vector<Ev> evs;
            evs.reserve(notes.size() * 2);

            for (size_t i = 0; i < notes.size(); ++i) {
                const auto& n = notes[i];
                double onT = n.startSec / spd;
                double dur = n.durationSec / spd;
                // Natural piano resonance: sustain slightly past nominal hold for musical phrasing
                double offT = onT + std::max(0.14, dur * 1.12);
                if (i + 1 < notes.size()) {
                    double nextOn = notes[i + 1].startSec / spd;
                    // Avoid re-triggering identical pitch before releasing it
                    if (notes[i + 1].midi == n.midi && offT >= nextOn - 0.015) {
                        offT = std::max(onT + 0.04, nextOn - 0.018);
                    }
                }
                // Expressive gentle velocity curve (softer on rapid runs, fuller on sustained melody notes)
                int vel = (dur >= 0.65) ? 98 : (dur >= 0.35 ? 90 : 82);
                uint8_t p = static_cast<uint8_t>(std::clamp(n.midi, 21, 108));
                evs.push_back({ onT, true, p, static_cast<uint8_t>(vel) });
                evs.push_back({ offT, false, p, 0 });
            }

            std::stable_sort(evs.begin(), evs.end(), [](const Ev& a, const Ev& b) {
                if (std::fabs(a.timeSec - b.timeSec) > 1e-6) return a.timeSec < b.timeSec;
                return !a.isOn && b.isOn; // NoteOff before NoteOn at identical timestamp
            });

            double t0 = qpcSec();
            for (const auto& e : evs) {
                while (!cancel_) {
                    double rem = (t0 + e.timeSec) - qpcSec();
                    if (rem <= 0.001) break;
                    Sleep(rem > 0.015 ? 8 : 1);
                }
                if (cancel_) break;
                if (e.isOn) midiOutShortMsg(hmo, midiMsg(0x90, e.pitch, e.vel));
                else        midiOutShortMsg(hmo, midiMsg(0x80, e.pitch, 0));
            }

            // Let final piano chord decay naturally for 450ms unless cancelled
            if (!cancel_) {
                double tailEnd = qpcSec() + 0.45;
                while (!cancel_ && qpcSec() < tailEnd) Sleep(15);
            }

            // Cleanly silence all notes on exit/cancel
            midiOutShortMsg(hmo, midiMsg(0xB0, 64, 0));   // Sustain pedal up
            midiOutShortMsg(hmo, midiMsg(0xB0, 123, 0));  // All notes off
            midiOutShortMsg(hmo, midiMsg(0xB0, 120, 0));  // All sound off
            midiOutReset(hmo);
            midiOutClose(hmo);
            timeEndPeriod(1);
        } else {
            playWarmPianoFallback(notes, totalSec, spd, cancel_);
        }

        playing_ = false;
        if (onFinished) onFinished();
    });
}

} // namespace kq
