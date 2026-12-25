#pragma once
#include "jianpu.h"
#include <filesystem>
#include <string>

namespace kq {

struct MidiImportResult {
    bool ok = false;
    std::string error;
    Song song;
};

MidiImportResult importMidiBytes(const std::string& bytes, const std::string& fallbackTitle);
MidiImportResult importMidiFile(const std::filesystem::path& path);

} // namespace kq
