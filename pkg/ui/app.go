// Package ui 实现基于 Viva GPU 原生框架的声明式桌面界面、帧重绘调度、主题配色与交互事件路由。
package ui

import (
	"os"
	"time"

	"worldclock/pkg/clock"
	"worldclock/pkg/sleep"
	"worldclock/pkg/storage"
	"worldclock/pkg/timer"
	"worldclock/pkg/wallpaper"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/flex"
	"github.com/vivaui/viva/ui"
)

// AppWindowTitle 是应用主窗口的唯一共享标题常量（供 Viva Window Title 与 Win32 FindWindowW 统一引用，防止漂移）。
const AppWindowTitle = "小瑞实用综合桌面时钟 | Xiaoru Practical Desktop Clock"

// NewAppConfig 构建 小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop) 应用的 Viva 窗口配置、绘制回调与生命周期钩子。
// NewAppConfig creates the Viva app configuration for Xiaoru Integrated Clock Desktop.
func NewAppConfig(state *AppState) app.Config {
	var inv app.Invalidator
	state.Invalidator = &inv

	cfg := app.Config{
		Tree:        &Tree,
		Title:       AppWindowTitle,
		Width:       840,
		Height:      580,
		Invalidator: &inv,
		TextInput:   flex.Fields(&state.CitySearchField, &state.TimerNameField),
	}

	// Paint 是核心声明式绘制函数：每帧根据当前状态声明界面布局，并按需规划下一次唤醒时间。
	cfg.Paint = func(canvas *ui.Canvas, size ui.Size) {
		// 1. 记录当前帧统一时间戳，保证同一帧内所有时钟读数完全一致
		now := time.Now()
		if state.NowHook != nil {
			now = state.NowHook()
		}
		state.Now = now
		state.UTC = now.UTC()
		if !state.topmostSynced {
			state.SyncTopmost()
		}

		// 2. 检查壁纸轮播是否到达切换时间点（未到期时为 O(1) 零内存分配检查；仅在内存推进索引，退出时统一落盘，杜绝后台周期写盘）
		state.Wallpaper.AdvanceIfDue(now)

		settings := state.Store.GetPrefs()
		wpEnabled, wpCardOpacity := state.Wallpaper.RenderParams()
		theme := BuildTheme(settings.Theme, wpEnabled, wpCardOpacity, settings.UIFontColor)

		// 3. 授权状态检查：7 天试用期内或已开通 Pro 会员时 unlocked == true；
		// 试用期满未付费时优雅降级为免费基础版（保留基础时钟、2 世界城市、1 闹钟、1 倒计时与秒表，锁定壁纸轮播/悬浮窗/边缘条/番茄/白噪音）。
		unlocked := state.IsProUnlocked(now)
		if !unlocked {
			wpEnabled = false
			theme = BuildTheme(settings.Theme, false, wpCardOpacity, settings.UIFontColor)
		}

		// 4. 驱动后台任务与闹钟调度器（免费基础版仍保证闹钟与倒计时可靠触发；Pro 专属的番茄钟与睡眠白噪音在未订阅时静音暂停）
		ringing := state.Scheduler.CheckTriggers(now)
		timerRunning, timerRinging := state.TimerMgr.TickAll(now)
		var trackerChanged bool
		var slState sleep.State
		var slVol float32
		var slSound sleep.AmbientSound

		if unlocked {
			trackerChanged = state.Tracker.Update(now)
			slState, slVol = state.Sleep.Update(now)
			_, slSound, _ = state.Sleep.Info()
		}

		// 4b. 同步闹钟响铃、倒计时到期提醒与睡眠环境白噪音的硬件音频输出状态
		alarmActive := ringing != nil || timerRinging
		alarmSound := "Classic Chime"
		if ringing != nil && ringing.Sound != "" {
			alarmSound = ringing.Sound
		} else if timerRinging {
			alarmSound = "Digital Bell"
		}
		sleepPlaying := unlocked && (slState == sleep.StateActive || slState == sleep.StateFading)
		if state.Audio != nil {
			state.Audio.SyncState(alarmActive, alarmSound, sleepPlaying, string(slSound), slVol)
			// 当番茄工作法阶段（专注 <-> 休息）切换且未开启勿扰模式时，触发单次柔和风铃提示音
			if unlocked && trackerChanged && !state.Tracker.Config().DoNotDisturb && !alarmActive && !sleepPlaying {
				state.Audio.PreviewAlarm("Gentle Chime")
			}
		}

		// 4c. 后台非阻塞同步“历史上的今天”在线 API（仅在已解锁状态下同步）
		if unlocked && state.News != nil {
			state.News.EnsureFetchedAsync(now, string(state.Lang()), false, state.Invalidate)
		}

		// 4d. 关键体验保障：当闹钟响铃或倒计时任务到期归零时，若窗口隐藏在系统托盘后台，
		// 通过 RequestShowWindow 在 OnWake（Paint 之外）安全恢复窗口显示，避免在 Paint 内同步触发 Win32 ShowWindow 重入：
		if alarmActive && !state.lastAlarmActive && state.Window != nil {
			state.RequestShowWindow()
		}
		state.lastAlarmActive = alarmActive

		// 5. 仅在毫秒级秒表运行时启用 40ms (~25 FPS) 高频重绘；
		// 倒计时与番茄钟仅按整秒刷新，避免无意义的 25 FPS 空转。
		fastTick := state.Stopwatch.State() == timer.StateRunning
		pomodoroActive := false
		if unlocked {
			trStatus := state.Tracker.Status()
			if trStatus == "Working" || trStatus == "Short Break" || trStatus == "Big Break" {
				pomodoroActive = true
			}
		}

		// 6. 严格遵守 Viva 框架“空闲零重绘”准则：
		// 绝不运行后台忙碌轮询！仅在需要更新画面的精确时刻预约下一帧重绘：
		if fastTick {
			canvas.RequestFrameIn(40 * time.Millisecond) // 仅秒表运行期间按 40ms (~25 fps) 刷新
		} else {
			needSecond := settings.ShowSeconds || sleepPlaying || timerRunning || pomodoroActive
			delay := clock.NextBoundaryDelay(now, needSecond)
			if unlocked {
				if wpDelay := state.Wallpaper.NextSlideDelay(now); wpDelay > 0 && wpDelay < delay {
					delay = wpDelay
				}
			}
			canvas.RequestFrameIn(delay)
		}

		// 6b. 后台精准定时唤醒双重保障：为闹钟、运行中倒计时、番茄钟与睡眠定时中最早到期项预约单次去重唤醒，
		// 确保即使窗口被隐藏（Hide 到系统托盘）、没有任何用户交互，也能在到点时刻精准唤醒触发：
		if nextWake, ok := state.NextWakeDeadline(now); ok {
			state.SchedulePreciseWake(nextWake)
		} else {
			state.CancelPreciseWake()
		}

		// 7. 绘制窗口根背景色与自定义壁纸图层
		bounds := ui.Rect{Width: size.Width, Height: size.Height}
		canvas.Fill(bounds, theme.Background)
		if wpEnabled {
			state.Wallpaper.Draw(canvas, bounds, theme)
		}

		// 8. 绘制声明式 Flex UI 组件树
		state.View.Draw(canvas, theme, bounds, func(f *flex.Frame) {
			// 方案 1 优雅降级：7 天试用到期未付费时，退出 Pro 专属的边缘状态条与悬浮小窗，保留基础免费桌面时钟与导航，
			// 并对 Pro 专属页面（番茄专注、助眠白噪音）与配额超限操作展示温和的 Pro 升级引导卡。
			if !unlocked {
				if state.IsEdgeBar {
					state.ExitEdgeBar()
				}
				if state.IsPopout {
					state.IsPopout = false
					if state.ActiveTab == TabPopout {
						state.ActiveTab = TabClock
					}
				}
			}

			if state.IsEdgeBar {
				DrawEdgeBar(f, state, theme)
				return
			}
			if state.IsPopout {
				DrawPopoutClock(f, state, theme)
				return
			}

			f.Column().Fill().Children(func() {
				// 顶部全局导航栏与响铃提醒横幅：未订阅免费模式下始终保持顶部栏可见以便随时一键升级 Pro
				showHeader := !unlocked || !settings.HideHeader || (state.ActiveTab != TabClock && state.ActiveTab != TabPopout) || state.Scheduler.Ringing() != nil || state.ShowProModal
				if showHeader {
					DrawHeader(f, state, theme)
				}

				// 若用户点击了顶部“👑 Pro 会员 / 试用 X 天 / 升级 Pro”按钮，优先展示 Pro 订阅与试用中心模态页
				if state.ShowProModal {
					f.Column().Fill().Children(func() {
						DrawProModal(f, state, theme)
					})
					return
				}

				// 当前激活的功能标签页视图
				f.Column().Fill().Children(func() {
					switch state.ActiveTab {
					case TabClock:
						DrawMainClock(f, state, theme)
					case TabWorld:
						DrawWorldClock(f, state, theme)
					case TabAlarms:
						DrawAlarms(f, state, theme)
					case TabTimers:
						DrawTimers(f, state, theme)
					case TabTracker:
						if !unlocked {
							DrawProFeatureGate(f, state, theme)
						} else {
							DrawTracker(f, state, theme)
						}
					case TabSleep:
						if !unlocked {
							DrawProFeatureGate(f, state, theme)
						} else {
							DrawSleepMode(f, state, theme)
						}
					case TabNews:
						DrawNews(f, state, theme)
					case TabSettings:
						DrawSettings(f, state, theme)
					case TabPopout:
						DrawPopoutClock(f, state, theme)
					default:
						DrawMainClock(f, state, theme)
					}
				})
			})
		})
	}

	// 鼠标滚轮事件转发给 Flex 滚动容器处理
	cfg.OnScroll = func(event ui.ScrollEvent) ui.EventResult {
		return state.View.Wheel(event)
	}

	// 窗口屏幕坐标与尺寸变化回调：当软件靠近屏幕边缘后，自动缩小为精简时间日期状态条
	cfg.OnFrameChange = func(frame ui.Rect) {
		if state.Window == nil && frame.X == 0 && frame.Y == 0 {
			return
		}
		state.HandleFrameChange(frame)
	}

	// 跨线程唤醒回调：在 UI 主线程安全消费待处理的窗口恢复或壁纸文件加载请求
	cfg.OnWake = func() {
		state.ProcessPendingWake()
	}

	// 窗口关闭按钮（✕）拦截回调：支持“最小化到后台系统托盘”或“直接退出程序”
	cfg.OnCloseRequest = func(allow func()) {
		state.Persist()
		if state.ForceQuit || state.Store.GetPrefs().CloseBehavior == storage.CloseBehaviorExit {
			allow()
			if state.Application != nil {
				state.Application.Quit()
			}
			return
		}
		if state.Window != nil {
			state.Window.Hide()
			return
		}
		allow()
	}

	// 窗口销毁前兜底保存最新状态、取消后台定时器并停止音频输出
	cfg.OnClosed = func() {
		state.CancelPreciseWake()
		state.CancelEdgeVerifyTimer()
		if state.Audio != nil {
			state.Audio.Stop()
		}
		state.Persist()
	}

	// 支持将本地图片文件或整个图片文件夹直接拖拽进窗口设置为壁纸/轮播图（仅在已解锁状态下生效）
	cfg.OnFileDrop = func(event ui.FileDropEvent) ui.EventResult {
		if state.License != nil && !state.License.IsFeatureUnlocked(time.Now()) {
			return ui.EventResult{}
		}
		if event.Phase == ui.FileDropDrop && len(event.Paths) > 0 {
			first := event.Paths[0]
			if info, err := os.Stat(first); err == nil && info.IsDir() {
				if count, err := state.Wallpaper.LoadFolder(first); err == nil && count > 0 {
					state.Persist()
					return ui.EventResult{Handled: true, Repaint: true}
				}
			}
			if len(event.Paths) > 1 {
				if state.Wallpaper.LoadImages(event.Paths) > 0 {
					state.Persist()
					return ui.EventResult{Handled: true, Repaint: true}
				}
			}
			if wallpaper.IsSupportedImageExt(first) {
				_ = state.Wallpaper.LoadImage(first)
				state.Persist()
				return ui.EventResult{Handled: true, Repaint: true}
			}
		}
		if event.Phase == ui.FileDropOver {
			return ui.EventResult{Handled: true}
		}
		return ui.EventResult{}
	}

	return cfg
}

// BuildStatusIcon 生成系统托盘使用的 32x32 像素高清时钟图标（RGBA 格式）。
// BuildStatusIcon generates a crisp 32x32 straight-RGBA clock icon for the system tray.
func BuildStatusIcon() app.StatusIcon {
	const sz = 32
	rgba := make([]byte, sz*sz*4)
	cx, cy := 15.5, 15.5
	rOuter := 13.5
	rInner := 11.0
	for y := range sz {
		for x := range sz {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist2 := dx*dx + dy*dy
			off := (y*sz + x) * 4
			if dist2 <= rOuter*rOuter {
				if dist2 >= rInner*rInner {
					// Luminous gold bezel (#F4B83A)
					rgba[off+0] = 0xF4
					rgba[off+1] = 0xB8
					rgba[off+2] = 0x3A
					rgba[off+3] = 0xFF
				} else {
					// Deep emerald-obsidian clock face (#0E262C)
					rgba[off+0] = 0x0E
					rgba[off+1] = 0x26
					rgba[off+2] = 0x2C
					rgba[off+3] = 0xFF
				}
			}
		}
	}
	// Draw 12-o'clock vertical hand and 3-o'clock horizontal hand in bright white
	for y := 7; y <= 16; y++ {
		for x := 15; x <= 16; x++ {
			off := (y*sz + x) * 4
			rgba[off+0], rgba[off+1], rgba[off+2], rgba[off+3] = 0xFF, 0xFF, 0xFF, 0xFF
		}
	}
	for x := 15; x <= 22; x++ {
		for y := 15; y <= 16; y++ {
			off := (y*sz + x) * 4
			rgba[off+0], rgba[off+1], rgba[off+2], rgba[off+3] = 0xFF, 0xBE, 0x0B, 0xFF
		}
	}
	return app.StatusIcon{
		Size: sz,
		RGBA: rgba,
	}
}
