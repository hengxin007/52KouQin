#pragma once
#include "hotkeys.h"
#include "jianpu.h"
#include <filesystem>
#include <string>
#include <vector>

namespace kq {

struct AppSettings {
    bool darkTheme = false;
    double speed = 0.75; // Default 0.75x
    int transpose = 0;
    bool halfStep = true;
    bool loop = false;
    int countdownSec = 3;
    bool dryRun = false;
    std::string windowFilter;
    HotkeyConfig hotkeys;
};

struct ImportOutcome {
    bool ok = false;
    int importedCount = 0;
    std::string lastSongId;
    std::string message;
};

class LibraryStore {
public:
    explicit LibraryStore(std::filesystem::path dataDir = {});

    void loadAll(std::string* warningOut = nullptr);
    bool saveSettings() const;
    bool saveLibrary() const;

    ImportOutcome importTextOrJson(const std::string& rawText, const std::string& defaultTitle = {});
    ImportOutcome importFile(const std::filesystem::path& filePath);
    int scanSongsFolder();

    const std::filesystem::path& dataDir() const { return dataDir_; }
    std::filesystem::path songsDir() const { return dataDir_ / L"songs"; }

    AppSettings settings;
    std::vector<Song> songs;

private:
    std::filesystem::path dataDir_;
    std::vector<Song> defaultBuiltInSongs() const;
    std::string nextId(const std::string& prefix) const;
};

} // namespace kq
