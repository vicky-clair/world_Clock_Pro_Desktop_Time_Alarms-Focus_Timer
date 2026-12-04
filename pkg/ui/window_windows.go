//go:build windows

package ui

import (
	"os"
	"sync"
	"syscall"
	"unsafe"

	"github.com/vivaui/viva/ui"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	procGetActiveWindow          = user32.NewProc("GetActiveWindow")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procFindWindowW              = user32.NewProc("FindWindowW")
	procIsWindow                 = user32.NewProc("IsWindow")
	procIsZoomed                 = user32.NewProc("IsZoomed")
	procShowWindow               = user32.NewProc("ShowWindow")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procSendMessageW             = user32.NewProc("SendMessageW")
	procReleaseCapture           = user32.NewProc("ReleaseCapture")
	procGetAsyncKeyState         = user32.NewProc("GetAsyncKeyState")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procMonitorFromPoint         = user32.NewProc("MonitorFromPoint")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
	procGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	procGetDpiForWindow          = user32.NewProc("GetDpiForWindow")
	winRectMu                    sync.Mutex
	cachedAppHWND                uintptr
	savedOuterWinRect            win32Rect
	hasSavedOuterWinRect         bool
)

// win32Rect 对应 Win32 API 的 RECT 结构体（左上右下物理像素坐标）。
type win32Rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// win32MonitorInfo 对应 Win32 API 的 MONITORINFO 结构体，包含显示器完整区域与排除任务栏后的工作区。
type win32MonitorInfo struct {
	CbSize    uint32
	RcMonitor win32Rect
	RcWork    win32Rect
	DwFlags   uint32
}

const (
	monitorDefaultToNearest = 0x00000002  // 若点不在任何显示器内，返回距离最近的显示器句柄
	swpNoSize               = 0x0001      // 保持当前窗口宽高尺寸不变
	swpNoMove               = 0x0002      // 保持当前窗口屏幕坐标不变
	swpNoZOrder             = 0x0004      // 保持当前窗口 Z 序不变
	swpNoActivate           = 0x0010      // 调整尺寸/位置/置顶时不额外抢占焦点
	swpShowWindow           = 0x0040      // 确保窗口保持可见
	swRestore               = 9           // SW_RESTORE：从最大化/最小化还原为常规窗口
	wmCancelMode            = 0x001F      // WM_CANCELMODE：优雅终止系统模态拖动/缩放循环 (SC_MOVE/SC_SIZE) 与 Aero Snap 预览
	vkLButton               = 0x01        // VK_LBUTTON：鼠标左键虚拟键码
	hwndTopmost             = ^uintptr(0) // HWND_TOPMOST (-1)：将窗口置于所有非置顶窗口之上并保持置顶
	hwndNoTopmost           = ^uintptr(1) // HWND_NOTOPMOST (-2)：取消窗口置顶状态
	smCxScreen              = 0           // 主显示器屏幕宽度索引
	smCyScreen              = 1           // 主显示器屏幕高度索引
)

// hwndBelongsToSelf 校验指定窗口句柄是否属于当前进程，防止误操作其他进程窗口。
func hwndBelongsToSelf(hwnd uintptr) bool {
	if hwnd == 0 || procGetWindowThreadProcessId.Find() != nil {
		return false
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return int(pid) == os.Getpid()
}

// isLeftMouseButtonDown 检测当前鼠标左键是否处于按下状态（用于判断窗口是否正处于系统模态拖拽中）。
func isLeftMouseButtonDown() bool {
	if procGetAsyncKeyState.Find() != nil {
		return false
	}
	st, _, _ := procGetAsyncKeyState.Call(vkLButton)
	return (uint16(st) & 0x8000) != 0
}

// resolveAppHWND 获取并缓存当前应用程序主窗口的 Win32 句柄 (HWND)。
// 优先复用已验证有效的缓存句柄；其次按精确主窗口标题 FindWindowW 定位，再回退至当前进程的 Active/Foreground 窗口。
func resolveAppHWND() uintptr {
	winRectMu.Lock()
	cached := cachedAppHWND
	winRectMu.Unlock()

	if cached != 0 && procIsWindow.Find() == nil {
		if ok, _, _ := procIsWindow.Call(cached); ok != 0 {
			return cached
		}
	}

	if procFindWindowW.Find() == nil {
		if titlePtr, err := syscall.UTF16PtrFromString("小瑞综合时钟桌面 | Xiaoru Integrated Clock Desktop"); err == nil {
			if hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr))); hwnd != 0 && hwndBelongsToSelf(hwnd) {
				winRectMu.Lock()
				cachedAppHWND = hwnd
				winRectMu.Unlock()
				return hwnd
			}
		}
	}

	if procGetActiveWindow.Find() == nil {
		if hwnd, _, _ := procGetActiveWindow.Call(); hwnd != 0 && hwndBelongsToSelf(hwnd) {
			winRectMu.Lock()
			cachedAppHWND = hwnd
			winRectMu.Unlock()
			return hwnd
		}
	}

	if procGetForegroundWindow.Find() == nil {
		if hwnd, _, _ := procGetForegroundWindow.Call(); hwnd != 0 && hwndBelongsToSelf(hwnd) {
			winRectMu.Lock()
			cachedAppHWND = hwnd
			winRectMu.Unlock()
			return hwnd
		}
	}
	return 0
}

// platformSetWindowTopmost 调用 Win32 SetWindowPos 将主窗口设置为系统级“总在最前 (HWND_TOPMOST)”或取消置顶“(HWND_NOTOPMOST)”。
func platformSetWindowTopmost(topmost bool) {
	if isTestBinary() || procSetWindowPos.Find() != nil {
		return
	}
	hwnd := resolveAppHWND()
	if hwnd == 0 {
		return
	}
	insertAfter := hwndNoTopmost
	if topmost {
		insertAfter = hwndTopmost
	}
	_, _, _ = procSetWindowPos.Call(
		hwnd,
		insertAfter,
		0,
		0,
		0,
		0,
		swpNoMove|swpNoSize|swpNoActivate,
	)
}

// platformGetMonitorWorkAreaPhysical 获取指定窗口所在显示器的物理像素工作区矩形（排除系统任务栏）。
// 优先使用 MonitorFromWindow(hwnd) 精准定位当前窗口所在显示器（多屏及高 DPI 下完全准确）。
func platformGetMonitorWorkAreaPhysical(hwnd uintptr, fallbackLogical ui.Rect) win32Rect {
	if procGetMonitorInfoW.Find() == nil {
		var hMon uintptr
		if hwnd != 0 && procMonitorFromWindow.Find() == nil {
			hMon, _, _ = procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
		}
		if hMon == 0 && procMonitorFromPoint.Find() == nil {
			scale := getWindowScaleFactor(hwnd)
			ptX := int32((fallbackLogical.X + fallbackLogical.Width/2) * scale)
			ptY := int32((fallbackLogical.Y + fallbackLogical.Height/2) * scale)
			ptPacked := uintptr(uint32(ptX)) | (uintptr(uint32(ptY)) << 32)
			hMon, _, _ = procMonitorFromPoint.Call(ptPacked, monitorDefaultToNearest)
		}
		if hMon != 0 {
			var mi win32MonitorInfo
			mi.CbSize = uint32(unsafe.Sizeof(mi))
			ret, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
			if ret != 0 && mi.RcWork.Right > mi.RcWork.Left && mi.RcWork.Bottom > mi.RcWork.Top {
				return mi.RcWork
			}
		}
	}

	if err := procGetSystemMetrics.Find(); err == nil {
		cx, _, _ := procGetSystemMetrics.Call(smCxScreen)
		cy, _, _ := procGetSystemMetrics.Call(smCyScreen)
		if cx > 0 && cy > 0 {
			return win32Rect{Left: 0, Top: 0, Right: int32(cx), Bottom: int32(cy)}
		}
	}
	def := DefaultScreenWorkArea()
	return win32Rect{Left: int32(def.X), Top: int32(def.Y), Right: int32(def.X + def.Width), Bottom: int32(def.Y + def.Height)}
}

// platformGetMonitorWorkArea 获取当前窗口所在显示器的逻辑像素工作区矩形（供 HandleFrameChange / DetectScreenEdge 与逻辑像素 frame 对齐比较）。
func platformGetMonitorWorkArea(frame ui.Rect) ui.Rect {
	if isTestBinary() {
		return DefaultScreenWorkArea()
	}
	hwnd := resolveAppHWND()
	scale := getWindowScaleFactor(hwnd)
	if scale <= 0 {
		scale = 1.0
	}
	phys := platformGetMonitorWorkAreaPhysical(hwnd, frame)
	w := float32(phys.Right-phys.Left) / scale
	h := float32(phys.Bottom-phys.Top) / scale
	if w > 0 && h > 0 {
		return ui.Rect{
			X:      float32(phys.Left) / scale,
			Y:      float32(phys.Top) / scale,
			Width:  w,
			Height: h,
		}
	}
	return DefaultScreenWorkArea()
}

// getWindowScaleFactor 查询指定窗口句柄的 DPI 缩放倍率（96 DPI 为 1.0 倍）。
func getWindowScaleFactor(hwnd uintptr) float32 {
	if hwnd != 0 && procGetDpiForWindow.Find() == nil {
		dpi, _, _ := procGetDpiForWindow.Call(hwnd)
		if dpi >= 96 && dpi <= 480 {
			return float32(dpi) / 96.0
		}
	}
	return 1.0
}

// computeEdgeBarTargetRect 根据当前停靠边缘与所在显示器物理工作区计算目标状态条矩形 (x, y, w, h)。
func computeEdgeBarTargetRect(hwnd uintptr, edge string, normalFrame ui.Rect, cur win32Rect, gotRect bool) (targetX, targetY, barW, barH int32) {
	scale := getWindowScaleFactor(hwnd)
	barW = int32(float32(560) * scale)
	barH = int32(float32(118) * scale)

	work := platformGetMonitorWorkAreaPhysical(hwnd, normalFrame)
	workLeft := work.Left
	workTop := work.Top
	workRight := work.Right
	workBottom := work.Bottom

	if workRight-workLeft > 16 && barW > workRight-workLeft-8 {
		barW = workRight - workLeft - 8
	}
	if workBottom-workTop > 16 && barH > workBottom-workTop-8 {
		barH = workBottom - workTop - 8
	}

	targetX = workLeft + (workRight-workLeft-barW)/2
	targetY = workTop + 4
	if gotRect {
		targetX = cur.Left
		targetY = cur.Top
	}
	switch edge {
	case "top":
		targetY = workTop + 4
	case "bottom":
		targetY = workBottom - barH - 4
	case "left":
		targetX = workLeft + 4
	case "right":
		targetX = workRight - barW - 4
	default:
		targetY = workTop + 4
	}

	if targetX+barW > workRight-4 {
		targetX = workRight - barW - 4
	}
	if targetX < workLeft+4 {
		targetX = workLeft + 4
	}
	if targetY+barH > workBottom-4 {
		targetY = workBottom - barH - 4
	}
	if targetY < workTop+4 {
		targetY = workTop + 4
	}
	return targetX, targetY, barW, barH
}

// platformShrinkWindowToEdgeBar 将当前主线程窗口缩小为贴合屏幕边缘的紧凑横条尺寸。
// 必须在 OnWake（Paint/flex.View.Draw 之外）调用，确保 SetWindowPos 派发的 WM_SIZE 不触发重入崩溃。
// 返回 wasDragging 表示本次收缩时窗口正处于鼠标拖拽中（已发送 WM_CANCELMODE 结束模态拖动循环，调用方可安排一次性尺寸兜底校验）。
func platformShrinkWindowToEdgeBar(edge string, normalFrame ui.Rect) bool {
	if isTestBinary() {
		return false
	}
	hwnd := resolveAppHWND()
	if hwnd == 0 {
		return false
	}

	// 若用户正按住鼠标左键拖拽标题栏靠边触发收缩，必须先优雅终止 Windows 的 SC_MOVE 模态拖动循环，
	// 否则拖动引擎会立即用缓存的原始大窗口矩形覆盖 SetWindowPos 或激活 Aero Snap 贴靠。
	wasDragging := isLeftMouseButtonDown()
	if wasDragging {
		if procSendMessageW.Find() == nil {
			_, _, _ = procSendMessageW.Call(hwnd, wmCancelMode, 0, 0)
		}
		if procReleaseCapture.Find() == nil {
			_, _, _ = procReleaseCapture.Call()
		}
	}

	// 若窗口当前处于最大化状态，先还原为常规窗口再收缩，且避免用最大化全屏外框覆盖已保存的正常尺寸
	wasZoomed := false
	if procIsZoomed.Find() == nil {
		if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed != 0 {
			wasZoomed = true
			if procShowWindow.Find() == nil {
				_, _, _ = procShowWindow.Call(hwnd, swRestore)
			}
		}
	}

	var cur win32Rect
	gotRect := false
	if procGetWindowRect.Find() == nil {
		ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&cur)))
		if ret != 0 {
			gotRect = true
			if !wasZoomed && (cur.Bottom-cur.Top) > 220 {
				winRectMu.Lock()
				savedOuterWinRect = cur
				hasSavedOuterWinRect = true
				winRectMu.Unlock()
			}
		}
	}

	targetX, targetY, barW, barH := computeEdgeBarTargetRect(hwnd, edge, normalFrame, cur, gotRect)

	if procSetWindowPos.Find() == nil {
		_, _, _ = procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(int(targetX)),
			uintptr(int(targetY)),
			uintptr(barW),
			uintptr(barH),
			swpNoZOrder|swpNoActivate|swpShowWindow,
		)
	}
	return wasDragging
}

// platformEnsureEdgeBarSize 在拖拽靠边终止模态拖动循环后执行一次性尺寸校验兜底：
// 若 Windows 拖动收尾动作意外将窗口拉回大尺寸或最大化，立即重新锁定为贴边紧凑横条尺寸。
func platformEnsureEdgeBarSize(edge string, normalFrame ui.Rect) {
	if isTestBinary() {
		return
	}
	hwnd := resolveAppHWND()
	if hwnd == 0 {
		return
	}
	if procIsZoomed.Find() == nil {
		if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed != 0 && procShowWindow.Find() == nil {
			_, _, _ = procShowWindow.Call(hwnd, swRestore)
		}
	}
	var cur win32Rect
	gotRect := false
	if procGetWindowRect.Find() == nil {
		if ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&cur))); ret != 0 {
			gotRect = true
		}
	}
	targetX, targetY, barW, barH := computeEdgeBarTargetRect(hwnd, edge, normalFrame, cur, gotRect)
	if gotRect {
		curW := cur.Right - cur.Left
		curH := cur.Bottom - cur.Top
		// 尺寸已正确锁定为紧凑状态条则直接返回
		if curW <= barW+24 && curH <= barH+24 {
			return
		}
	}
	if procSetWindowPos.Find() == nil {
		_, _, _ = procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(int(targetX)),
			uintptr(int(targetY)),
			uintptr(barW),
			uintptr(barH),
			swpNoZOrder|swpNoActivate|swpShowWindow,
		)
	}
}

// platformRestoreWindowFromEdgeBar 将状态条窗口恢复为进入状态条前的正常尺寸，并向屏幕内部偏移以防再次触发边缘吸附。
// 必须在 OnWake（Paint/flex.View.Draw 之外）调用。
func platformRestoreWindowFromEdgeBar(savedFrame ui.Rect) {
	if isTestBinary() {
		return
	}
	hwnd := resolveAppHWND()
	if hwnd == 0 {
		return
	}

	scale := getWindowScaleFactor(hwnd)
	restoreW := int32(float32(856) * scale)
	restoreH := int32(float32(618) * scale)
	restoreX := int32(float32(120) * scale)
	restoreY := int32(float32(90) * scale)

	winRectMu.Lock()
	if hasSavedOuterWinRect {
		w := savedOuterWinRect.Right - savedOuterWinRect.Left
		h := savedOuterWinRect.Bottom - savedOuterWinRect.Top
		if w >= 400 && h >= 300 {
			restoreW = w
			restoreH = h
		}
		restoreX = savedOuterWinRect.Left
		restoreY = savedOuterWinRect.Top
	}
	winRectMu.Unlock()

	work := platformGetMonitorWorkAreaPhysical(hwnd, savedFrame)
	margin := int32(float32(64) * scale)
	workLeft := work.Left
	workTop := work.Top
	workRight := work.Right
	workBottom := work.Bottom

	if restoreX+restoreW > workRight-margin {
		restoreX = workRight - restoreW - margin
	}
	if restoreX < workLeft+margin {
		restoreX = workLeft + margin
	}
	if restoreY+restoreH > workBottom-margin {
		restoreY = workBottom - restoreH - margin
	}
	if restoreY < workTop+margin {
		restoreY = workTop + margin
	}

	if procSetWindowPos.Find() == nil {
		_, _, _ = procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(int(restoreX)),
			uintptr(int(restoreY)),
			uintptr(restoreW),
			uintptr(restoreH),
			swpNoZOrder|swpNoActivate|swpShowWindow,
		)
	}
}
