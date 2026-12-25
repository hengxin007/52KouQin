#pragma once
#include <array>
#include <cstdint>
#include <string>
#include <vector>

namespace kq {

enum MouseMod : uint8_t {
    MOUSE_NONE  = 0,
    MOUSE_LEFT  = 1 << 0, // 降八度
    MOUSE_MID   = 1 << 1, // 升半音
    MOUSE_RIGHT = 1 << 2, // 升八度
};

struct Song {
    std::string id;
    std::string title;
    std::string tonic = "C";
    int octave = 5;
    int bpm = 110;
    int transpose = 0;
    bool halfStep = true;
    std::string score;
    std::string sourcePath; // empty if stored in library.json
};

struct PlanNote {
    int index = 0;
    double startSec = 0.0;
    double durationSec = 0.0;
    double holdSec = 0.0;
    std::string token;
    int midi = 60;
    char keyChar = 'Z';     // Z X C V B N M ,
    uint8_t mouseMask = 0;  // bitmask of MouseMod
};

struct RenderResult {
    bool ok = false;
    std::string error;
    std::vector<PlanNote> notes;
    double totalDurationSec = 0.0;
    int lowCount = 0;
    int sharpCount = 0;
    int highCount = 0;
};

struct HeaderInfo {
    std::string title;
    int bpm = 0;
};

constexpr std::array<char, 8> DEFAULT_SCALE_KEYS = { 'Z', 'X', 'C', 'V', 'B', 'N', 'M', ',' };

int tonicToSemitone(const std::string& tonic);
HeaderInfo extractHeader(const std::string& scoreText);
RenderResult renderSongPlan(const Song& song, int extraTranspose = 0, bool allowHalfStep = true,
                            const std::array<char, 8>& scaleKeys = DEFAULT_SCALE_KEYS);
std::string formatDurationMMSS(double sec);

} // namespace kq
