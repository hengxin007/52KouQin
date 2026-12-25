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
	if len(store.Songs) != 1 {
		t.Fatalf("expected 1 built-in song, got %d", len(store.Songs))
	}
	if store.Songs[0].Title != "嘉豪小曲三角洲适配版" {
		t.Fatalf("unexpected built-in song title: %q", store.Songs[0].Title)
	}
	builtInPlan := RenderSongPlan(store.Songs[0], 0, true)
	if !builtInPlan.OK || len(builtInPlan.Notes) == 0 {
		t.Fatalf("built-in song render failed: ok=%v err=%s", builtInPlan.OK, builtInPlan.Error)
	}
	t.Logf("Built-in song %q: %s%d %d BPM, %d notes, dur=%.2fs, low=%d sharp=%d high=%d",
		store.Songs[0].Title, store.Songs[0].Tonic, store.Songs[0].Octave, store.Songs[0].BPM,
		len(builtInPlan.Notes), builtInPlan.TotalDurationSec,
		builtInPlan.LowCount, builtInPlan.SharpCount, builtInPlan.HighCount)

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

func buildTestSMF(format uint16, tpq uint16, tracks ...[]byte) []byte {
	var smf bytes.Buffer
	smf.WriteString("MThd")
	_ = binary.Write(&smf, binary.BigEndian, uint32(6))
	_ = binary.Write(&smf, binary.BigEndian, format)
	_ = binary.Write(&smf, binary.BigEndian, uint16(len(tracks)))
	_ = binary.Write(&smf, binary.BigEndian, tpq)
	for _, trk := range tracks {
		smf.WriteString("MTrk")
		_ = binary.Write(&smf, binary.BigEndian, uint32(len(trk)))
		smf.Write(trk)
	}
	return smf.Bytes()
}

func writeVLQ(buf *bytes.Buffer, v int) {
	var tmp [4]byte
	n := 0
	tmp[n] = byte(v & 0x7F)
	n++
	v >>= 7
	for v > 0 {
		tmp[n] = byte((v & 0x7F) | 0x80)
		n++
		v >>= 7
	}
	for i := n - 1; i >= 0; i-- {
		buf.WriteByte(tmp[i])
	}
}

func TestMidiSmartTonicAndMultiTrackSelection(t *testing.T) {
	// Track 0: tempo + bass accompaniment (C3, G3, C3, G3 - low notes, unnamed)
	var t0 bytes.Buffer
	t0.Write([]byte{0x00, 0xFF, 0x51, 0x03, 0x07, 0xA1, 0x20}) // 120 BPM
	for _, p := range []byte{48, 55, 48, 55, 48, 55} {
		t0.Write([]byte{0x00, 0x90, p, 80})
		writeVLQ(&t0, 480)
		t0.Write([]byte{0x80, p, 0})
	}
	t0.Write([]byte{0x00, 0xFF, 0x2F, 0x00})

	// Track 1: named "Vocal Melody" in D major (D5 E5 F#5 G5 A5 B5 C#6 D6)
	var t1 bytes.Buffer
	name := "Vocal Melody"
	t1.Write([]byte{0x00, 0xFF, 0x03, byte(len(name))})
	t1.WriteString(name)
	for _, p := range []byte{74, 76, 78, 79, 81, 83, 85, 86} {
		t1.Write([]byte{0x00, 0x91, p, 100})
		writeVLQ(&t1, 480)
		t1.Write([]byte{0x81, p, 0})
	}
	t1.Write([]byte{0x00, 0xFF, 0x2F, 0x00})

	smf := buildTestSMF(1, 480, t0.Bytes(), t1.Bytes())

	// Inspect tracks via temp file
	midPath := filepath.Join(t.TempDir(), "multi.mid")
	if err := os.WriteFile(midPath, smf, 0o644); err != nil {
		t.Fatal(err)
	}
	insp := InspectMidiFile(midPath)
	if !insp.OK {
		t.Fatalf("InspectMidiFile failed: %s", insp.Error)
	}
	if len(insp.Tracks) != 2 {
		t.Fatalf("expected 2 non-drum tracks, got %d", len(insp.Tracks))
	}
	if insp.AutoTrack != 1 {
		t.Fatalf("expected Track 1 ('Vocal Melody') recommended, got %d (%+v)", insp.AutoTrack, insp.Tracks)
	}
	if insp.Tracks[1].Name != "Vocal Melody" {
		t.Fatalf("expected track name 'Vocal Melody', got %q", insp.Tracks[1].Name)
	}

	// Auto-import should pick Track 1 AND auto-detect Tonic "D" (0 sharps!)
	res := ImportMidiBytes(smf, "D大调测试")
	if !res.OK {
		t.Fatalf("ImportMidiBytes failed: %s", res.Error)
	}
	if res.Song.Tonic != "D" {
		t.Fatalf("expected smart tonic 'D' for D-major scale, got %q", res.Song.Tonic)
	}
	plan := RenderSongPlan(res.Song, 0, false)
	if !plan.OK || plan.SharpCount != 0 {
		t.Fatalf("expected 0 sharp notes with Tonic D, got ok=%v sharps=%d err=%s", plan.OK, plan.SharpCount, plan.Error)
	}

	// Explicit manual import of Track 0 should return 6 notes
	resT0 := ImportMidiBytesTrack(smf, "低音轨测试", 0)
	if !resT0.OK {
		t.Fatalf("ImportMidiBytesTrack(0) failed: %s", resT0.Error)
	}
	plan0 := RenderSongPlan(resT0.Song, 0, true)
	if !plan0.OK || len(plan0.Notes) != 6 {
		t.Fatalf("expected 6 notes from Track 0, got %d (err=%s)", len(plan0.Notes), plan0.Error)
	}
}

func TestMidiMultiTempoAndTriplets(t *testing.T) {
	// Tempo 1: 120 BPM (500000 us/beat) for 1 beat, then Tempo 2: 60 BPM (1000000 us/beat)
	var trk bytes.Buffer
	trk.Write([]byte{0x00, 0xFF, 0x51, 0x03, 0x07, 0xA1, 0x20}) // tick 0: 120 BPM
	trk.Write([]byte{0x00, 0x90, 72, 96})
	writeVLQ(&trk, 480) // 1 beat at 120 BPM = 0.5s
	trk.Write([]byte{0x80, 72, 0})
	// Switch to 60 BPM at tick 480
	trk.Write([]byte{0x00, 0xFF, 0x51, 0x03, 0x0F, 0x42, 0x40}) // 1000000 us/beat
	trk.Write([]byte{0x00, 0x90, 74, 96})
	writeVLQ(&trk, 480) // 1 beat at 60 BPM = 1.0s
	trk.Write([]byte{0x80, 74, 0})
	trk.Write([]byte{0x00, 0xFF, 0x2F, 0x00})

	smf := buildTestSMF(0, 480, trk.Bytes())
	res := ImportMidiBytes(smf, "变速测试")
	if !res.OK {
		t.Fatalf("multi-tempo import failed: %s", res.Error)
	}
	plan := RenderSongPlan(res.Song, 0, true)
	if !plan.OK || len(plan.Notes) != 2 {
		t.Fatalf("expected 2 notes, got %d", len(plan.Notes))
	}
	// Total duration should be ~1.5s (0.5s + 1.0s), not 1.0s (which single-tempo would produce)
	if plan.TotalDurationSec < 1.35 || plan.TotalDurationSec > 1.65 {
		t.Fatalf("expected ~1.5s multi-tempo duration, got %.3fs", plan.TotalDurationSec)
	}

	// Verify triplet formatting helper
	if got := formatBeatsSuffix(1.0 / 3.0); got != ":1/3" {
		t.Fatalf("expected ':1/3' for triplet, got %q", got)
	}
	if got := formatBeatsSuffix(2.0 / 3.0); got != ":2/3" {
		t.Fatalf("expected ':2/3' for 2/3 triplet, got %q", got)
	}
}

func TestRecommendTransposeAndLibraryCRUD(t *testing.T) {
	// A melody in C5 that has lots of sharps (#1 #2 #4 #5 #6 = Db major -> -1 semitone becomes C major!)
	s := Song{
		Title:    "半音很多",
		Tonic:    "C",
		Octave:   5,
		BPM:      110,
		HalfStep: true,
		Score:    "#1 #2 4 #4 #5 #6 1 #1",
	}
	bestT, res, ok := RecommendTranspose(s, true)
	if !ok || !res.OK {
		t.Fatalf("RecommendTranspose failed: ok=%v err=%s", ok, res.Error)
	}
	if bestT != -1 {
		t.Fatalf("expected recommended transpose -1, got %d (sharps=%d)", bestT, res.SharpCount)
	}
	if res.SharpCount != 0 {
		t.Fatalf("expected 0 sharps after transpose -1, got %d", res.SharpCount)
	}

	// LibraryStore Rename, Delete & LastSongID persistence
	tmp := t.TempDir()
	store := NewLibraryStore(tmp)
	store.LoadAll()
	origID := store.Songs[0].ID
	if !store.RenameSong(origID, "嘉豪小曲 · 定制版") {
		t.Fatalf("RenameSong returned false")
	}
	store.Settings.LastSongID = origID
	_ = store.SaveSettings()

	findSong := func(st *LibraryStore, id string) *Song {
		for i := range st.Songs {
			if st.Songs[i].ID == id {
				return &st.Songs[i]
			}
		}
		return nil
	}

	reloaded := NewLibraryStore(tmp)
	reloaded.LoadAll()
	if reloaded.Settings.LastSongID != origID {
		t.Fatalf("expected LastSongID %q, got %q", origID, reloaded.Settings.LastSongID)
	}
	if got := findSong(reloaded, origID); got == nil || got.Title != "嘉豪小曲 · 定制版" {
		t.Fatalf("expected renamed title persisted, got %+v", got)
	}
	if !reloaded.DeleteSong(origID) {
		t.Fatalf("DeleteSong returned false")
	}
	if findSong(reloaded, origID) != nil {
		t.Fatalf("deleted song still found")
	}
}

func TestModifierLeadTimingAndBreakpoint(t *testing.T) {
	if modifierLeadWallSec(MouseLeft) != 0.012 {
		t.Fatalf("expected 12ms lead for MouseLeft, got %v", modifierLeadWallSec(MouseLeft))
	}
	if modifierLeadWallSec(MouseRight) != 0.012 {
		t.Fatalf("expected 12ms lead for MouseRight, got %v", modifierLeadWallSec(MouseRight))
	}
	if modifierLeadWallSec(MouseMid) != 0.008 {
		t.Fatalf("expected 8ms lead for MouseMid, got %v", modifierLeadWallSec(MouseMid))
	}
	if modifierLeadWallSec(MouseNone) != 0 {
		t.Fatalf("expected 0 lead for MouseNone, got %v", modifierLeadWallSec(MouseNone))
	}

	p := NewHarmonicaPlayer()
	p.SetBreakpoint("song-1", 10.0, 20.0, 1.0)
	snap := p.Snapshot()
	if !snap.HasBreakpoint || snap.BreakpointSec != 10.0 || snap.ElapsedSec != 10.0 || snap.TotalSec != 20.0 {
		t.Fatalf("unexpected breakpoint snapshot: %+v", snap)
	}
}
