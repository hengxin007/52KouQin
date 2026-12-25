#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <d2d1.h>

namespace kq {

inline D2D1_COLOR_F hexColor(uint32_t rgb, float a = 1.0f) {
    return D2D1::ColorF(
        ((rgb >> 16) & 0xFF) / 255.0f,
        ((rgb >> 8) & 0xFF) / 255.0f,
        (rgb & 0xFF) / 255.0f,
        a
    );
}

inline COLORREF hexGdi(uint32_t rgb) {
    return RGB((rgb >> 16) & 0xFF, (rgb >> 8) & 0xFF, rgb & 0xFF);
}

struct ThemePalette {
    bool dark = false;

    D2D1_COLOR_F winBg;
    D2D1_COLOR_F sidebarBg;
    D2D1_COLOR_F cardBg;
    D2D1_COLOR_F cardSubtle;
    D2D1_COLOR_F rowZebra;
    D2D1_COLOR_F hoverBg;
    D2D1_COLOR_F selectedSoft;

    D2D1_COLOR_F border;
    D2D1_COLOR_F borderStrong;

    D2D1_COLOR_F text;
    D2D1_COLOR_F text2;
    D2D1_COLOR_F text3;

    D2D1_COLOR_F primary;
    D2D1_COLOR_F primaryHover;
    D2D1_COLOR_F primary2; // gradient end
    D2D1_COLOR_F accentText;

    D2D1_COLOR_F warnBg;
    D2D1_COLOR_F warnBorder;
    D2D1_COLOR_F warnText;

    D2D1_COLOR_F okText;
    D2D1_COLOR_F errText;
    D2D1_COLOR_F errBg;

    D2D1_COLOR_F trackBg;
    D2D1_COLOR_F inputBg;

    COLORREF editBgGdi;
    COLORREF editTextGdi;
    COLORREF searchBgGdi;
};

inline ThemePalette makeTheme(bool dark) {
    ThemePalette p{};
    p.dark = dark;
    if (!dark) {
        p.winBg        = hexColor(0xF6F7F9);
        p.sidebarBg    = hexColor(0xF9FAFB);
        p.cardBg       = hexColor(0xFFFFFF);
        p.cardSubtle   = hexColor(0xF4F6F9);
        p.rowZebra     = hexColor(0xFAFBFD);
        p.hoverBg      = hexColor(0xEEF2F7);
        p.selectedSoft = hexColor(0xE8F1FD);

        p.border       = hexColor(0xE5E8EE);
        p.borderStrong = hexColor(0xCFD6E1);

        p.text         = hexColor(0x181D26);
        p.text2        = hexColor(0x4B5563);
        p.text3        = hexColor(0x6B7280);

        p.primary      = hexColor(0x1A73E8);
        p.primaryHover = hexColor(0x155EC0);
        p.primary2     = hexColor(0x0EA5E9);
        p.accentText   = hexColor(0x1565C0);

        p.warnBg       = hexColor(0xFFF8E1);
        p.warnBorder   = hexColor(0xF3DF9B);
        p.warnText     = hexColor(0x7C5200);

        p.okText       = hexColor(0x0F766E);
        p.errText      = hexColor(0xC62828);
        p.errBg        = hexColor(0xFEF2F2);

        p.trackBg      = hexColor(0xE2E7EF);
        p.inputBg      = hexColor(0xFFFFFF);

        p.editBgGdi    = hexGdi(0xFFFFFF);
        p.editTextGdi  = hexGdi(0x181D26);
        p.searchBgGdi  = hexGdi(0xF4F6F9);
    } else {
        p.winBg        = hexColor(0x151921);
        p.sidebarBg    = hexColor(0x191E28);
        p.cardBg       = hexColor(0x1D232F);
        p.cardSubtle   = hexColor(0x171C25);
        p.rowZebra     = hexColor(0xFFFFFF, 0.025f);
        p.hoverBg      = hexColor(0x262E3D);
        p.selectedSoft = hexColor(0x2F81F7, 0.20f);

        p.border       = hexColor(0xFFFFFF, 0.09f);
        p.borderStrong = hexColor(0xFFFFFF, 0.16f);

        p.text         = hexColor(0xEDF2F7);
        p.text2        = hexColor(0xA5B3C3);
        p.text3        = hexColor(0x8A99AD);

        p.primary      = hexColor(0x2F81F7);
        p.primaryHover = hexColor(0x4493F8);
        p.primary2     = hexColor(0x0EA5E9);
        p.accentText   = hexColor(0x60A5FA);

        p.warnBg       = hexColor(0xF59E0B, 0.15f);
        p.warnBorder   = hexColor(0xF59E0B, 0.36f);
        p.warnText     = hexColor(0xFCD34D);

        p.okText       = hexColor(0x34D399);
        p.errText      = hexColor(0xF87171);
        p.errBg        = hexColor(0xF87171, 0.15f);

        p.trackBg      = hexColor(0x2B3443);
        p.inputBg      = hexColor(0x131720);

        p.editBgGdi    = hexGdi(0x131720);
        p.editTextGdi  = hexGdi(0xEDF2F7);
        p.searchBgGdi  = hexGdi(0x171C25);
    }
    return p;
}

} // namespace kq
