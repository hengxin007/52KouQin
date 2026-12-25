#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <filesystem>
#include <fstream>
#include <string>
#include <vector>

namespace kq {

inline std::wstring utf8ToWide(const std::string& s) {
    if (s.empty()) return {};
    int n = MultiByteToWideChar(CP_UTF8, 0, s.data(), (int)s.size(), nullptr, 0);
    if (n <= 0) return {};
    std::wstring out(n, L'\0');
    MultiByteToWideChar(CP_UTF8, 0, s.data(), (int)s.size(), out.data(), n);
    return out;
}

inline std::string wideToUtf8(const std::wstring& w) {
    if (w.empty()) return {};
    int n = WideCharToMultiByte(CP_UTF8, 0, w.data(), (int)w.size(), nullptr, 0, nullptr, nullptr);
    if (n <= 0) return {};
    std::string out(n, '\0');
    WideCharToMultiByte(CP_UTF8, 0, w.data(), (int)w.size(), out.data(), n, nullptr, nullptr);
    return out;
}

inline std::string decodeTextAuto(const std::string& raw) {
    if (raw.size() >= 3 && (unsigned char)raw[0] == 0xEF && (unsigned char)raw[1] == 0xBB && (unsigned char)raw[2] == 0xBF) {
        return raw.substr(3);
    }
    if (raw.size() >= 2 && (unsigned char)raw[0] == 0xFF && (unsigned char)raw[1] == 0xFE) {
        std::wstring w((raw.size() - 2) / 2, L'\0');
        memcpy(w.data(), raw.data() + 2, w.size() * 2);
        return wideToUtf8(w);
    }
    // Validate strict UTF-8
    if (MultiByteToWideChar(CP_UTF8, MB_ERR_INVALID_CHARS, raw.data(), (int)raw.size(), nullptr, 0) > 0 || raw.empty()) {
        return raw;
    }
    // Fallback to GBK (CP 936)
    int n = MultiByteToWideChar(936, 0, raw.data(), (int)raw.size(), nullptr, 0);
    if (n > 0) {
        std::wstring w(n, L'\0');
        MultiByteToWideChar(936, 0, raw.data(), (int)raw.size(), w.data(), n);
        return wideToUtf8(w);
    }
    return raw;
}

inline std::filesystem::path getExeDir() {
    wchar_t buf[MAX_PATH * 4]{};
    DWORD len = GetModuleFileNameW(nullptr, buf, (DWORD)std::size(buf));
    if (len == 0) return std::filesystem::current_path();
    return std::filesystem::path(buf).parent_path();
}

inline std::filesystem::path getDataDir() {
    auto d = getExeDir() / L"data";
    std::error_code ec;
    std::filesystem::create_directories(d, ec);
    return d;
}

inline std::filesystem::path getSongsDir() {
    auto d = getDataDir() / L"songs";
    std::error_code ec;
    std::filesystem::create_directories(d, ec);
    return d;
}

inline bool readFileBytes(const std::filesystem::path& path, std::string& out) {
    std::ifstream ifs(path, std::ios::binary);
    if (!ifs) return false;
    out.assign(std::istreambuf_iterator<char>(ifs), std::istreambuf_iterator<char>());
    return true;
}

inline bool writeFileAtomic(const std::filesystem::path& path, const std::string& content) {
    std::error_code ec;
    std::filesystem::create_directories(path.parent_path(), ec);
    auto tmp = path;
    tmp += L".tmp";
    auto bak = path;
    bak += L".bak";

    {
        std::ofstream ofs(tmp, std::ios::binary | std::ios::trunc);
        if (!ofs) return false;
        ofs.write(content.data(), (std::streamsize)content.size());
        ofs.flush();
        if (!ofs) {
            std::filesystem::remove(tmp, ec);
            return false;
        }
    }

    if (std::filesystem::exists(path, ec)) {
        CopyFileW(path.c_str(), bak.c_str(), FALSE);
    }
    if (!MoveFileExW(tmp.c_str(), path.c_str(), MOVEFILE_REPLACE_EXISTING | MOVEFILE_WRITE_THROUGH)) {
        std::filesystem::remove(tmp, ec);
        return false;
    }
    return true;
}

inline std::string quarantineCorruptFile(const std::filesystem::path& path) {
    std::error_code ec;
    if (!std::filesystem::exists(path, ec)) return {};
    SYSTEMTIME st{};
    GetLocalTime(&st);
    wchar_t stamp[64];
    swprintf_s(stamp, L".corrupt-%04d%02d%02d-%02d%02d%02d",
        st.wYear, st.wMonth, st.wDay, st.wHour, st.wMinute, st.wSecond);
    auto dst = path;
    dst += stamp;
    std::filesystem::rename(path, dst, ec);
    return ec ? std::string{} : wideToUtf8(dst.filename().wstring());
}

} // namespace kq
