#include "midi.h"
#include "utf8.h"
#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <map>
#include <sstream>
#include <vector>

namespace kq {

namespace {

struct MidiNote {
    uint64_t startTick = 0;
    uint64_t endTick = 0;
    int pitch = 60;
    int channel = 0;
    int track = 0;
};

struct ByteReader {
    const uint8_t* p = nullptr;
    size_t len = 0;
    size_t pos = 0;

    bool has(size_t n) const { return pos + n <= len; }
    uint8_t u8() { return has(1) ? p[pos++] : 0; }
    uint16_t u16() {
        uint16_t hi = u8();
        uint16_t lo = u8();
        return (uint16_t)((hi << 8) | lo);
    }
    uint32_t u32() {
        uint32_t a = u8(), b = u8(), c = u8(), d = u8();
        return (a << 24) | (b << 16) | (c << 8) | d;
    }
    uint32_t vlq() {
        uint32_t v = 0;
        for (int i = 0; i < 4 && has(1); ++i) {
            uint8_t b = u8();
            v = (v << 7) | (b & 0x7F);
            if ((b & 0x80) == 0) break;
        }
        return v;
    }
};

std::string midiSemitoneToToken(int relSemi) {
    // Clamp into [-12, +24] by folding octaves cleanly
    while (relSemi < -12) relSemi += 12;
    while (relSemi > 24) relSemi -= 12;

    std::string prefix;
    int s = relSemi;
    if (s < 0) {
        prefix = "_";
        s += 12;
    } else if (s >= 12) {
        prefix = "^";
        s -= 12;
        if (s >= 12) s -= 12;
    }

    static const char* NAMES[12] = {
        "1", "#1", "2", "#2", "3", "4", "#4", "5", "#5", "6", "#6", "7"
    };
    return prefix + NAMES[s % 12];
}

std::string formatBeatsSuffix(double beats) {
    // Quantize nicely to 1/4 beat steps (0.25)
    double q = std::max(0.25, std::round(beats * 4.0) / 4.0);
    if (q > 8.0) q = 8.0;
    if (std::fabs(q - 1.0) < 0.01) return "";
    if (std::fabs(q - 0.5) < 0.01) return ":1/2";
    if (std::fabs(q - 0.25) < 0.01) return ":1/4";
    if (std::fabs(q - 0.75) < 0.01) return ":3/4";
    if (std::fabs(q - std::round(q)) < 0.01) return ":" + std::to_string((int)std::llround(q));
    char buf[32];
    snprintf(buf, sizeof(buf), ":%.2f", q);
    std::string s = buf;
    while (s.size() > 2 && s.back() == '0') s.pop_back();
    return s;
}

} // namespace

MidiImportResult importMidiBytes(const std::string& bytes, const std::string& fallbackTitle) {
    MidiImportResult res;
    if (bytes.size() < 14 || memcmp(bytes.data(), "MThd", 4) != 0) {
        res.error = "不是有效的 Standard MIDI (.mid) 文件";
        return res;
    }

    ByteReader r{ reinterpret_cast<const uint8_t*>(bytes.data()), bytes.size(), 4 };
    uint32_t hdrLen = r.u32();
    if (hdrLen < 6 || !r.has(hdrLen)) {
        res.error = "MIDI 文件头损坏";
        return res;
    }
    uint16_t format = r.u16();
    uint16_t numTracks = r.u16();
    uint16_t division = r.u16();
    (void)format;
    if (hdrLen > 6) r.pos += (hdrLen - 6);

    if ((division & 0x8000) != 0 || division == 0) {
        res.error = "暂不支持 SMPTE 时间码格式的 MIDI 文件";
        return res;
    }
    double ticksPerBeat = static_cast<double>(division);
    double detectedBpm = 110.0;
    bool tempoFound = false;

    std::vector<MidiNote> allNotes;

    for (int t = 0; t < numTracks && r.has(8); ++t) {
        if (memcmp(r.p + r.pos, "MTrk", 4) != 0) break;
        r.pos += 4;
        uint32_t trkLen = r.u32();
        size_t trkEnd = std::min(r.len, r.pos + trkLen);

        uint64_t tick = 0;
        uint8_t runningStatus = 0;
        std::map<int, std::pair<uint64_t, int>> activeNotes; // (ch*128 + pitch) -> (startTick, ch)

        while (r.pos < trkEnd) {
            tick += r.vlq();
            if (r.pos >= trkEnd) break;
            uint8_t status = r.p[r.pos];
            if (status & 0x80) {
                r.pos++;
                if (status < 0xF0) runningStatus = status;
            } else {
                status = runningStatus;
            }

            if (status == 0xFF) { // Meta event
                uint8_t type = r.u8();
                uint32_t mlen = r.vlq();
                if (type == 0x51 && mlen == 3 && r.has(3) && !tempoFound) {
                    uint32_t usPerBeat = ((uint32_t)r.p[r.pos] << 16) | ((uint32_t)r.p[r.pos + 1] << 8) | r.p[r.pos + 2];
                    if (usPerBeat > 0) {
                        detectedBpm = std::clamp(60000000.0 / usPerBeat, 40.0, 220.0);
                        tempoFound = true;
                    }
                }
                r.pos = std::min(trkEnd, r.pos + mlen);
            } else if (status == 0xF0 || status == 0xF7) { // SysEx
                uint32_t slen = r.vlq();
                r.pos = std::min(trkEnd, r.pos + slen);
            } else {
                uint8_t kind = status & 0xF0;
                int ch = status & 0x0F;
                if (kind == 0x90 || kind == 0x80) {
                    uint8_t pitch = r.u8();
                    uint8_t vel = r.u8();
                    int key = ch * 128 + pitch;
                    if (kind == 0x90 && vel > 0) {
                        if (ch != 9) { // Skip GM drums channel
                            activeNotes[key] = { tick, ch };
                        }
                    } else {
                        auto it = activeNotes.find(key);
                        if (it != activeNotes.end()) {
                            if (tick > it->second.first) {
                                allNotes.push_back({ it->second.first, tick, pitch, ch, t });
                            }
                            activeNotes.erase(it);
                        }
                    }
                } else if (kind == 0xC0 || kind == 0xD0) {
                    r.u8();
                } else if (kind == 0xA0 || kind == 0xB0 || kind == 0xE0) {
                    r.u8(); r.u8();
                }
            }
        }
        r.pos = trkEnd;
    }

    if (allNotes.empty()) {
        res.error = "MIDI 中未找到可演奏的旋律音符";
        return res;
    }

    // Choose best melody track: highest score combining note count & higher median pitch
    std::map<int, std::vector<MidiNote>> byTrack;
    for (const auto& n : allNotes) byTrack[n.track].push_back(n);

    int bestTrack = byTrack.begin()->first;
    double bestScore = -1e9;
    for (const auto& kv : byTrack) {
        if (kv.second.size() < 4 && byTrack.size() > 1) continue;
        double sumPitch = 0;
        for (const auto& n : kv.second) sumPitch += n.pitch;
        double avgPitch = sumPitch / kv.second.size();
        double score = avgPitch * 1.6 + std::min<double>((double)kv.second.size(), 400.0) * 0.25;
        if (score > bestScore) { bestScore = score; bestTrack = kv.first; }
    }

    auto notes = byTrack[bestTrack];
    std::sort(notes.begin(), notes.end(), [](const MidiNote& a, const MidiNote& b) {
        if (a.startTick != b.startTick) return a.startTick < b.startTick;
        return a.pitch > b.pitch; // top melody voice first
    });

    // Collapse simultaneous chords into monophonic top melody line
    std::vector<MidiNote> mono;
    for (const auto& n : notes) {
        if (!mono.empty() && n.startTick <= mono.back().startTick + (uint64_t)(ticksPerBeat * 0.08)) {
            if (n.pitch > mono.back().pitch) mono.back() = n;
            continue;
        }
        mono.push_back(n);
    }

    // Limit extremely long MIDI tracks cleanly so UI stays instant
    if (mono.size() > 1600) mono.resize(1600);

    // Choose center octave C_base closest to median pitch
    std::vector<int> pitches;
    pitches.reserve(mono.size());
    for (const auto& n : mono) pitches.push_back(n.pitch);
    std::sort(pitches.begin(), pitches.end());
    int medianPitch = pitches[pitches.size() / 2];
    int bestOctave = std::clamp((medianPitch / 12) - 1, 3, 6);
    int baseMidi = (bestOctave + 1) * 12; // C of bestOctave

    // Emit clean Jianpu score
    std::ostringstream oss;
    oss << "// " << fallbackTitle << " · " << (int)std::llround(detectedBpm) << " BPM\n";
    uint64_t cursor = mono.front().startTick;
    int col = 0;
    for (size_t i = 0; i < mono.size(); ++i) {
        const auto& n = mono[i];
        if (n.startTick > cursor) {
            double restBeats = (double)(n.startTick - cursor) / ticksPerBeat;
            if (restBeats >= 0.25) {
                oss << "0" << formatBeatsSuffix(restBeats) << " ";
                if (++col % 12 == 0) oss << "\n";
            }
        }
        uint64_t nextStart = (i + 1 < mono.size()) ? mono[i + 1].startTick : n.endTick;
        uint64_t stepEnd = std::max(n.startTick + 1, std::min(n.endTick, nextStart > n.startTick ? nextStart : n.endTick));
        double noteBeats = (double)(stepEnd - n.startTick) / ticksPerBeat;
        if (i + 1 < mono.size() && nextStart > stepEnd) {
            double gapBeats = (double)(nextStart - stepEnd) / ticksPerBeat;
            if (gapBeats < 0.25) {
                noteBeats = (double)(nextStart - n.startTick) / ticksPerBeat;
                stepEnd = nextStart;
            }
        }
        oss << midiSemitoneToToken(n.pitch - baseMidi) << formatBeatsSuffix(noteBeats) << " ";
        if (++col % 12 == 0) oss << "\n";
        cursor = stepEnd;
    }

    Song song;
    song.title = fallbackTitle;
    song.tonic = "C";
    song.octave = bestOctave;
    song.bpm = (int)std::llround(detectedBpm);
    song.transpose = 0;
    song.halfStep = true;
    song.score = oss.str();

    auto check = renderSongPlan(song, 0, true);
    if (!check.ok) {
        res.error = "MIDI 转换后校验失败：" + check.error;
        return res;
    }

    res.ok = true;
    res.song = std::move(song);
    return res;
}

MidiImportResult importMidiFile(const std::filesystem::path& path) {
    MidiImportResult res;
    std::string bytes;
    if (!readFileBytes(path, bytes)) {
        res.error = "无法读取 MIDI 文件";
        return res;
    }
    std::string title = wideToUtf8(path.stem().wstring());
    if (title.empty()) title = "导入的 MIDI 曲目";
    res = importMidiBytes(bytes, title);
    if (res.ok) res.song.sourcePath = wideToUtf8(path.wstring());
    return res;
}

} // namespace kq
