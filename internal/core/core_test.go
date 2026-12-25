package core

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestJianpuParserAndMapping(t *testing.T) {
	s := Song{
		Title:    "自检",
		Tonic:    "C",
		Octave:   5,
		BPM:      120,
		HalfStep: true,
		Score:    "// 测试曲 · 120 BPM\n_5 1 #4 ^1 ^2:2 0:1",
	}
	hdr := ExtractHeader(s.Score)
	if hdr.Title != "测试曲" || hdr.BPM != 120 {
		t.Fatalf("unexpected header: %+v", hdr)
	}

	res := RenderSongPlan(s, 0, true)
	if !res.OK {
		t.Fatalf("render failed: %s", res.Error)
	}
	if len(res.Notes) != 5 {
		t.Fatalf("expected 5 notes, got %d", len(res.Notes))
	}
	// _5 -> MouseLeft + 'B'
	if res.Notes[0].KeyChar != 'B' || res.Notes[0].MouseMask != MouseLeft {
		t.Fatalf("note 0 mismatch: %+v", res.Notes[0])
	}
	// 1 -> MouseNone + 'Z'
	if res.Notes[1].KeyChar != 'Z' || res.Notes[1].MouseMask != MouseNone {
		t.Fatalf("note 1 mismatch: %+v", res.Notes[1])
	}
	// #4 -> MouseMid + 'V'
	if res.Notes[2].KeyChar != 'V' || res.Notes[2].MouseMask != MouseMid {
		t.Fatalf("note 2 mismatch: %+v", res.Notes[2])
	}
	// ^1 -> MouseNone + ','
	if res.Notes[3].KeyChar != ',' || res.Notes[3].MouseMask != MouseNone {
		t.Fatalf("note 3 mismatch: %+v", res.Notes[3])
	}
	// ^2 -> MouseRight + 'X'
	if res.Notes[4].KeyChar != 'X' || res.Notes[4].MouseMask != MouseRight {
		t.Fatalf("note 4 mismatch: %+v", res.Notes[4])
	}

	// Disallow half-steps rejects #4
	noSharp := RenderSongPlan(s, 0, false)
	if noSharp.OK {
		t.Fatalf("expected error when allowHalfStep=false on #4")
	}
}

func TestHotkeyValidation(t *testing.T) {
	if v := ValidateHotkeyConfig(DefaultHotkeyConfig()); !v.OK {
		t.Fatalf("default hotkeys should be valid: %s", v.Error)
	}
	dup := HotkeyConfig{PlayPause: "F1", Resume: "F1", Stop: "F10", Enabled: true}
	if v := ValidateHotkeyConfig(dup); v.OK {
		t.Fatalf("duplicate hotkeys must be rejected")
	}
	bad := HotkeyConfig{PlayPause: "A", Resume: "F2", Stop: "F10", Enabled: true}
	if v := ValidateHotkeyConfig(bad); v.OK {
		t.Fatalf("unsupported key must be rejected")
	}
}

func TestMidiImportAndRoundTrip(t *testing.T) {
	// Build a minimal valid SMF format 0 MIDI with 4 notes (C5 D5 E5 G5)
	var trk bytes.Buffer
	// Tempo meta event 500000 us/beat (120 BPM)
	trk.Write([]byte{0x00, 0xFF, 0x51, 0x03, 0x07, 0xA1, 0x20})
	for _, p := range []byte{72, 74, 76, 79} {
		trk.Write([]byte{0x00, 0x90, p, 96})
		trk.Write([]byte{0x83, 0x60, 0x80, p, 0}) // 480 ticks (1 beat at 480 TPQ)
	}
	trk.Write([]byte{0x00, 0xFF, 0x2F, 0x00})

	var smf bytes.Buffer
	smf.WriteString("MThd")
	_ = binary.Write(&smf, binary.BigEndian, uint32(6))
	_ = binary.Write(&smf, binary.BigEndian, uint16(0))
	_ = binary.Write(&smf, binary.BigEndian, uint16(1))
	_ = binary.Write(&smf, binary.BigEndian, uint16(480))
	smf.WriteString("MTrk")
	_ = binary.Write(&smf, binary.BigEndian, uint32(trk.Len()))
	smf.Write(trk.Bytes())

	res := ImportMidiBytes(smf.Bytes(), "测试MIDI")
	if !res.OK {
		t.Fatalf("MIDI import failed: %s", res.Error)
	}
	if res.Song.BPM != 120 {
		t.Fatalf("expected 120 BPM, got %d", res.Song.BPM)
	}
	plan := RenderSongPlan(res.Song, 0, true)
	if !plan.OK || len(plan.Notes) != 4 {
		t.Fatalf("expected 4 notes from imported MIDI, got ok=%v count=%d err=%s", plan.OK, len(plan.Notes), plan.Error)
	}
}

func TestLibraryStorePortableAndQuarantine(t *testing.T) {
	tmp := t.TempDir()
	store := NewLibraryStore(tmp)
	if warn := store.LoadAll(); warn != "" {
		t.Fatalf("unexpected warn on clean init: %s", warn)
	}
	if store.Settings.Speed != 0.75 || store.Settings.DarkTheme {
		t.Fatalf("unexpected defaults: %+v", store.Settings)
	}
	if len(store.Songs) != 7 {
		t.Fatalf("expected 7 built-in songs, got %d", len(store.Songs))
	}

	// Corrupt settings.json -> quarantine & fallback
	setPath := filepath.Join(tmp, "settings.json")
	if err := os.WriteFile(setPath, []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	store2 := NewLibraryStore(tmp)
	warn := store2.LoadAll()
	if warn == "" {
		t.Fatalf("expected corruption warning")
	}
	if store2.Settings.Speed != 0.75 {
		t.Fatalf("expected default speed restored after quarantine")
	}
}

func TestWinInputStructSizeX64(t *testing.T) {
	// On 64-bit Windows, INPUT must be exactly 40 bytes for SendInput to succeed.
	if unsafe.Sizeof(winInput{}) != 40 {
		t.Fatalf("winInput size = %d, want 40", unsafe.Sizeof(winInput{}))
	}
}
