package app

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/hengxin007/52KouQing/internal/core"
)

func saveTesterPNG(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatalf("tester returned nil image for %s", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestTypeScaleCrispnessFloor(t *testing.T) {
	ts100 := ResolveTypeScale(1.0)
	if ts100.Hero != 29 || ts100.Body != 14.5 || ts100.Control != 13.5 || ts100.Caption != 12.5 {
		t.Fatalf("unexpected 100%% TypeScale: %+v", ts100)
	}
	ts90 := ResolveTypeScale(0.9)
	if ts90.Caption < 12.0 || ts90.Control < 13.0 || ts90.Body < 13.5 {
		t.Fatalf("90%% TypeScale violated floor: %+v", ts90)
	}
	ts125 := ResolveTypeScale(1.25)
	if ts125.Hero <= ts100.Hero || ts125.Body <= ts100.Body {
		t.Fatalf("125%% TypeScale should scale up: %+v", ts125)
	}
}

func TestKanoUINavigationAndInteractions(t *testing.T) {
	dir := t.TempDir()
	store := core.NewLibraryStore(dir)
	store.LoadAll()
	a := New(store, "")
	defer a.Shutdown()

	tt := ui.NewTester(a.View, 1060, 720)
	tt.Advance(250 * time.Millisecond)

	capture := os.Getenv("CAPTURE_DOCS_SHOTS") == "1"
	docsDir := filepath.Join("..", "..", "docs")

	if !tt.HasText("三角洲口琴") {
		t.Fatalf("expected hero heading on initial library view")
	}
	if capture {
		saveTesterPNG(t, tt, filepath.Join(docsDir, "screenshot-light.png"))
	}

	// Click Resources rail button
	if err := tt.Click("曲谱与开源资源"); err != nil {
		t.Fatalf("click Resources rail failed: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("MidiShow 曲谱站") || !tt.HasText("52KouQing 开源仓库") {
		t.Fatalf("expected MidiShow and GitHub cards on Resources view, texts=%v", tt.Texts())
	}
	if capture {
		saveTesterPNG(t, tt, filepath.Join(docsDir, "screenshot-resources.png"))
	}

	// Click Diagnostics rail button
	if err := tt.Click("环境诊断与自检"); err != nil {
		t.Fatalf("click Diagnostics rail failed: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("SendInput 环回自检") {
		t.Fatalf("expected Diagnostics view")
	}

	// Click Import rail button
	if err := tt.Click("导入与粘贴简谱"); err != nil {
		t.Fatalf("click Import rail failed: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("导入与简谱工作台") {
		t.Fatalf("expected Import view")
	}

	// Click Settings rail button
	if err := tt.Click("偏好设置"); err != nil {
		t.Fatalf("click Settings rail failed: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("强调色风格") || !tt.HasText("界面缩放 / 字号密度") || !tt.HasText("全局热键") {
		t.Fatalf("expected Settings view with UI scale option")
	}
	if capture {
		saveTesterPNG(t, tt, filepath.Join(docsDir, "screenshot-settings.png"))
	}

	// Test clicking 110% UI scale & persistence
	if err := tt.Click("界面缩放 110%"); err != nil {
		t.Fatalf("click UI scale 110%% failed: %v", err)
	}
	tt.Advance(120 * time.Millisecond)
	if math.Abs(a.uiScale.Peek()-1.10) > 0.001 {
		t.Fatalf("expected uiScale 1.10, got %v", a.uiScale.Peek())
	}
	reloaded := core.NewLibraryStore(dir)
	reloaded.LoadAll()
	if math.Abs(reloaded.Settings.UIScale-1.10) > 0.001 {
		t.Fatalf("expected persisted uiScale 1.10, got %v", reloaded.Settings.UIScale)
	}
	// Restore 100% before capturing Dark & Command Palette
	if err := tt.Click("界面缩放 100%"); err != nil {
		t.Fatalf("click UI scale 100%% failed: %v", err)
	}
	tt.Advance(120 * time.Millisecond)

	// Switch back to Library & verify Dark Mode rendering
	if err := tt.Click("曲库演奏"); err != nil {
		t.Fatalf("click Library rail failed: %v", err)
	}
	tt.Advance(250 * time.Millisecond)

	if capture {
		tt.SetDark(true)
		a.darkTheme.Set(true)
		tt.Advance(250 * time.Millisecond)
		saveTesterPNG(t, tt, filepath.Join(docsDir, "screenshot-dark.png"))
		tt.SetDark(false)
		a.darkTheme.Set(false)
		tt.Advance(200 * time.Millisecond)
	}

	// Filter to keyboard-only songs
	if err := tt.Click("纯键盘"); err != nil {
		t.Fatalf("click filter 纯键盘 failed: %v", err)
	}
	tt.Advance(120 * time.Millisecond)
	if !tt.HasText("（三角洲口琴适配）小星星") {
		t.Fatalf("expected 小星星 in 纯键盘 filter")
	}
	_ = tt.Click("全部")
	tt.Advance(120 * time.Millisecond)

	// Open Ctrl+K command palette via titlebar trigger
	if err := tt.Click("快捷搜索与命令 (Ctrl+K)"); err != nil {
		t.Fatalf("click Ctrl+K trigger failed: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("快捷操作") {
		t.Fatalf("expected Command Palette open")
	}
	if capture {
		saveTesterPNG(t, tt, filepath.Join(docsDir, "screenshot-palette.png"))
	}

	// Verify zero untracked signal reads!
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads found: %v", u)
	}
}
