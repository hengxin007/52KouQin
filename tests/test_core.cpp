#include "../src/core/hotkeys.h"
#include "../src/core/jianpu.h"
#include "../src/core/json.h"
#include "../src/core/library.h"
#include "../src/core/midi.h"
#include "../src/core/utf8.h"
#include <cassert>
#include <cmath>
#include <filesystem>
#include <iostream>

using namespace kq;

static int gPassed = 0;

#define CHECK(cond) do { \
    if (!(cond)) { \
        std::cerr << "FAIL at line " << __LINE__ << ": " #cond << "\n"; \
        return 1; \
    } \
    gPassed++; \
} while (0)

int main() {
    // 1. Jianpu header extraction
    {
        auto h = extractHeader("// 起风了 · 旋律版 · 118 BPM\n1 2 3 4");
        CHECK(h.title == "起风了");
        CHECK(h.bpm == 118);
    }

    // 2. Jianpu parsing + Delta Force key/mouse mapping
    {
        Song s;
        s.title = "Test";
        s.tonic = "C";
        s.octave = 5;
        s.bpm = 120; // 0.5s/beat
        s.score = "_5 1 #4 ^1 ^2:1/2 0:1";
        auto r = renderSongPlan(s, 0, true);
        CHECK(r.ok);
        CHECK(r.notes.size() == 5);
        CHECK(r.lowCount == 1);
        CHECK(r.sharpCount == 1);
        CHECK(r.highCount == 1);

        // _5 -> B + MOUSE_LEFT
        CHECK(r.notes[0].keyChar == 'B' && (r.notes[0].mouseMask == MOUSE_LEFT));
        // 1 -> Z + NONE
        CHECK(r.notes[1].keyChar == 'Z' && (r.notes[1].mouseMask == MOUSE_NONE));
        // #4 -> V + MOUSE_MID
        CHECK(r.notes[2].keyChar == 'V' && (r.notes[2].mouseMask == MOUSE_MID));
        // ^1 -> ',' + NONE
        CHECK(r.notes[3].keyChar == ',' && (r.notes[3].mouseMask == MOUSE_NONE));
        // ^2 -> X + MOUSE_RIGHT
        CHECK(r.notes[4].keyChar == 'X' && (r.notes[4].mouseMask == MOUSE_RIGHT));
        CHECK(std::fabs(r.totalDurationSec - 2.75) < 1e-6);

        // Half-step disabled must fail on #4
        auto rNoSharp = renderSongPlan(s, 0, false);
        CHECK(!rNoSharp.ok);
    }

    // 3. Jianpu error guards
    {
        Song bad;
        bad.score = "^_1";
        CHECK(!renderSongPlan(bad).ok);
        bad.score = "#0";
        CHECK(!renderSongPlan(bad).ok);
        bad.score = "^^1";
        CHECK(!renderSongPlan(bad).ok);
        bad.score = "0 0:2";
        CHECK(!renderSongPlan(bad).ok);
    }

    // 4. Hotkey conflict detection
    {
        HotkeyConfig ok;
        CHECK(validateHotkeyConfig(ok).ok);
        HotkeyConfig dup = ok;
        dup.resume = "F1";
        CHECK(!validateHotkeyConfig(dup).ok);
        HotkeyConfig badKey = ok;
        badKey.stop = "A";
        CHECK(!validateHotkeyConfig(badKey).ok);
    }

    // 5. JSON round-trip with UTF-8 Chinese text
    {
        JsonValue o = JsonValue::makeObject();
        o.set("title", "（三角洲口琴适配）小星星");
        o.set("speed", 0.75);
        o.set("ok", true);
        std::string dumped = dumpJson(o, 2);
        JsonValue parsed = parseJson(dumped);
        CHECK(parsed.get("title")->asString() == "（三角洲口琴适配）小星星");
        CHECK(std::fabs(parsed.get("speed")->asDouble() - 0.75) < 1e-6);
        CHECK(parsed.get("ok")->asBool() == true);
    }

    // 6. Standard MIDI (.mid) binary parser test (synthesized 4-note C5-D5-E5-G5 SMF)
    {
        std::string mid;
        auto pushBytes = [&](std::initializer_list<uint8_t> bs) {
            for (uint8_t b : bs) mid.push_back((char)b);
        };
        // MThd: len=6, format=0, tracks=1, division=480
        pushBytes({ 'M','T','h','d', 0,0,0,6, 0,0, 0,1, 0x01,0xE0 });
        // MTrk: tempo 120 BPM (500000 us = 0x07A120) + 4 quarter notes + EndOfTrack
        std::string trk;
        auto pb = [&](std::initializer_list<uint8_t> bs) {
            for (uint8_t b : bs) trk.push_back((char)b);
        };
        pb({ 0x00, 0xFF, 0x51, 0x03, 0x07, 0xA1, 0x20 });
        // Delta 0 NoteOn C5(72), Delta 480 (0x83 0x60) NoteOff C5
        pb({ 0x00, 0x90, 72, 100,  0x83, 0x60, 0x80, 72, 0 });
        pb({ 0x00, 0x90, 74, 100,  0x83, 0x60, 0x80, 74, 0 });
        pb({ 0x00, 0x90, 76, 100,  0x83, 0x60, 0x80, 76, 0 });
        pb({ 0x00, 0x90, 79, 100,  0x83, 0x60, 0x80, 79, 0 });
        pb({ 0x00, 0xFF, 0x2F, 0x00 });
        uint32_t tl = (uint32_t)trk.size();
        pushBytes({ 'M','T','r','k', (uint8_t)(tl>>24), (uint8_t)(tl>>16), (uint8_t)(tl>>8), (uint8_t)tl });
        mid += trk;

        auto mr = importMidiBytes(mid, "MidiTest");
        CHECK(mr.ok);
        CHECK(mr.song.bpm == 120);
        auto pr = renderSongPlan(mr.song);
        CHECK(pr.ok && pr.notes.size() == 4);
    }

    // 7. LibraryStore atomic persistence & corrupt file quarantine
    {
        auto tmpDir = std::filesystem::temp_directory_path() / L"52KouQing_UnitTest_Data";
        std::error_code ec;
        std::filesystem::remove_all(tmpDir, ec);

        {
            LibraryStore st(tmpDir);
            st.loadAll();
            CHECK(std::fabs(st.settings.speed - 0.75) < 1e-6);
            CHECK(st.songs.size() == 7);
            auto imp = st.importTextOrJson("// 兰亭序 · 78 BPM\n3 5 6 ^1");
            CHECK(imp.ok && imp.importedCount == 1);
            st.settings.darkTheme = true;
            CHECK(st.saveSettings());
        }
        {
            LibraryStore st2(tmpDir);
            st2.loadAll();
            CHECK(st2.settings.darkTheme == true);
            CHECK(st2.songs.size() == 8);
            CHECK(st2.songs.front().title == "兰亭序");
        }
        // Corrupt library.json -> must recover gracefully and quarantine
        writeFileAtomic(tmpDir / L"library.json", "{ broken json");
        {
            LibraryStore st3(tmpDir);
            std::string warn;
            st3.loadAll(&warn);
            CHECK(!warn.empty());
            CHECK(st3.songs.size() == 7);
        }
        std::filesystem::remove_all(tmpDir, ec);
    }

    std::cout << "ALL TESTS PASSED (" << gPassed << " assertions OK)\n";
    return 0;
}
