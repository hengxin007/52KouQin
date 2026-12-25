#include "library.h"
#include "json.h"
#include "midi.h"
#include "utf8.h"
#include <algorithm>
#include <chrono>
#include <set>

namespace kq {

LibraryStore::LibraryStore(std::filesystem::path dataDir)
    : dataDir_(dataDir.empty() ? getDataDir() : std::move(dataDir)) {
    std::error_code ec;
    std::filesystem::create_directories(dataDir_, ec);
    std::filesystem::create_directories(dataDir_ / L"songs", ec);
}

std::string LibraryStore::nextId(const std::string& prefix) const {
    auto now = std::chrono::steady_clock::now().time_since_epoch().count();
    static int seq = 1;
    return prefix + "_" + std::to_string(now) + "_" + std::to_string(seq++);
}

std::vector<Song> LibraryStore::defaultBuiltInSongs() const {
    return {
        { "s1", "（三角洲口琴适配）小星星", "C", 5, 110, 0, true,
          "// 小星星 · 110 BPM\n"
          "1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2\n"
          "5 5 4 4 | 3 3 2:2 | 5 5 4 4 | 3 3 2:2\n"
          "1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2", "" },
        { "s2", "（三角洲适配）欢乐颂 - 贝多芬", "C", 5, 116, 0, true,
          "// 欢乐颂 · 116 BPM\n"
          "3 3 4 5 | 5 4 3 2 | 1 1 2 3 | 3:1.5 2:0.5 2:2\n"
          "3 3 4 5 | 5 4 3 2 | 1 1 2 3 | 2:1.5 1:0.5 1:2\n"
          "2 2 3 1 | 2 3:0.5 4:0.5 3 1 | 2 3:0.5 4:0.5 3 2 | 1 2 _5:2", "" },
        { "s3", "两只老虎（轻松入门）", "C", 5, 120, 0, true,
          "// 两只老虎 · 120 BPM\n"
          "1 2 3 1 | 1 2 3 1 | 3 4 5:2 | 3 4 5:2\n"
          "5:0.5 6:0.5 5:0.5 4:0.5 3 1 | 5:0.5 6:0.5 5:0.5 4:0.5 3 1\n"
          "2 _5 1:2 | 2 _5 1:2", "" },
        { "s4", "音阶与变调自检（含低八度 / 半音 / 高八度）", "C", 5, 96, 0, true,
          "// 全音域自检：低八度(左键) -> 中音 -> 升半音(中键) -> 高八度(右键)\n"
          "_5 _6 _7 1 | 2 3 4 #4 | 5 6 7 ^1 | ^2 ^3 ^2 ^1:2", "" },
        { "s5", "绿袖子（三角洲口琴独奏版）", "C", 5, 92, 0, true,
          "// Greensleeves · 92 BPM\n"
          "6 | ^1:2 ^2 | ^3:1.5 ^4:0.5 ^3 | ^2:2 7 | 5:1.5 6:0.5 7\n"
          "^1:2 6 | 6:1.5 #5:0.5 6 | 7:2 #5 | 3:2 6\n"
          "^1:2 ^2 | ^3:1.5 ^4:0.5 ^3 | ^2:2 7 | 5:1.5 6:0.5 7\n"
          "^1:1.5 7:0.5 6 | #5:1.5 #4:0.5 #5 | 6:3 0", "" },
        { "s6", "起风了（高潮旋律片段）", "C", 5, 118, 0, true,
          "// 起风了 · 118 BPM\n"
          "2 3 5 6 ^1:2 | ^2 ^1 6 5 6:2 | 5 3 2 3 5:2 | 3 2 1 _6 1:2\n"
          "2 3 5 6 ^1:2 | ^2 ^3 ^2 ^1 6:2 | 5 6 ^1 ^2 ^1:3 | 0", "" },
        { "s7", "菊次郎的夏天（轻松片段 · 三角洲口琴版）", "C", 5, 124, 0, true,
          "// Summer 片段 · 124 BPM\n"
          "3 5 6 5 | ^1 6 5 3 | 2 3 5 3 | 2:2 0\n"
          "3 5 6 5 | ^1 ^2 ^1 6 | 5 6 5 3 | 1:2 0", "" },
    };
}

void LibraryStore::loadAll(std::string* warningOut) {
    std::string warn;

    // 1. Settings
    auto setPath = dataDir_ / L"settings.json";
    std::string rawSet;
    if (readFileBytes(setPath, rawSet)) {
        try {
            JsonValue j = parseJson(decodeTextAuto(rawSet));
            if (auto* v = j.get("darkTheme")) settings.darkTheme = v->asBool(false);
            if (auto* v = j.get("speed")) settings.speed = std::clamp(v->asDouble(0.75), 0.5, 2.0);
            if (auto* v = j.get("transpose")) settings.transpose = std::clamp(v->asInt(0), -12, 12);
            if (auto* v = j.get("halfStep")) settings.halfStep = v->asBool(true);
            if (auto* v = j.get("loop")) settings.loop = v->asBool(false);
            if (auto* v = j.get("countdownSec")) settings.countdownSec = std::clamp(v->asInt(3), 0, 10);
            if (auto* v = j.get("dryRun")) settings.dryRun = v->asBool(false);
            if (auto* v = j.get("windowFilter")) settings.windowFilter = v->asString("");
            if (auto* hk = j.get("hotkeys"); hk && hk->isObject()) {
                HotkeyConfig cand;
                if (auto* p = hk->get("playPause")) cand.playPause = p->asString("F1");
                if (auto* r = hk->get("resume")) cand.resume = r->asString("F2");
                if (auto* s = hk->get("stop")) cand.stop = s->asString("F10");
                if (auto* e = hk->get("enabled")) cand.enabled = e->asBool(true);
                if (validateHotkeyConfig(cand).ok) {
                    settings.hotkeys = cand;
                } else {
                    settings.hotkeys = HotkeyConfig{};
                    warn += "设置中的热键配置无效，已恢复默认 F1/F2/F10。";
                }
            }
        } catch (...) {
            auto moved = quarantineCorruptFile(setPath);
            warn += "settings.json 损坏，已隔离备份为 " + moved + " 并恢复默认设置。";
        }
    } else {
        saveSettings();
    }

    // 2. Library
    songs.clear();
    auto libPath = dataDir_ / L"library.json";
    std::string rawLib;
    if (readFileBytes(libPath, rawLib)) {
        try {
            JsonValue j = parseJson(decodeTextAuto(rawLib));
            const JsonValue* arr = j.get("songs");
            if (arr && arr->isArray()) {
                for (const auto& item : arr->asArray()) {
                    if (!item.isObject()) continue;
                    Song s;
                    s.id = item.get("id") ? item.get("id")->asString() : nextId("s");
                    s.title = item.get("title") ? item.get("title")->asString("未命名曲目") : "未命名曲目";
                    s.tonic = item.get("tonic") ? item.get("tonic")->asString("C") : "C";
                    s.octave = item.get("octave") ? std::clamp(item.get("octave")->asInt(5), 3, 6) : 5;
                    s.bpm = item.get("bpm") ? std::clamp(item.get("bpm")->asInt(110), 30, 260) : 110;
                    s.transpose = item.get("transpose") ? std::clamp(item.get("transpose")->asInt(0), -12, 12) : 0;
                    s.halfStep = item.get("halfStep") ? item.get("halfStep")->asBool(true) : true;
                    s.score = item.get("score") ? item.get("score")->asString() : "";
                    s.sourcePath = item.get("sourcePath") ? item.get("sourcePath")->asString() : "";
                    if (!s.score.empty()) songs.push_back(std::move(s));
                }
            }
        } catch (...) {
            auto moved = quarantineCorruptFile(libPath);
            warn += "library.json 损坏，已隔离为 " + moved + " 并载入内置示例。";
            songs = defaultBuiltInSongs();
            saveLibrary();
        }
    } else {
        songs = defaultBuiltInSongs();
        saveLibrary();
    }

    if (songs.empty()) {
        songs = defaultBuiltInSongs();
        saveLibrary();
    }

    // 3. Auto-scan data\songs\ for user dropped files
    scanSongsFolder();

    if (warningOut) *warningOut = warn;
}

bool LibraryStore::saveSettings() const {
    JsonValue j = JsonValue::makeObject();
    j.set("darkTheme", settings.darkTheme);
    j.set("speed", settings.speed);
    j.set("transpose", settings.transpose);
    j.set("halfStep", settings.halfStep);
    j.set("loop", settings.loop);
    j.set("countdownSec", settings.countdownSec);
    j.set("dryRun", settings.dryRun);
    j.set("windowFilter", settings.windowFilter);

    JsonValue hk = JsonValue::makeObject();
    hk.set("playPause", settings.hotkeys.playPause);
    hk.set("resume", settings.hotkeys.resume);
    hk.set("stop", settings.hotkeys.stop);
    hk.set("enabled", settings.hotkeys.enabled);
    j.set("hotkeys", std::move(hk));

    return writeFileAtomic(dataDir_ / L"settings.json", dumpJson(j, 2));
}

bool LibraryStore::saveLibrary() const {
    JsonValue root = JsonValue::makeObject();
    root.set("version", 1);
    JsonValue arr = JsonValue::makeArray();
    for (const auto& s : songs) {
        JsonValue item = JsonValue::makeObject();
        item.set("id", s.id);
        item.set("title", s.title);
        item.set("tonic", s.tonic);
        item.set("octave", s.octave);
        item.set("bpm", s.bpm);
        item.set("transpose", s.transpose);
        item.set("halfStep", s.halfStep);
        item.set("score", s.score);
        if (!s.sourcePath.empty()) item.set("sourcePath", s.sourcePath);
        arr.asArray().push_back(std::move(item));
    }
    root.set("songs", std::move(arr));
    return writeFileAtomic(dataDir_ / L"library.json", dumpJson(root, 2));
}

static bool songFromJsonObj(const JsonValue& obj, const std::string& keyTitle, Song& out) {
    if (!obj.isObject()) return false;
    const JsonValue* sc = obj.get("score");
    if (!sc || !sc->isString() || sc->asString().empty()) return false;
    out.score = sc->asString();
    auto hdr = extractHeader(out.score);
    if (auto* t = obj.get("title"); t && t->isString() && !t->asString().empty()) out.title = t->asString();
    else if (!keyTitle.empty()) out.title = keyTitle;
    else if (!hdr.title.empty()) out.title = hdr.title;
    else out.title = "导入曲目";

    out.tonic = obj.get("tonic") ? obj.get("tonic")->asString("C") : "C";
    out.octave = obj.get("octave") ? std::clamp(obj.get("octave")->asInt(5), 3, 6) : 5;
    out.bpm = obj.get("bpm") ? std::clamp(obj.get("bpm")->asInt(hdr.bpm ? hdr.bpm : 110), 30, 260) : (hdr.bpm ? hdr.bpm : 110);
    out.transpose = obj.get("transpose") ? std::clamp(obj.get("transpose")->asInt(0), -12, 12) : 0;
    if (auto* hs = obj.get("half_step")) out.halfStep = hs->asBool(true);
    else if (auto* hs2 = obj.get("halfStep")) out.halfStep = hs2->asBool(true);
    else out.halfStep = true;
    return true;
}

ImportOutcome LibraryStore::importTextOrJson(const std::string& rawText, const std::string& defaultTitle) {
    ImportOutcome out;
    std::string text = decodeTextAuto(rawText);
    size_t a = text.find_first_not_of(" \t\r\n");
    if (a == std::string::npos) {
        out.message = "内容为空，请粘贴简谱或选择文件";
        return out;
    }
    text = text.substr(a);

    if (text[0] == '{' || text[0] == '[') {
        try {
            JsonValue j = parseJson(text);
            std::vector<Song> parsed;

            const JsonValue* container = nullptr;
            if (auto* pl = j.get("payload"); pl && pl->isObject() && pl->get("songs")) container = pl->get("songs");
            else if (j.get("songs")) container = j.get("songs");
            else container = &j;

            if (container->isArray()) {
                for (const auto& it : container->asArray()) {
                    Song s;
                    if (songFromJsonObj(it, "", s)) parsed.push_back(std::move(s));
                }
            } else if (container->isObject()) {
                if (container->get("score")) {
                    Song s;
                    if (songFromJsonObj(*container, defaultTitle, s)) parsed.push_back(std::move(s));
                } else {
                    for (const auto& kv : container->asObject()) {
                        Song s;
                        if (songFromJsonObj(kv.second, kv.first, s)) parsed.push_back(std::move(s));
                    }
                }
            }

            if (parsed.empty()) {
                out.message = "JSON 中未找到包含 score 的有效曲谱";
                return out;
            }

            int added = 0;
            for (auto& s : parsed) {
                auto check = renderSongPlan(s, 0, true);
                if (!check.ok) continue;
                s.id = nextId("imp");
                out.lastSongId = s.id;
                songs.insert(songs.begin(), std::move(s));
                added++;
            }
            if (added == 0) {
                out.message = "JSON 中的曲谱均未通过简谱校验";
                return out;
            }
            saveLibrary();
            out.ok = true;
            out.importedCount = added;
            out.message = "成功导入 " + std::to_string(added) + " 首曲目";
            return out;
        } catch (const std::exception& e) {
            out.message = std::string("JSON 解析失败：") + e.what();
            return out;
        }
    }

    // Plain Jianpu text
    auto hdr = extractHeader(text);
    Song s;
    s.id = nextId("imp");
    s.title = !hdr.title.empty() ? hdr.title : (!defaultTitle.empty() ? defaultTitle : ("导入简谱 " + std::to_string(songs.size() + 1)));
    s.tonic = "C";
    s.octave = 5;
    s.bpm = hdr.bpm ? hdr.bpm : 100;
    s.halfStep = true;
    s.score = text;

    auto check = renderSongPlan(s, 0, true);
    if (!check.ok) {
        out.message = "简谱校验失败：" + check.error;
        return out;
    }

    out.lastSongId = s.id;
    songs.insert(songs.begin(), std::move(s));
    saveLibrary();
    out.ok = true;
    out.importedCount = 1;
    out.message = "成功导入「" + songs.front().title + "」";
    return out;
}

ImportOutcome LibraryStore::importFile(const std::filesystem::path& filePath) {
    ImportOutcome out;
    std::wstring ext = filePath.extension().wstring();
    for (wchar_t& c : ext) c = (wchar_t)towlower(c);

    if (ext == L".mid" || ext == L".midi") {
        auto mr = importMidiFile(filePath);
        if (!mr.ok) {
            out.message = mr.error;
            return out;
        }
        mr.song.id = nextId("mid");
        out.lastSongId = mr.song.id;
        songs.insert(songs.begin(), std::move(mr.song));
        saveLibrary();
        out.ok = true;
        out.importedCount = 1;
        out.message = "成功导入 MIDI「" + songs.front().title + "」";
        return out;
    }

    std::string raw;
    if (!readFileBytes(filePath, raw)) {
        out.message = "无法读取文件";
        return out;
    }
    return importTextOrJson(raw, wideToUtf8(filePath.stem().wstring()));
}

int LibraryStore::scanSongsFolder() {
    auto dir = songsDir();
    std::error_code ec;
    if (!std::filesystem::exists(dir, ec)) return 0;

    std::set<std::string> knownPaths;
    for (const auto& s : songs) {
        if (!s.sourcePath.empty()) knownPaths.insert(s.sourcePath);
    }

    int added = 0;
    for (const auto& entry : std::filesystem::directory_iterator(dir, ec)) {
        if (!entry.is_regular_file()) continue;
        std::string full = wideToUtf8(entry.path().wstring());
        if (knownPaths.count(full)) continue;

        std::wstring ext = entry.path().extension().wstring();
        for (wchar_t& c : ext) c = (wchar_t)towlower(c);
        if (ext != L".mid" && ext != L".midi" && ext != L".txt" && ext != L".json") continue;

        auto r = importFile(entry.path());
        if (r.ok) {
            if (!songs.empty() && songs.front().sourcePath.empty()) {
                songs.front().sourcePath = full;
            }
            knownPaths.insert(full);
            added += r.importedCount;
        }
    }
    if (added > 0) saveLibrary();
    return added;
}

} // namespace kq
