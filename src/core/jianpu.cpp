#include "jianpu.h"
#include <algorithm>
#include <cmath>
#include <cstdio>
#include <sstream>

namespace kq {

int tonicToSemitone(const std::string& tonic) {
    if (tonic == "C") return 0;
    if (tonic == "C#" || tonic == "Db") return 1;
    if (tonic == "D") return 2;
    if (tonic == "D#" || tonic == "Eb") return 3;
    if (tonic == "E") return 4;
    if (tonic == "F") return 5;
    if (tonic == "F#" || tonic == "Gb") return 6;
    if (tonic == "G") return 7;
    if (tonic == "G#" || tonic == "Ab") return 8;
    if (tonic == "A") return 9;
    if (tonic == "A#" || tonic == "Bb") return 10;
    if (tonic == "B") return 11;
    return 0;
}

static std::string trimStr(const std::string& s) {
    size_t a = 0;
    while (a < s.size() && (unsigned char)s[a] <= ' ') a++;
    size_t b = s.size();
    while (b > a && (unsigned char)s[b - 1] <= ' ') b--;
    return s.substr(a, b - a);
}

HeaderInfo extractHeader(const std::string& scoreText) {
    HeaderInfo info;
    std::istringstream iss(scoreText);
    std::string line;
    while (std::getline(iss, line)) {
        std::string t = trimStr(line);
        if (t.empty()) continue;
        if (t.size() < 2 || t[0] != '/' || t[1] != '/') break;
        std::string body = trimStr(t.substr(2));

        // Detect "<num> BPM"
        for (size_t i = 0; i < body.size(); ++i) {
            if (body[i] >= '0' && body[i] <= '9') {
                size_t j = i;
                while (j < body.size() && body[j] >= '0' && body[j] <= '9') j++;
                size_t k = j;
                while (k < body.size() && body[k] == ' ') k++;
                if (k + 3 <= body.size()) {
                    std::string tag = body.substr(k, 3);
                    for (char& c : tag) c = (char)toupper((unsigned char)c);
                    if (tag == "BPM") {
                        int val = std::atoi(body.substr(i, j - i).c_str());
                        if (val >= 30 && val <= 260) info.bpm = val;
                    }
                }
                i = j;
            }
        }

        if (info.title.empty()) {
            // Split before "·" (UTF-8 C2 B7), "-", "|", "—"
            size_t cut = body.size();
            for (const char* sep : { "\xC2\xB7", " - ", "|", "\xE2\x80\x94" }) {
                size_t p = body.find(sep);
                if (p != std::string::npos && p < cut) cut = p;
            }
            std::string cand = trimStr(body.substr(0, cut));
            if (!cand.empty() && cand.find("BPM") == std::string::npos && cand.find("bpm") == std::string::npos) {
                info.title = cand;
            }
        }
    }
    return info;
}

static bool parseBeats(const std::string& s, double& outBeats) {
    if (s.empty()) { outBeats = 1.0; return true; }
    size_t slash = s.find('/');
    try {
        if (slash != std::string::npos) {
            if (s.find('/', slash + 1) != std::string::npos) return false;
            size_t i1 = 0, i2 = 0;
            double a = std::stod(s.substr(0, slash), &i1);
            double b = std::stod(s.substr(slash + 1), &i2);
            if (i1 != slash || i2 != s.size() - slash - 1) return false;
            if (!std::isfinite(a) || !std::isfinite(b) || a <= 0.0 || b <= 0.0) return false;
            outBeats = a / b;
            return outBeats > 0.0 && outBeats <= 32.0;
        }
        size_t idx = 0;
        double v = std::stod(s, &idx);
        if (idx != s.size() || !std::isfinite(v) || v <= 0.0 || v > 32.0) return false;
        outBeats = v;
        return true;
    } catch (...) {
        return false;
    }
}

RenderResult renderSongPlan(const Song& song, int extraTranspose, bool allowHalfStep,
                            const std::array<char, 8>& scaleKeys) {
    RenderResult res;
    static constexpr int DEGREE_SEMI[8] = { 0, 0, 2, 4, 5, 7, 9, 11 };

    int bpm = std::clamp(song.bpm, 30, 260);
    double spb = 60.0 / static_cast<double>(bpm);
    int totalTranspose = song.transpose + extraTranspose;
    int baseMidi = (song.octave + 1) * 12 + tonicToSemitone(song.tonic);

    std::istringstream iss(song.score);
    std::string line;
    int lineNo = 0;
    double cursorSec = 0.0;
    int noteIdx = 0;

    while (std::getline(iss, line)) {
        lineNo++;
        // Strip comments
        size_t cmt = line.find("//");
        if (cmt != std::string::npos) line.erase(cmt);
        // Replace barlines with spaces
        for (char& ch : line) {
            if (ch == '|' || ch == '\t' || ch == '\r') ch = ' ';
        }

        std::istringstream tokStream(line);
        std::string tok;
        while (tokStream >> tok) {
            size_t colon = tok.find(':');
            std::string pitchPart = tok;
            std::string durPart;
            if (colon != std::string::npos) {
                if (tok.find(':', colon + 1) != std::string::npos) {
                    res.error = "第 " + std::to_string(lineNo) + " 行：记号 \"" + tok + "\" 包含多余冒号";
                    return res;
                }
                pitchPart = tok.substr(0, colon);
                durPart = tok.substr(colon + 1);
            }

            double beats = 1.0;
            if (!parseBeats(durPart, beats)) {
                res.error = "第 " + std::to_string(lineNo) + " 行：非法时值 \":" + durPart + "\"";
                return res;
            }
            double durSec = beats * spb;

            if (pitchPart == "0") {
                cursorSec += durSec;
                continue;
            }
            if (!pitchPart.empty() && pitchPart.back() == '0') {
                res.error = "第 " + std::to_string(lineNo) + " 行：休止符 0 不支持变调（\"" + tok + "\"）";
                return res;
            }

            if (pitchPart.empty() || pitchPart.back() < '1' || pitchPart.back() > '7') {
                res.error = "第 " + std::to_string(lineNo) + " 行：无法识别的简谱记号 \"" + tok + "\"";
                return res;
            }
            int degree = pitchPart.back() - '0';
            int ups = 0, downs = 0, acc = 0;
            for (size_t i = 0; i + 1 < pitchPart.size(); ++i) {
                char m = pitchPart[i];
                if (m == '^') ups++;
                else if (m == '_') downs++;
                else if (m == '#') acc++;
                else if (m == 'b') acc--;
                else {
                    res.error = "第 " + std::to_string(lineNo) + " 行：非法修饰符 \"" + tok + "\"";
                    return res;
                }
            }
            if (ups > 0 && downs > 0) {
                res.error = "第 " + std::to_string(lineNo) + " 行：不能混用升八度 ^ 与降八度 _（\"" + tok + "\"）";
                return res;
            }
            if (ups > 1 || downs > 1) {
                res.error = "第 " + std::to_string(lineNo) + " 行：八度偏移超过 ±1 档（\"" + tok + "\"）";
                return res;
            }
            if (std::abs(acc) > 1) {
                res.error = "第 " + std::to_string(lineNo) + " 行：暂不支持重升/重降（\"" + tok + "\"）";
                return res;
            }

            int relSemi = (ups - downs) * 12 + DEGREE_SEMI[degree] + acc + totalTranspose;
            int midi = baseMidi + relSemi;
            if (midi < 0 || midi > 127) {
                res.error = "第 " + std::to_string(lineNo) + " 行：音高越界（\"" + tok + "\"）";
                return res;
            }

            uint8_t mouseMask = MOUSE_NONE;
            int s = relSemi;
            if (s < 0) {
                if (s < -12) {
                    res.error = "第 " + std::to_string(lineNo) + " 行：音符 \"" + tok + "\" 低于口琴音域";
                    return res;
                }
                mouseMask |= MOUSE_LEFT;
                s += 12;
            } else if (s > 12) {
                if (s > 24) {
                    res.error = "第 " + std::to_string(lineNo) + " 行：音符 \"" + tok + "\" 高于口琴音域";
                    return res;
                }
                mouseMask |= MOUSE_RIGHT;
                s -= 12;
            }

            auto diatonicIdx = [](int semi) -> int {
                switch (semi) {
                    case 0: return 0;
                    case 2: return 1;
                    case 4: return 2;
                    case 5: return 3;
                    case 7: return 4;
                    case 9: return 5;
                    case 11: return 6;
                    case 12: return 7;
                    default: return -1;
                }
            };

            int idx = diatonicIdx(s);
            if (idx < 0) {
                if (!allowHalfStep) {
                    res.error = "第 " + std::to_string(lineNo) + " 行：音符 \"" + tok + "\" 需要升半音，请勾选「允许半音」";
                    return res;
                }
                idx = diatonicIdx(s - 1);
                if (idx < 0) {
                    res.error = "第 " + std::to_string(lineNo) + " 行：音符 \"" + tok + "\" 无法映射到口琴键位";
                    return res;
                }
                mouseMask |= MOUSE_MID;
            }

            if (mouseMask & MOUSE_LEFT) res.lowCount++;
            if (mouseMask & MOUSE_MID) res.sharpCount++;
            if (mouseMask & MOUSE_RIGHT) res.highCount++;

            PlanNote pn;
            pn.index = noteIdx++;
            pn.startSec = cursorSec;
            pn.durationSec = durSec;
            pn.holdSec = std::min(0.82 * durSec, std::max(0.02, durSec - 0.03));
            pn.token = tok;
            pn.midi = midi;
            pn.keyChar = scaleKeys[idx];
            pn.mouseMask = mouseMask;
            res.notes.push_back(std::move(pn));
            cursorSec += durSec;
        }
    }

    if (res.notes.empty()) {
        res.error = "简谱中没有可演奏的音符";
        return res;
    }

    res.ok = true;
    res.totalDurationSec = cursorSec;
    return res;
}

std::string formatDurationMMSS(double sec) {
    int s = std::max(0, (int)std::lround(sec));
    char buf[16];
    snprintf(buf, sizeof(buf), "%02d:%02d", s / 60, s % 60);
    return buf;
}

} // namespace kq
