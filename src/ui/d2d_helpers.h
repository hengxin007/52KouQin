#pragma once
#ifndef NOMINMAX
#define NOMINMAX
#endif
#include <windows.h>
#include <d2d1.h>
#include <dwrite.h>
#include <wrl/client.h>
#include <cmath>
#include <string>
#include "theme.h"

namespace kq {

using Microsoft::WRL::ComPtr;

inline bool ptInRectF(D2D1_RECT_F r, float x, float y) {
    return x >= r.left && x <= r.right && y >= r.top && y <= r.bottom;
}

inline D2D1_ROUNDED_RECT makeRR(D2D1_RECT_F r, float rad) {
    return D2D1::RoundedRect(r, rad, rad);
}

struct D2DFonts {
    ComPtr<IDWriteTextFormat> ui11;
    ComPtr<IDWriteTextFormat> ui11Bold;
    ComPtr<IDWriteTextFormat> ui12;
    ComPtr<IDWriteTextFormat> ui12Bold;
    ComPtr<IDWriteTextFormat> ui13;
    ComPtr<IDWriteTextFormat> ui13Bold;
    ComPtr<IDWriteTextFormat> ui15Bold;
    ComPtr<IDWriteTextFormat> ui16Bold;
    ComPtr<IDWriteTextFormat> mono11;
    ComPtr<IDWriteTextFormat> mono12;
    ComPtr<IDWriteTextFormat> mono12Bold;

    bool init(IDWriteFactory* dw) {
        auto mk = [&](ComPtr<IDWriteTextFormat>& out, const wchar_t* fam, float sz, DWRITE_FONT_WEIGHT w) {
            HRESULT hr = dw->CreateTextFormat(fam, nullptr, w, DWRITE_FONT_STYLE_NORMAL,
                                              DWRITE_FONT_STRETCH_NORMAL, sz, L"zh-CN", &out);
            if (SUCCEEDED(hr)) {
                out->SetParagraphAlignment(DWRITE_PARAGRAPH_ALIGNMENT_CENTER);
                out->SetWordWrapping(DWRITE_WORD_WRAPPING_NO_WRAP);
                DWRITE_TRIMMING trim{ DWRITE_TRIMMING_GRANULARITY_CHARACTER, 0, 0 };
                ComPtr<IDWriteInlineObject> ell;
                if (SUCCEEDED(dw->CreateEllipsisTrimmingSign(out.Get(), &ell))) {
                    out->SetTrimming(&trim, ell.Get());
                }
            }
            return SUCCEEDED(hr);
        };
        const wchar_t* sans = L"Segoe UI Variable Text";
        // Fallback check is automatic in DirectWrite font fallback, Microsoft YaHei UI renders CJK crisply
        return mk(ui11, sans, 11.2f, DWRITE_FONT_WEIGHT_NORMAL)
            && mk(ui11Bold, sans, 11.2f, DWRITE_FONT_WEIGHT_SEMI_BOLD)
            && mk(ui12, sans, 12.2f, DWRITE_FONT_WEIGHT_NORMAL)
            && mk(ui12Bold, sans, 12.2f, DWRITE_FONT_WEIGHT_SEMI_BOLD)
            && mk(ui13, sans, 13.0f, DWRITE_FONT_WEIGHT_NORMAL)
            && mk(ui13Bold, sans, 13.0f, DWRITE_FONT_WEIGHT_SEMI_BOLD)
            && mk(ui15Bold, sans, 15.0f, DWRITE_FONT_WEIGHT_BOLD)
            && mk(ui16Bold, sans, 16.0f, DWRITE_FONT_WEIGHT_BOLD)
            && mk(mono11, L"Consolas", 11.2f, DWRITE_FONT_WEIGHT_NORMAL)
            && mk(mono12, L"Consolas", 12.2f, DWRITE_FONT_WEIGHT_NORMAL)
            && mk(mono12Bold, L"Consolas", 12.2f, DWRITE_FONT_WEIGHT_SEMI_BOLD);
    }
};

struct D2DCanvas {
    ID2D1Factory* factory = nullptr;
    IDWriteFactory* dwrite = nullptr;
    ID2D1HwndRenderTarget* rt = nullptr;
    ID2D1SolidColorBrush* brush = nullptr;

    void fillRect(D2D1_RECT_F r, D2D1_COLOR_F c) {
        brush->SetColor(c);
        rt->FillRectangle(r, brush);
    }

    void drawLine(float x1, float y1, float x2, float y2, D2D1_COLOR_F c, float w = 1.0f) {
        brush->SetColor(c);
        rt->DrawLine(D2D1::Point2F(x1, y1), D2D1::Point2F(x2, y2), brush, w);
    }

    void fillRound(D2D1_RECT_F r, float rad, D2D1_COLOR_F c) {
        brush->SetColor(c);
        rt->FillRoundedRectangle(makeRR(r, rad), brush);
    }

    void strokeRound(D2D1_RECT_F r, float rad, D2D1_COLOR_F c, float w = 1.0f) {
        brush->SetColor(c);
        rt->DrawRoundedRectangle(makeRR(r, rad), brush, w);
    }

    void fillRoundGrad(D2D1_RECT_F r, float rad, D2D1_COLOR_F c0, D2D1_COLOR_F c1) {
        D2D1_GRADIENT_STOP stops[2] = { { 0.0f, c0 }, { 1.0f, c1 } };
        ComPtr<ID2D1GradientStopCollection> col;
        if (FAILED(rt->CreateGradientStopCollection(stops, 2, &col))) {
            fillRound(r, rad, c0);
            return;
        }
        ComPtr<ID2D1LinearGradientBrush> lg;
        if (SUCCEEDED(rt->CreateLinearGradientBrush(
            D2D1::LinearGradientBrushProperties(D2D1::Point2F(r.left, r.top), D2D1::Point2F(r.right, r.bottom)),
            col.Get(), &lg))) {
            rt->FillRoundedRectangle(makeRR(r, rad), lg.Get());
        } else {
            fillRound(r, rad, c0);
        }
    }

    void text(const std::wstring& s, D2D1_RECT_F r, IDWriteTextFormat* fmt, D2D1_COLOR_F c,
              DWRITE_TEXT_ALIGNMENT align = DWRITE_TEXT_ALIGNMENT_LEADING,
              DWRITE_PARAGRAPH_ALIGNMENT valign = DWRITE_PARAGRAPH_ALIGNMENT_CENTER,
              bool wrap = false) {
        if (s.empty() || !fmt) return;
        fmt->SetTextAlignment(align);
        fmt->SetParagraphAlignment(valign);
        fmt->SetWordWrapping(wrap ? DWRITE_WORD_WRAPPING_WRAP : DWRITE_WORD_WRAPPING_NO_WRAP);
        brush->SetColor(c);
        rt->DrawTextW(s.c_str(), (UINT32)s.size(), fmt, r, brush, D2D1_DRAW_TEXT_OPTIONS_CLIP);
    }

    // --- Crisp Vector Icons (Matching v6 Prototype 1:1) ---

    void drawHarmonicaLogo(D2D1_RECT_F r, const ThemePalette& th) {
        fillRoundGrad(r, 6.0f, th.primary, th.primary2);
        float w = r.right - r.left, h = r.bottom - r.top;
        D2D1_RECT_F body = D2D1::RectF(r.left + w * 0.18f, r.top + h * 0.30f, r.right - w * 0.18f, r.bottom - h * 0.30f);
        strokeRound(body, 2.5f, hexColor(0xFFFFFF), 1.6f);
        for (int i = 1; i <= 3; ++i) {
            float x = body.left + (body.right - body.left) * (i / 4.0f);
            drawLine(x, body.top + 2.0f, x, body.bottom - 2.0f, hexColor(0xFFFFFF), 1.3f);
        }
    }

    void drawMusicDisc(D2D1_RECT_F r, const ThemePalette& th) {
        fillRoundGrad(r, 8.0f, th.primary, th.primary2);
        float cx = (r.left + r.right) * 0.5f;
        float cy = (r.top + r.bottom) * 0.5f;
        brush->SetColor(hexColor(0xFFFFFF));
        // Double eighth note
        rt->DrawLine(D2D1::Point2F(cx - 4.5f, cy + 5.0f), D2D1::Point2F(cx - 4.5f, cy - 6.0f), brush, 1.8f);
        rt->DrawLine(D2D1::Point2F(cx + 5.5f, cy + 3.5f), D2D1::Point2F(cx + 5.5f, cy - 7.5f), brush, 1.8f);
        rt->DrawLine(D2D1::Point2F(cx - 4.8f, cy - 5.8f), D2D1::Point2F(cx + 5.8f, cy - 7.5f), brush, 2.2f);
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx - 6.5f, cy + 5.5f), 2.8f, 2.3f), brush);
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx + 3.5f, cy + 4.0f), 2.8f, 2.3f), brush);
    }

    void drawSearchIcon(float cx, float cy, D2D1_COLOR_F c) {
        brush->SetColor(c);
        rt->DrawEllipse(D2D1::Ellipse(D2D1::Point2F(cx - 1.2f, cy - 1.2f), 4.4f, 4.4f), brush, 1.4f);
        rt->DrawLine(D2D1::Point2F(cx + 2.0f, cy + 2.0f), D2D1::Point2F(cx + 5.4f, cy + 5.4f), brush, 1.5f);
    }

    void drawMoonOrSun(float cx, float cy, bool isDark, D2D1_COLOR_F c) {
        brush->SetColor(c);
        if (isDark) {
            // Sun icon
            rt->DrawEllipse(D2D1::Ellipse(D2D1::Point2F(cx, cy), 3.2f, 3.2f), brush, 1.4f);
            for (int i = 0; i < 8; ++i) {
                float a = i * 3.14159265f / 4.0f;
                rt->DrawLine(D2D1::Point2F(cx + cosf(a) * 4.8f, cy + sinf(a) * 4.8f),
                             D2D1::Point2F(cx + cosf(a) * 6.5f, cy + sinf(a) * 6.5f), brush, 1.2f);
            }
        } else {
            // Crescent moon icon
            ComPtr<ID2D1PathGeometry> g;
            if (SUCCEEDED(factory->CreatePathGeometry(&g))) {
                ComPtr<ID2D1GeometrySink> s;
                if (SUCCEEDED(g->Open(&s))) {
                    s->BeginFigure(D2D1::Point2F(cx + 0.5f, cy - 5.5f), D2D1_FIGURE_BEGIN_HOLLOW);
                    s->AddArc(D2D1::ArcSegment(D2D1::Point2F(cx + 5.5f, cy + 1.2f), D2D1::SizeF(5.5f, 5.5f), 0,
                                               D2D1_SWEEP_DIRECTION_COUNTER_CLOCKWISE, D2D1_ARC_SIZE_LARGE));
                    s->AddArc(D2D1::ArcSegment(D2D1::Point2F(cx + 0.5f, cy - 5.5f), D2D1::SizeF(4.4f, 4.4f), 0,
                                               D2D1_SWEEP_DIRECTION_CLOCKWISE, D2D1_ARC_SIZE_SMALL));
                    s->EndFigure(D2D1_FIGURE_END_CLOSED);
                    s->Close();
                    rt->DrawGeometry(g.Get(), brush, 1.35f);
                }
            }
        }
    }

    void drawGearIcon(float cx, float cy, float r, D2D1_COLOR_F c) {
        brush->SetColor(c);
        // Clean 8-tooth mechanical gear
        ComPtr<ID2D1PathGeometry> g;
        if (SUCCEEDED(factory->CreatePathGeometry(&g))) {
            ComPtr<ID2D1GeometrySink> s;
            if (SUCCEEDED(g->Open(&s))) {
                constexpr int TEETH = 8;
                constexpr float PI = 3.14159265f;
                float rOut = r;
                float rIn = r * 0.72f;
                bool started = false;
                for (int i = 0; i < TEETH; ++i) {
                    float a0 = (i * 2.0f * PI) / TEETH;
                    float step = (2.0f * PI) / TEETH;
                    float angs[4] = { a0, a0 + step * 0.24f, a0 + step * 0.44f, a0 + step * 0.76f };
                    float rads[4] = { rIn, rOut, rOut, rIn };
                    for (int k = 0; k < 4; ++k) {
                        D2D1_POINT_2F pt = D2D1::Point2F(cx + cosf(angs[k]) * rads[k], cy + sinf(angs[k]) * rads[k]);
                        if (!started) { s->BeginFigure(pt, D2D1_FIGURE_BEGIN_HOLLOW); started = true; }
                        else s->AddLine(pt);
                    }
                }
                s->EndFigure(D2D1_FIGURE_END_CLOSED);
                s->Close();
                rt->DrawGeometry(g.Get(), brush, 1.3f);
            }
        }
        rt->DrawEllipse(D2D1::Ellipse(D2D1::Point2F(cx, cy), r * 0.34f, r * 0.34f), brush, 1.3f);
    }

    void drawSpeakerIcon(float cx, float cy, D2D1_COLOR_F c) {
        brush->SetColor(c);
        ComPtr<ID2D1PathGeometry> g;
        if (SUCCEEDED(factory->CreatePathGeometry(&g))) {
            ComPtr<ID2D1GeometrySink> s;
            if (SUCCEEDED(g->Open(&s))) {
                s->BeginFigure(D2D1::Point2F(cx - 5.5f, cy - 2.2f), D2D1_FIGURE_BEGIN_HOLLOW);
                s->AddLine(D2D1::Point2F(cx - 2.6f, cy - 2.2f));
                s->AddLine(D2D1::Point2F(cx + 0.8f, cy - 5.0f));
                s->AddLine(D2D1::Point2F(cx + 0.8f, cy + 5.0f));
                s->AddLine(D2D1::Point2F(cx - 2.6f, cy + 2.2f));
                s->AddLine(D2D1::Point2F(cx - 5.5f, cy + 2.2f));
                s->EndFigure(D2D1_FIGURE_END_CLOSED);
                s->Close();
                rt->DrawGeometry(g.Get(), brush, 1.35f);
            }
        }
        // Sound wave arc
        ComPtr<ID2D1PathGeometry> w;
        if (SUCCEEDED(factory->CreatePathGeometry(&w))) {
            ComPtr<ID2D1GeometrySink> s;
            if (SUCCEEDED(w->Open(&s))) {
                s->BeginFigure(D2D1::Point2F(cx + 3.2f, cy - 2.8f), D2D1_FIGURE_BEGIN_HOLLOW);
                s->AddArc(D2D1::ArcSegment(D2D1::Point2F(cx + 3.2f, cy + 2.8f), D2D1::SizeF(3.6f, 3.6f), 0,
                                           D2D1_SWEEP_DIRECTION_CLOCKWISE, D2D1_ARC_SIZE_SMALL));
                s->EndFigure(D2D1_FIGURE_END_OPEN);
                s->Close();
                rt->DrawGeometry(w.Get(), brush, 1.35f);
            }
        }
    }

    void drawArrowNE(float cx, float cy, D2D1_COLOR_F c) {
        brush->SetColor(c);
        rt->DrawLine(D2D1::Point2F(cx - 3.5f, cy + 3.5f), D2D1::Point2F(cx + 3.5f, cy - 3.5f), brush, 1.6f);
        rt->DrawLine(D2D1::Point2F(cx - 1.5f, cy - 3.5f), D2D1::Point2F(cx + 3.5f, cy - 3.5f), brush, 1.6f);
        rt->DrawLine(D2D1::Point2F(cx + 3.5f, cy - 3.5f), D2D1::Point2F(cx + 3.5f, cy + 1.5f), brush, 1.6f);
    }

    void drawCheckbox(D2D1_RECT_F box, bool checked, const ThemePalette& th) {
        if (checked) {
            fillRound(box, 4.0f, th.primary);
            brush->SetColor(hexColor(0xFFFFFF));
            float x0 = box.left + 3.2f, y0 = (box.top + box.bottom) * 0.5f;
            float x1 = (box.left + box.right) * 0.44f, y1 = box.bottom - 3.2f;
            float x2 = box.right - 3.0f, y2 = box.top + 3.6f;
            rt->DrawLine(D2D1::Point2F(x0, y0), D2D1::Point2F(x1, y1), brush, 1.8f);
            rt->DrawLine(D2D1::Point2F(x1, y1), D2D1::Point2F(x2, y2), brush, 1.8f);
        } else {
            fillRound(box, 4.0f, th.inputBg);
            strokeRound(box, 4.0f, th.borderStrong, 1.2f);
        }
    }

    // Official MidiShow Sky-Blue Oval Emblem (#33AAE5 + iconic white angled slots)
    void drawMidiShowEmblem(D2D1_RECT_F box, const ThemePalette& th) {
        fillRound(box, 12.0f, hexColor(0xFFFFFF));
        strokeRound(box, 12.0f, th.border, 1.0f);

        float cx = (box.left + box.right) * 0.5f;
        float cy = (box.top + box.bottom) * 0.5f;
        float rx = (box.right - box.left) * 0.36f;
        float ry = (box.bottom - box.top) * 0.285f;

        // Outer signature #33AAE5 ellipse
        brush->SetColor(hexColor(0x33AAE5));
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx, cy), rx, ry), brush);

        // Tilted inner white sound-oval ring & dual angled diagonal bars (faithful to s.midishow.net logo.svg)
        D2D1_MATRIX_3X2_F oldTf;
        rt->GetTransform(&oldTf);
        rt->SetTransform(D2D1::Matrix3x2F::Rotation(32.0f, D2D1::Point2F(cx, cy)) * oldTf);

        brush->SetColor(hexColor(0xFFFFFF));
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx, cy), rx * 0.72f, ry * 0.66f), brush);

        // Two signature #33AAE5 angled cutouts (like piano keys inside the wave disc)
        brush->SetColor(hexColor(0x33AAE5));
        float kw = rx * 0.15f;
        rt->FillRoundedRectangle(D2D1::RoundedRect(D2D1::RectF(cx - rx * 0.36f, cy - ry * 0.05f, cx - rx * 0.36f + kw, cy + ry * 0.92f), 2.0f, 2.0f), brush);
        rt->FillRoundedRectangle(D2D1::RoundedRect(D2D1::RectF(cx + rx * 0.22f, cy - ry * 0.05f, cx + rx * 0.22f + kw, cy + ry * 0.92f), 2.0f, 2.0f), brush);

        rt->SetTransform(oldTf);
    }

    // Crisp GitHub Octocat Badge
    void drawGitHubEmblem(D2D1_RECT_F box) {
        fillRound(box, 12.0f, hexColor(0x161B22));
        float cx = (box.left + box.right) * 0.5f;
        float cy = (box.top + box.bottom) * 0.5f;
        brush->SetColor(hexColor(0xFFFFFF));
        // Clean Octocat silhouette: head circle + ears + lower torso
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx, cy - 1.5f), 11.0f, 10.2f), brush);
        // Ears
        ComPtr<ID2D1PathGeometry> ears;
        if (SUCCEEDED(factory->CreatePathGeometry(&ears))) {
            ComPtr<ID2D1GeometrySink> s;
            if (SUCCEEDED(ears->Open(&s))) {
                s->BeginFigure(D2D1::Point2F(cx - 8.5f, cy - 6.5f), D2D1_FIGURE_BEGIN_FILLED);
                s->AddLine(D2D1::Point2F(cx - 7.5f, cy - 13.0f));
                s->AddLine(D2D1::Point2F(cx - 2.2f, cy - 10.5f));
                s->EndFigure(D2D1_FIGURE_END_CLOSED);

                s->BeginFigure(D2D1::Point2F(cx + 8.5f, cy - 6.5f), D2D1_FIGURE_BEGIN_FILLED);
                s->AddLine(D2D1::Point2F(cx + 7.5f, cy - 13.0f));
                s->AddLine(D2D1::Point2F(cx + 2.2f, cy - 10.5f));
                s->EndFigure(D2D1_FIGURE_END_CLOSED);
                s->Close();
                rt->FillGeometry(ears.Get(), brush);
            }
        }
        // Subtle dark cutout inside face for classic cat look + neck
        brush->SetColor(hexColor(0x161B22));
        rt->FillRoundedRectangle(D2D1::RoundedRect(D2D1::RectF(cx - 6.2f, cy - 3.0f, cx + 6.2f, cy + 4.0f), 3.4f, 3.4f), brush);
        brush->SetColor(hexColor(0xFFFFFF));
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx - 2.6f, cy + 0.3f), 1.4f, 1.8f), brush);
        rt->FillEllipse(D2D1::Ellipse(D2D1::Point2F(cx + 2.6f, cy + 0.3f), 1.4f, 1.8f), brush);
        rt->FillRoundedRectangle(D2D1::RoundedRect(D2D1::RectF(cx - 4.5f, cy + 7.5f, cx + 4.5f, cy + 13.5f), 2.5f, 2.5f), brush);
    }
};

} // namespace kq
