#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <d2d1.h>
#include <dwrite.h>
#include <functional>
#include <string>
#include "../core/library.h"

namespace kq {

// Modal Settings dialog (3 segmented tabs: 热键与常规 | 环境诊断 | 更多资源)
// Returns true if settings were modified and saved.
bool showSettingsDialog(HWND parent,
                        ID2D1Factory* d2d,
                        IDWriteFactory* dwrite,
                        AppSettings& settings);

// Modal Import / Paste dialog (.mid / .txt / .json / pasted jianpu)
// Returns ImportOutcome (ok=true if imported into store).
ImportOutcome showImportDialog(HWND parent,
                               ID2D1Factory* d2d,
                               IDWriteFactory* dwrite,
                               bool darkTheme,
                               LibraryStore& store,
                               const std::string& initialText = {});

} // namespace kq
