//go:build windows

package core

var procSetProcessDpiAwarenessContext = user32DLL.NewProc("SetProcessDpiAwarenessContext")

// EnsurePerMonitorV2DPI requests Windows Per-Monitor V2 DPI awareness at process startup
// alongside the embedded app.manifest, preventing bitmap scaling on 2K/4K displays.
func EnsurePerMonitorV2DPI() {
	const dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3) // (DPI_AWARENESS_CONTEXT)-4
	if procSetProcessDpiAwarenessContext.Find() == nil {
		_, _, _ = procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorAwareV2)
	}
}
