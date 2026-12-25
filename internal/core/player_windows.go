//go:build windows

package core

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32DLL = windows.NewLazySystemDLL("user32.dll")
	winmmDLL  = windows.NewLazySystemDLL("winmm.dll")

	procSendInput                = user32DLL.NewProc("SendInput")
	procGetAsyncKeyState         = user32DLL.NewProc("GetAsyncKeyState")
	procGetKeyboardLayout        = user32DLL.NewProc("GetKeyboardLayout")
	procVkKeyScanExW             = user32DLL.NewProc("VkKeyScanExW")
	procMapVirtualKeyExW         = user32DLL.NewProc("MapVirtualKeyExW")
	procGetForegroundWindow      = user32DLL.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = user32DLL.NewProc("SetForegroundWindow")
	procGetWindowTextW           = user32DLL.NewProc("GetWindowTextW")
	procGetWindowThreadProcessID = user32DLL.NewProc("GetWindowThreadProcessId")
	procRegisterClassW           = user32DLL.NewProc("RegisterClassW")
	procCreateWindowExW          = user32DLL.NewProc("CreateWindowExW")
	procDestroyWindow            = user32DLL.NewProc("DestroyWindow")
	procDefWindowProcW           = user32DLL.NewProc("DefWindowProcW")

	procTimeBeginPeriod = winmmDLL.NewProc("timeBeginPeriod")
	procTimeEndPeriod   = winmmDLL.NewProc("timeEndPeriod")
)

const (
	inputMouse    = 0
	inputKeyboard = 1

	keyeventfKeyUp    = 0x0002
	keyeventfScanCode = 0x0008

	mouseeventfLeftDown   = 0x0002
	mouseeventfLeftUp     = 0x0004
	mouseeventfRightDown  = 0x0008
	mouseeventfRightUp    = 0x0010
	mouseeventfMiddleDown = 0x0020
	mouseeventfMiddleUp   = 0x0040

	mapvkVKToVSC = 0

	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12
	vkEscape  = 0x1B
	vkLWin    = 0x5B
	vkRWin    = 0x5C
	vkF1      = 0x70

	secMandatoryMediumRID = 0x00002000
	secMandatoryHighRID   = 0x00003000
	secMandatorySystemRID = 0x00004000

	// Calibrated real-game harmonica timing safeguards (wall-clock seconds)
	minHoldWallSec       = 0.035 // Minimum hold duration so frame-polled games don't drop notes
	minTapWallSec        = 0.020 // Hard floor on extremely tight consecutive notes
	releaseGapWallSec    = 0.015 // Gap before next note so notes don't slur/stick
	repeatKeyGapWallSec  = 0.030 // Same scale key repeat release gap to prevent swallowed repeats
	modHoldMaxWallSec    = 0.500 // Max gap to retain Right/Middle modifiers across notes
	maxNoteLatenessSec   = 0.250 // Protective abort if system freezes > 250ms
)

// modifierLeadWallSec returns how early mouse modifiers should press before the scale key.
func modifierLeadWallSec(mask MouseMod) float64 {
	if mask&(MouseLeft|MouseRight) != 0 {
		return 0.012 // 12ms lead for octave shift
	}
	if mask&MouseMid != 0 {
		return 0.008 // 8ms lead for sharp semitone
	}
	return 0
}

// winMouseInput matches Windows MOUSEINPUT on x64 (32 bytes).
type winMouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	_pad        uint32
	dwExtraInfo uintptr
}

// winKeybdInput matches Windows KEYBDINPUT on x64 (24 bytes).
type winKeybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	_pad        uint32
	dwExtraInfo uintptr
}

// winInput matches Windows INPUT on x64 (exactly 40 bytes).
type winInput struct {
	typ  uint32
	_pad uint32
	mi   winMouseInput // largest union arm (32 bytes)
}

func isKeyDown(vk int) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (uint16(r) & 0x8000) != 0
}

func charToScanCode(ch byte) (scan uint16, vk uint16, ok bool) {
	hkl, _, _ := procGetKeyboardLayout.Call(0)
	vkRes, _, _ := procVkKeyScanExW.Call(uintptr(uint16(ch)), hkl)
	if int16(vkRes) == -1 {
		return 0, 0, false
	}
	vk = uint16(vkRes & 0xFF)
	sc, _, _ := procMapVirtualKeyExW.Call(uintptr(vk), mapvkVKToVSC, hkl)
	if sc == 0 {
		return 0, 0, false
	}
	return uint16(sc), vk, true
}

func sendKeyScan(scan uint16, down bool) bool {
	var in winInput
	in.typ = inputKeyboard
	ki := (*winKeybdInput)(unsafe.Pointer(&in.mi))
	ki.wScan = scan
	ki.dwFlags = keyeventfScanCode
	if !down {
		ki.dwFlags |= keyeventfKeyUp
	}
	r, _, _ := procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
	return r == 1
}

func sendMouseButton(btn MouseMod, down bool) bool {
	var in winInput
	in.typ = inputMouse
	switch btn {
	case MouseLeft:
		if down {
			in.mi.dwFlags = mouseeventfLeftDown
		} else {
			in.mi.dwFlags = mouseeventfLeftUp
		}
	case MouseMid:
		if down {
			in.mi.dwFlags = mouseeventfMiddleDown
		} else {
			in.mi.dwFlags = mouseeventfMiddleUp
		}
	case MouseRight:
		if down {
			in.mi.dwFlags = mouseeventfRightDown
		} else {
			in.mi.dwFlags = mouseeventfRightUp
		}
	default:
		return true
	}
	r, _, _ := procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
	return r == 1
}

// heldGuard tracks pressed keyboard scan code and mouse modifiers so every
// pressed button is deterministically released on note end, pause, or abort.
type heldGuard struct {
	dryRun           bool
	heldScan         uint16
	heldMouseMask    MouseMod
	lastReleasedScan uint16
	lastReleasedAt   time.Time
}

// syncMouse adjusts currently held mouse modifiers to target.
// Returns (anyNewlyPressed, sendOK).
func (h *heldGuard) syncMouse(target MouseMod) (bool, bool) {
	if h.dryRun {
		newly := (target & ^h.heldMouseMask) != 0
		h.heldMouseMask = target
		return newly, true
	}
	release := h.heldMouseMask & ^target
	press := target & ^h.heldMouseMask

	// Release unwanted modifiers first (always release Left first)
	for _, m := range []MouseMod{MouseLeft, MouseMid, MouseRight} {
		if release&m != 0 {
			if !sendMouseButton(m, false) {
				return false, false
			}
			h.heldMouseMask &^= m
		}
	}

	newly := false
	for _, m := range []MouseMod{MouseLeft, MouseRight, MouseMid} {
		if press&m != 0 {
			if !sendMouseButton(m, true) {
				return false, false
			}
			h.heldMouseMask |= m
			newly = true
		}
	}
	return newly, true
}

func (h *heldGuard) pressKey(scan uint16) bool {
	if scan == 0 {
		return true
	}
	if h.dryRun {
		h.heldScan = scan
		return true
	}
	if !sendKeyScan(scan, true) {
		return false
	}
	h.heldScan = scan
	return true
}

func (h *heldGuard) releaseKey() bool {
	if h.heldScan == 0 {
		return true
	}
	sc := h.heldScan
	h.heldScan = 0
	h.lastReleasedScan = sc
	h.lastReleasedAt = time.Now()
	if h.dryRun {
		return true
	}
	return sendKeyScan(sc, false)
}

func (h *heldGuard) releaseAll() {
	if h.dryRun {
		h.heldScan = 0
		h.heldMouseMask = MouseNone
		return
	}
	// Release scale key first, then mouse modifiers in reverse order
	if h.heldScan != 0 {
		sc := h.heldScan
		h.heldScan = 0
		h.lastReleasedScan = sc
		h.lastReleasedAt = time.Now()
		sendKeyScan(sc, false)
	}
	for _, m := range []MouseMod{MouseMid, MouseRight, MouseLeft} {
		if h.heldMouseMask&m != 0 {
			sendMouseButton(m, false)
			h.heldMouseMask &^= m
		}
	}
}

func queryProcessIntegrityRID(proc windows.Handle) uint32 {
	var token windows.Token
	if err := windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &token); err != nil {
		return 0
	}
	defer token.Close()

	var needed uint32
	_ = windows.GetTokenInformation(token, windows.TokenIntegrityLevel, nil, 0, &needed)
	if needed == 0 {
		return 0
	}
	buf := make([]byte, needed)
	if err := windows.GetTokenInformation(token, windows.TokenIntegrityLevel, &buf[0], needed, &needed); err != nil {
		return 0
	}
	til := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&buf[0]))
	if til == nil || til.Label.Sid == nil {
		return 0
	}
	cnt := til.Label.Sid.SubAuthorityCount()
	if cnt == 0 {
		return 0
	}
	return til.Label.Sid.SubAuthority(uint32(cnt - 1))
}

func integrityLabel(rid uint32) string {
	switch {
	case rid >= secMandatorySystemRID:
		return "System (0x4000)"
	case rid >= secMandatoryHighRID:
		return "High / 管理员 (0x3000)"
	case rid >= secMandatoryMediumRID:
		return "Medium / 标准用户 (0x2000)"
	case rid > 0:
		return "Low (0x1000)"
	default:
		return "未知"
	}
}

func desktopModifierHeld() bool {
	return isKeyDown(vkShift) || isKeyDown(vkControl) || isKeyDown(vkMenu) || isKeyDown(vkLWin) || isKeyDown(vkRWin)
}

func getForegroundWindow() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	return hwnd
}

func getWindowTitle(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	var buf [512]uint16
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

type HarmonicaPlayer struct {
	mu            sync.Mutex
	onState       func(PlaySnapshot)
	onFinish      func(bool)
	state         PlayState
	currentSongID string
	countdownLeft int
	elapsedSec    float64
	totalSec      float64
	hasBreakpoint bool
	bpSongID      string
	bpSec         float64
	statusMsg     string
	stopReason    string

	stopReq      atomic.Bool
	pauseReq     atomic.Bool
	keepBpOnStop atomic.Bool
	workerDone   chan struct{}
}

func NewHarmonicaPlayer() *HarmonicaPlayer {
	return &HarmonicaPlayer{
		state:     StateIdle,
		statusMsg: "就绪 · 切入游戏即可演奏",
	}
}

func (p *HarmonicaPlayer) SetCallbacks(onState func(PlaySnapshot), onFinish func(bool)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onState = onState
	p.onFinish = onFinish
}

func (p *HarmonicaPlayer) Snapshot() PlaySnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.snapshotLocked()
}

func (p *HarmonicaPlayer) snapshotLocked() PlaySnapshot {
	return PlaySnapshot{
		State:         p.state,
		SongID:        p.currentSongID,
		CountdownLeft: p.countdownLeft,
		ElapsedSec:    p.elapsedSec,
		TotalSec:      p.totalSec,
		HasBreakpoint: p.hasBreakpoint,
		BreakpointSec: p.bpSec,
		StatusMessage: p.statusMsg,
	}
}

func (p *HarmonicaPlayer) emitState() {
	p.mu.Lock()
	cb := p.onState
	snap := p.snapshotLocked()
	p.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
}

func (p *HarmonicaPlayer) StopAndJoin() {
	p.stopReq.Store(true)
	p.pauseReq.Store(false)
	p.mu.Lock()
	done := p.workerDone
	p.mu.Unlock()
	if done != nil {
		<-done
	}
}

func (p *HarmonicaPlayer) ClearBreakpoint() {
	p.mu.Lock()
	p.hasBreakpoint = false
	p.bpSongID = ""
	p.bpSec = 0
	if p.state == StateIdle {
		p.elapsedSec = 0
		p.statusMsg = "就绪 · 切入游戏即可演奏"
	}
	p.mu.Unlock()
	p.emitState()
}

// SetBreakpoint positions a visual & playable breakpoint (e.g. clicking the scrubber to jump to chorus).
func (p *HarmonicaPlayer) SetBreakpoint(songID string, songSec, totalSec, speed float64) {
	if totalSec <= 0 {
		return
	}
	p.StopAndJoin()
	sec := clampFloat(songSec, 0, math.Max(0, totalSec-0.05))
	if speed <= 0 {
		speed = 0.75
	}
	p.mu.Lock()
	p.currentSongID = songID
	p.totalSec = totalSec
	p.elapsedSec = sec
	if sec < 0.1 {
		p.state = StateIdle
		p.hasBreakpoint = false
		p.bpSongID = ""
		p.bpSec = 0
		p.statusMsg = "就绪 · 已回到曲首"
	} else {
		p.state = StatePaused
		p.hasBreakpoint = true
		p.bpSongID = songID
		p.bpSec = sec
		p.statusMsg = fmt.Sprintf("已设断点 %s · 按 F2 或点续播从此处开吹", FormatDurationMMSS(sec/speed))
	}
	p.mu.Unlock()
	p.emitState()
}

func (p *HarmonicaPlayer) Pause() {
	p.pauseReq.Store(true)
}

func (p *HarmonicaPlayer) Stop(keepBreakpoint bool, reason string) {
	p.mu.Lock()
	p.stopReason = reason
	p.mu.Unlock()
	p.keepBpOnStop.Store(keepBreakpoint)
	p.stopReq.Store(true)
}

func (p *HarmonicaPlayer) Start(songID string, plan []PlanNote, totalDurationSec, speed float64, countdownSec int, dryRun bool, windowFilter string, fromBreakpoint bool) bool {
	if len(plan) == 0 {
		return false
	}
	p.StopAndJoin()

	startAt := 0.0
	p.mu.Lock()
	if fromBreakpoint {
		if !p.hasBreakpoint || p.bpSongID != songID {
			p.statusMsg = "当前无断点，请按 F1 从头开始"
			p.mu.Unlock()
			p.emitState()
			return false
		}
		startAt = p.bpSec
	} else {
		p.hasBreakpoint = false
		p.bpSongID = ""
		p.bpSec = 0
	}
	p.currentSongID = songID
	p.totalSec = totalDurationSec
	p.elapsedSec = startAt
	if countdownSec < 0 {
		countdownSec = 0
	}
	p.countdownLeft = countdownSec
	if countdownSec > 0 {
		p.state = StateCountdown
		p.statusMsg = fmt.Sprintf("倒计时 %d 秒… 请切到游戏", countdownSec)
	} else {
		p.state = StatePlaying
		p.statusMsg = "准备演奏…"
	}
	p.stopReason = ""
	done := make(chan struct{})
	p.workerDone = done
	p.mu.Unlock()

	p.stopReq.Store(false)
	p.pauseReq.Store(false)
	p.keepBpOnStop.Store(true)
	p.emitState()

	planCopy := append([]PlanNote(nil), plan...)
	go p.worker(done, songID, planCopy, totalDurationSec, clampFloat(speed, 0.5, 2.0), countdownSec, dryRun, windowFilter, startAt)
	return true
}

func (p *HarmonicaPlayer) worker(done chan<- struct{}, songID string, plan []PlanNote, totalDurationSec, speed float64, countdownSec int, dryRun bool, windowFilter string, startAtSec float64) {
	defer close(done)
	_, _, _ = procTimeBeginPeriod.Call(1)
	defer procTimeEndPeriod.Call(1)

	// 1. Interruptible countdown
	if countdownSec > 0 {
		cdEnd := time.Now().Add(time.Duration(countdownSec) * time.Second)
		lastShown := countdownSec
		for !p.stopReq.Load() {
			rem := time.Until(cdEnd).Seconds()
			if rem <= 0 {
				break
			}
			secLeft := int(math.Ceil(rem))
			if secLeft != lastShown {
				lastShown = secLeft
				p.mu.Lock()
				p.countdownLeft = secLeft
				p.statusMsg = fmt.Sprintf("倒计时 %d 秒… 请切到游戏", secLeft)
				p.mu.Unlock()
				p.emitState()
			}
			time.Sleep(15 * time.Millisecond)
		}
		if p.stopReq.Load() {
			p.mu.Lock()
			p.state = StateIdle
			p.statusMsg = "已取消倒计时，未发出任何按键"
			p.mu.Unlock()
			p.emitState()
			return
		}
	}

	// 2. Pre-flight guards
	targetHwnd := getForegroundWindow()
	if !dryRun {
		if targetHwnd == 0 {
			p.mu.Lock()
			p.state = StateIdle
			p.statusMsg = "未检测到前台窗口，已停止"
			p.mu.Unlock()
			p.emitState()
			return
		}
		if strings.TrimSpace(windowFilter) != "" {
			title := getWindowTitle(targetHwnd)
			if !strings.Contains(strings.ToLower(title), strings.ToLower(strings.TrimSpace(windowFilter))) {
				p.mu.Lock()
				p.state = StateIdle
				p.statusMsg = fmt.Sprintf("前台窗口不匹配 %q，已取消发键", windowFilter)
				p.mu.Unlock()
				p.emitState()
				return
			}
		}

		// UIPI check
		var targetPID uint32
		_, _, _ = procGetWindowThreadProcessID.Call(targetHwnd, uintptr(unsafe.Pointer(&targetPID)))
		selfRID := queryProcessIntegrityRID(windows.CurrentProcess())
		if targetPID != 0 && targetPID != uint32(windows.GetCurrentProcessId()) {
			hTarget, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, targetPID)
			if err != nil {
				if err == windows.ERROR_ACCESS_DENIED && selfRID < secMandatoryHighRID {
					p.mu.Lock()
					p.state = StateIdle
					p.statusMsg = "权限不足(UIPI)：目标以管理员运行，请以管理员身份运行 52KouQing"
					p.mu.Unlock()
					p.emitState()
					return
				}
			} else {
				targetRID := queryProcessIntegrityRID(hTarget)
				_ = windows.CloseHandle(hTarget)
				if targetRID > selfRID && targetRID >= secMandatoryHighRID {
					p.mu.Lock()
					p.state = StateIdle
					p.statusMsg = "权限不足(UIPI)：请以管理员身份运行 52KouQing"
					p.mu.Unlock()
					p.emitState()
					return
				}
			}
		}

		if desktopModifierHeld() {
			p.mu.Lock()
			p.state = StateIdle
			p.statusMsg = "检测到 Shift/Ctrl/Alt/Win 正被按住，已保护性取消"
			p.mu.Unlock()
			p.emitState()
			return
		}
	}

	// Pre-resolve scan codes
	scanCodes := make([]uint16, len(plan))
	if !dryRun {
		for i, n := range plan {
			sc, _, ok := charToScanCode(n.KeyChar)
			if !ok {
				p.mu.Lock()
				p.state = StateIdle
				p.statusMsg = fmt.Sprintf("键盘布局无法映射按键：%c", n.KeyChar)
				p.mu.Unlock()
				p.emitState()
				return
			}
			scanCodes[i] = sc
		}
	}

	p.mu.Lock()
	p.state = StatePlaying
	if dryRun {
		p.statusMsg = "演练演奏中（不发键）"
	} else {
		p.statusMsg = "正在自动演奏 · 前台守卫开启"
	}
	p.mu.Unlock()
	p.emitState()

	// 3. Calibrated Timed Playback Loop
	held := &heldGuard{dryRun: dryRun}
	defer held.releaseAll()

	wallStart := time.Now()
	lastUIEmit := wallStart
	completedNaturally := true

	abortWith := func(reason string, keepBp bool) {
		held.releaseAll()
		p.mu.Lock()
		p.stopReason = reason
		p.mu.Unlock()
		p.keepBpOnStop.Store(keepBp)
		p.stopReq.Store(true)
		completedNaturally = false
	}

	waitUntilWall := func(targetWall time.Time) bool {
		for {
			if p.stopReq.Load() || p.pauseReq.Load() {
				held.releaseAll()
				return false
			}
			if !dryRun && getForegroundWindow() != targetHwnd {
				abortWith("前台窗口切换，已自动停止并释放按键", true)
				return false
			}
			now := time.Now()
			if now.Sub(lastUIEmit) >= 50*time.Millisecond {
				lastUIEmit = now
				curSongSec := startAtSec + now.Sub(wallStart).Seconds()*speed
				p.mu.Lock()
				p.elapsedSec = math.Min(totalDurationSec, curSongSec)
				p.mu.Unlock()
				p.emitState()
			}
			rem := targetWall.Sub(now)
			if rem <= 800*time.Microsecond {
				return true
			}
			if rem > 14*time.Millisecond {
				time.Sleep(8 * time.Millisecond)
			} else if rem > 2*time.Millisecond {
				time.Sleep(1 * time.Millisecond)
			} else {
				time.Sleep(0)
			}
		}
	}

	songSecToWall := func(songSec float64) time.Time {
		dt := (songSec - startAtSec) / speed
		return wallStart.Add(time.Duration(dt * float64(time.Second)))
	}

	for i, n := range plan {
		if n.StartSec+n.HoldSec <= startAtSec+0.005 {
			continue
		}

		noteStartSong := math.Max(startAtSec, n.StartSec)
		dueWall := songSecToWall(noteStartSong)

		// Anti-swallow repeat-key gap: ensure same scale key has been released >= 30ms
		if scanCodes[i] != 0 && held.lastReleasedScan == scanCodes[i] && !held.lastReleasedAt.IsZero() {
			minNextWall := held.lastReleasedAt.Add(time.Duration(repeatKeyGapWallSec * float64(time.Second)))
			if minNextWall.After(dueWall) {
				dueWall = minNextWall
			}
		}

		// Mouse modifier lead time (12ms Left/Right, 8ms Middle) before scale key press
		leadSec := modifierLeadWallSec(n.MouseMask)
		modWakeWall := dueWall
		if leadSec > 0 {
			modWakeWall = dueWall.Add(-time.Duration(leadSec * float64(time.Second)))
		}
		if !waitUntilWall(modWakeWall) {
			completedNaturally = false
			break
		}

		// Lateness guard
		if time.Since(dueWall).Seconds() > maxNoteLatenessSec {
			abortWith("系统卡顿迟滞超过 0.25s，已保护性停止", true)
			break
		}

		// Establish mouse modifiers ahead of scale key
		newlyPressedMod, ok := held.syncMouse(n.MouseMask)
		if !ok {
			abortWith("SendInput 发送鼠标修饰键被拦截，请确认管理员权限", true)
			break
		}
		if newlyPressedMod && leadSec > 0 {
			minKeyWall := time.Now().Add(time.Duration(leadSec * float64(time.Second)))
			if minKeyWall.After(dueWall) {
				dueWall = minKeyWall
			}
		}

		if !waitUntilWall(dueWall) {
			completedNaturally = false
			break
		}

		// Press scale key
		if !held.pressKey(scanCodes[i]) {
			abortWith("SendInput 发送琴键被拦截，请确认管理员权限", true)
			break
		}

		// Compute calibrated wall-clock hold time:
		// >= 35ms (minTap 20ms hard floor), leaving release gap + next note's modifier lead
		holdWallSec := math.Max(n.HoldSec/speed, minHoldWallSec)
		if i+1 < len(plan) {
			nextStartWall := songSecToWall(plan[i+1].StartSec)
			gapToNext := nextStartWall.Sub(dueWall).Seconds()
			nextLead := modifierLeadWallSec(plan[i+1].MouseMask)
			reserve := releaseGapWallSec
			// Only reserve extra lead if next note introduces a NEW modifier not retained
			if nextLead > 0 && (plan[i+1].MouseMask&^n.MouseMask != 0 || plan[i+1].MouseMask&MouseLeft != 0) {
				reserve = math.Max(reserve, nextLead+0.004)
			}
			limit := math.Max(minTapWallSec, gapToNext-reserve)
			if holdWallSec > limit {
				holdWallSec = limit
			}
		}

		releaseWall := time.Now().Add(time.Duration(holdWallSec * float64(time.Second)))
		if !waitUntilWall(releaseWall) {
			completedNaturally = false
			break
		}

		// Release scale key first
		if !held.releaseKey() {
			abortWith("SendInput 释放琴键失败，已尝试全部松键", true)
			break
		}

		// Smart modifier retention:
		// - ALWAYS release MouseLeft immediately (minimize accidental fire time in game)
		// - Retain MouseRight / MouseMid only if next note needs them within 0.50s
		keepMask := MouseNone
		if i+1 < len(plan) {
			gapToNextWall := (plan[i+1].StartSec - (n.StartSec + n.HoldSec)) / speed
			if gapToNextWall <= modHoldMaxWallSec {
				nextNoLeft := plan[i+1].MouseMask & ^MouseLeft
				keepMask = n.MouseMask & nextNoLeft
			}
		}
		if _, ok := held.syncMouse(keepMask); !ok {
			abortWith("SendInput 释放鼠标修饰键失败，已安全中止", true)
			break
		}
	}

	if completedNaturally && totalDurationSec > startAtSec {
		waitUntilWall(songSecToWall(totalDurationSec))
	}
	held.releaseAll()

	finalSongSec := math.Min(totalDurationSec, startAtSec+time.Since(wallStart).Seconds()*speed)
	p.mu.Lock()
	finishCb := p.onFinish
	switch {
	case p.pauseReq.Load():
		p.state = StatePaused
		p.elapsedSec = finalSongSec
		p.hasBreakpoint = true
		p.bpSongID = songID
		p.bpSec = finalSongSec
		p.statusMsg = fmt.Sprintf("已暂停于 %s（已立即松键）", FormatDurationMMSS(finalSongSec/speed))
		completedNaturally = false
	case !completedNaturally || p.stopReq.Load():
		p.state = StateIdle
		if p.keepBpOnStop.Load() && finalSongSec > 0.1 && finalSongSec < totalDurationSec-0.1 {
			p.hasBreakpoint = true
			p.bpSongID = songID
			p.bpSec = finalSongSec
			p.elapsedSec = finalSongSec
			if p.stopReason != "" {
				p.statusMsg = p.stopReason
			} else {
				p.statusMsg = "已停止（可按 F2 续播）"
			}
		} else {
			p.hasBreakpoint = false
			p.elapsedSec = 0
			if p.stopReason != "" {
				p.statusMsg = p.stopReason
			} else {
				p.statusMsg = "已停止"
			}
		}
		completedNaturally = false
	default:
		p.state = StateIdle
		p.hasBreakpoint = false
		p.elapsedSec = 0
		p.statusMsg = "演奏完成，全部按键已安全释放"
	}
	p.mu.Unlock()

	p.emitState()
	if finishCb != nil {
		finishCb(completedNaturally)
	}
}

func RunDiagnostics() DiagReport {
	var r DiagReport
	allOK := true
	var bad strings.Builder
	for _, c := range DefaultScaleKeys {
		if _, _, ok := charToScanCode(c); !ok {
			allOK = false
			fmt.Fprintf(&bad, "%c(失败) ", c)
		}
	}
	r.ScanCodesOK = allOK
	if allOK {
		r.ScanCodeDetail = "0x2C – 0x33 全部就绪"
	} else {
		r.ScanCodeDetail = "异常: " + bad.String()
	}
	r.SelfIntegrityRID = queryProcessIntegrityRID(windows.CurrentProcess())
	r.SelfIntegrityLabel = integrityLabel(r.SelfIntegrityRID)
	r.IsAdmin = r.SelfIntegrityRID >= secMandatoryHighRID
	r.ForegroundTitle = getWindowTitle(getForegroundWindow())
	return r
}

type wndClassW struct {
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
}

func RunLoopbackSelftest() string {
	var log strings.Builder
	fmt.Fprintf(&log, "=== 52KouQing SendInput 环回自检 ===\n")
	fmt.Fprintf(&log, "结构体尺寸: INPUT=%d KEYBDINPUT=%d MOUSEINPUT=%d\n",
		unsafe.Sizeof(winInput{}), unsafe.Sizeof(winKeybdInput{}), unsafe.Sizeof(winMouseInput{}))
	fmt.Fprintf(&log, "时序保护: 鼠标提前 8/12ms · 同键防吞 30ms · 最短按住 35ms\n")

	clsName, _ := syscall.UTF16PtrFromString("52KouQing_Selftest_Wnd")
	wndTitle, _ := syscall.UTF16PtrFromString("52KouQing Selftest")
	hInst := uintptr(windows.CurrentProcess())

	wc := wndClassW{
		lpfnWndProc:   procDefWindowProcW.Addr(),
		hInstance:     hInst,
		lpszClassName: clsName,
	}
	_, _, _ = procRegisterClassW.Call(uintptr(unsafe.Pointer(&wc)))

	const (
		wsExTopmost = 0x00000008
		wsPopup     = 0x80000000
		wsVisible   = 0x10000000
	)
	testWnd, _, _ := procCreateWindowExW.Call(
		wsExTopmost,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(wndTitle)),
		wsPopup|wsVisible,
		80, 80, 220, 120,
		0, 0, hInst, 0,
	)
	if testWnd == 0 {
		log.WriteString("FAIL: 无法创建自检窗口\n")
		return log.String()
	}
	defer procDestroyWindow.Call(testWnd)

	_, _, _ = procSetForegroundWindow.Call(testWnd)
	time.Sleep(80 * time.Millisecond)
	if getForegroundWindow() != testWnd {
		log.WriteString("SKIP: 当前前台窗口拒绝交出焦点，未发送任何模拟输入。\n")
		return log.String()
	}

	scZ, vkZ, okZ := charToScanCode('Z')
	scC, vkC, okC := charToScanCode(',')
	if !okZ || !okC {
		log.WriteString("FAIL: 当前键盘布局无法解析 Z 或 ,\n")
		return log.String()
	}

	verify := func(name string, sc, vk uint16) bool {
		sentDown := sendKeyScan(sc, true)
		time.Sleep(25 * time.Millisecond)
		downSeen := isKeyDown(int(vk))
		sentUp := sendKeyScan(sc, false)
		time.Sleep(25 * time.Millisecond)
		upSeen := !isKeyDown(int(vk))
		downMark := "按下✕"
		if sentDown && downSeen {
			downMark = "按下✓"
		}
		upMark := "释放✕"
		if sentUp && upSeen {
			upMark = "释放✓"
		}
		fmt.Fprintf(&log, "  键 %s (scan=0x%X): %s %s\n", name, sc, downMark, upMark)
		return sentDown && downSeen && sentUp && upSeen
	}

	pass1 := verify("Z", scZ, vkZ)
	pass2 := verify(",", scC, vkC)

	if pass1 && pass2 {
		log.WriteString("PASS: SendInput → GetAsyncKeyState 环回验证通过，按键零残留 ✓")
	} else {
		log.WriteString("WARN: 部分按键状态未观测到，可能被安全策略拦截。")
	}
	return log.String()
}
