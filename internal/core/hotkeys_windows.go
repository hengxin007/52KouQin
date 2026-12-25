//go:build windows

package core

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

var supportedHotkeys = []string{
	"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12", "Esc",
}

func SupportedHotkeyNames() []string {
	return supportedHotkeys
}

func HotkeyNameToVK(name string) int {
	if name == "Esc" {
		return vkEscape
	}
	if strings.HasPrefix(name, "F") && len(name) >= 2 {
		if n, err := strconv.Atoi(name[1:]); err == nil && n >= 1 && n <= 12 {
			return vkF1 + (n - 1)
		}
	}
	return 0
}

func ValidateHotkeyConfig(cfg HotkeyConfig) HotkeyValidation {
	type item struct {
		label string
		key   string
	}
	items := []item{
		{"开始 / 暂停", cfg.PlayPause},
		{"断点继续", cfg.Resume},
		{"紧急停止", cfg.Stop},
	}
	seen := make(map[string]string, 3)
	for _, it := range items {
		if HotkeyNameToVK(it.key) == 0 {
			return HotkeyValidation{Error: fmt.Sprintf("「%s」绑定了不支持的按键：%s", it.label, it.key)}
		}
		if prev, ok := seen[it.key]; ok {
			return HotkeyValidation{Error: fmt.Sprintf("热键冲突：「%s」与「%s」不能同时绑定 %s", prev, it.label, it.key)}
		}
		seen[it.key] = it.label
	}
	return HotkeyValidation{OK: true}
}

type GlobalHotkeyPoller struct {
	mu         sync.Mutex
	cfg        HotkeyConfig
	cb         func(HotkeyAction)
	stopCh     chan struct{}
	doneCh     chan struct{}
	prevPlay   bool
	prevResume bool
	prevStop   bool
}

func NewGlobalHotkeyPoller() *GlobalHotkeyPoller {
	return &GlobalHotkeyPoller{}
}

func (g *GlobalHotkeyPoller) Start(cfg HotkeyConfig, cb func(HotkeyAction)) {
	g.Stop()
	g.mu.Lock()
	g.cfg = cfg
	g.cb = cb
	// Prevent spurious firing if a key is already down at startup
	g.prevPlay = true
	g.prevResume = true
	g.prevStop = true
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	g.stopCh = stopCh
	g.doneCh = doneCh
	g.mu.Unlock()

	go g.loop(stopCh, doneCh)
}

func (g *GlobalHotkeyPoller) Reconfigure(cfg HotkeyConfig) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cfg = cfg
	vkP := HotkeyNameToVK(cfg.PlayPause)
	vkR := HotkeyNameToVK(cfg.Resume)
	vkS := HotkeyNameToVK(cfg.Stop)
	g.prevPlay = vkP != 0 && isKeyDown(vkP)
	g.prevResume = vkR != 0 && isKeyDown(vkR)
	g.prevStop = vkS != 0 && isKeyDown(vkS)
}

func (g *GlobalHotkeyPoller) Stop() {
	g.mu.Lock()
	stopCh := g.stopCh
	doneCh := g.doneCh
	g.stopCh = nil
	g.doneCh = nil
	g.mu.Unlock()
	if stopCh != nil {
		close(stopCh)
		<-doneCh
	}
}

func (g *GlobalHotkeyPoller) loop(stopCh <-chan struct{}, doneCh chan<- struct{}) {
	defer close(doneCh)
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			var fired HotkeyAction
			hasFire := false
			var cb func(HotkeyAction)

			g.mu.Lock()
			if g.cfg.Enabled && g.cb != nil {
				vkP := HotkeyNameToVK(g.cfg.PlayPause)
				vkR := HotkeyNameToVK(g.cfg.Resume)
				vkS := HotkeyNameToVK(g.cfg.Stop)

				curP := vkP != 0 && isKeyDown(vkP)
				curR := vkR != 0 && isKeyDown(vkR)
				curS := vkS != 0 && isKeyDown(vkS)

				if curS && !g.prevStop {
					fired = HotkeyStop
					hasFire = true
					cb = g.cb
				} else if curP && !g.prevPlay {
					fired = HotkeyPlayPause
					hasFire = true
					cb = g.cb
				} else if curR && !g.prevResume {
					fired = HotkeyResume
					hasFire = true
					cb = g.cb
				}

				g.prevPlay = curP
				g.prevResume = curR
				g.prevStop = curS
			}
			g.mu.Unlock()

			if hasFire && cb != nil {
				cb(fired)
			}
		}
	}
}
