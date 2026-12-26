package ui

import (
	"log"
	"sync"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/flex"
	"github.com/vivaui/viva/ui"
	"worldclock/pkg/alarm"
	"worldclock/pkg/audio"
	"worldclock/pkg/clock"
	"worldclock/pkg/i18n"
	"worldclock/pkg/iploc"
	"worldclock/pkg/license"
	"worldclock/pkg/rss"
	"worldclock/pkg/sleep"
	"worldclock/pkg/storage"
	"worldclock/pkg/timer"
	"worldclock/pkg/tracker"
	"worldclock/pkg/wallpaper"
	"worldclock/pkg/weather"
	"worldclock/pkg/world"
)

// Tab 表示顶部导航栏激活的功能屏幕枚举。
// Tab represents an active navigation screen.
type Tab string

const (
	TabClock    Tab = "clock"    // 主时钟页
	TabWorld    Tab = "world"    // 世界时钟页
	TabAlarms   Tab = "alarms"   // 闹钟管理页
	TabTimers   Tab = "timers"   // 倒计时与秒表页
	TabTracker  Tab = "tracker"  // 生产力专注计时（番茄钟）页
	TabSleep    Tab = "sleep"    // 睡眠与环境音页
	TabNews     Tab = "news"     // 每日资讯页
	TabSettings Tab = "settings" // 设置与偏好页
	TabPopout   Tab = "popout"   // 桌面悬浮小窗模式
)

// pendingEdgeOp 表示待在 UI 主线程 OnWake 回调中延迟执行的原生窗口几何操作。
// 之所以必须延迟到 OnWake（Paint 之外）执行，是因为 Windows 下的 SetWindowPos 会同步向当前窗口发送 WM_SIZE，
// 若在 Paint -> flex.View.Draw 期间同步调用，会立刻重入 Paint 并重置 flex.Frame 节点缓冲，导致外层继续绘制时数组越界闪退。
type pendingEdgeOp uint8

const (
	pendingEdgeNone         pendingEdgeOp = iota // 无待处理的边缘状态条窗口操作
	pendingEdgeShrink                            // 待将窗口缩小为贴边紧凑横条
	pendingEdgeRestore                           // 待将窗口从边缘状态条恢复为正常尺寸
	pendingEdgeVerifyShrink                      // 拖拽靠边终止模态循环后的一次性尺寸锁稳校验
)

// AppState 聚合应用程序运行时的所有领域管理器、窗口句柄、跨线程唤醒队列以及界面临时交互状态。
// AppState holds the full runtime application state.
type AppState struct {
	Store     *storage.Store     // 配置持久化存储
	World     *world.Manager     // 世界时钟管理器
	Scheduler *alarm.Scheduler   // 闹钟调度器
	TimerMgr  *timer.Manager     // 多倒计时管理器
	Stopwatch *timer.Stopwatch   // 高精度秒表
	Weather   *weather.Service   // 城市天气服务（支持按系统时区或公网 IP 经纬度查询真实天气，每 6 小时自动更新）
	IPLoc     *iploc.Service     // 公网 IP 地理定位服务（探测 IP 所在国家、省份、城市与经纬度，每 6 小时自动更新）
	Tracker   *tracker.Tracker   // 番茄专注计时器
	Sleep     *sleep.Session     // 睡眠助眠会话
	News      *rss.FeedStore     // 历史上的今天与精选事件流存储
	Wallpaper *wallpaper.Manager // 壁纸与轮播引擎
	Audio     *audio.Engine      // 原生程序化合成音频播放引擎（闹钟铃声与睡眠白噪音）
	License   *license.Manager   // 7天免费试用与 Pro 会员订阅管理器（支持 ¥3/月、¥28/年 及免付测试版）

	Invalidator *app.Invalidator // 跨线程触发窗口重绘与 OnWake 的通知器
	Window      *app.Window      // 当前主窗口引用
	Application *app.Application // 当前 Viva 应用实例引用
	ForceQuit   bool             // 是否由系统托盘菜单发起强制退出

	bgTimerMu              sync.Mutex    // 保护后台唤醒定时器的互斥锁
	bgTimer                *time.Timer   // 精确后台定时唤醒器，避免最小化到系统托盘后错过定时提醒
	bgTimerTarget          time.Time     // 当前已预约的唤醒目标时间（用于同目标去重，避免每帧重复分配 Timer）
	wakeMu                 sync.Mutex    // 保护跨线程唤醒队列与延迟窗口操作队列的互斥锁
	pendingShowWindow      bool          // 是否存在待处理的恢复显示主窗口请求
	pendingCloseWindow     bool          // 是否存在待延迟执行的关闭主窗口并退出请求（避免 Paint 内同步 Close 重入）
	pendingWallpaperFiles  []string      // 异步文件选择框选中的待加载壁纸文件列表
	pendingWallpaperFolder string        // 异步文件夹选择框选中的待加载壁纸目录
	pendingEdgeOp          pendingEdgeOp // 待延迟执行的边缘状态条窗口缩放操作（规避 Paint 内 SetWindowPos 同步重入崩溃）
	pendingEdgeDir         string        // 待收缩停靠的屏幕边缘方向
	pendingEdgeFrame       ui.Rect       // 待缩放/恢复参考的正常窗口矩形
	edgeVerifyTimer        *time.Timer   // 拖拽收缩后的 45ms 尺寸兜底校验定时器（可在 ExitEdgeBar/OnClosed 时取消）
	pendingTopmostSet      bool          // 是否存在待延迟同步的窗口置顶状态
	pendingTopmostVal      bool          // 待设置的窗口置顶开关值
	lastAlarmActive        bool          // 上一帧是否处于闹钟/倒计时响铃状态（用于边沿触发安全唤醒窗口）

	ActiveTab Tab  // 当前激活的功能标签页
	IsPopout  bool // 是否处于紧凑型悬浮小窗模式
	IsEdgeBar bool // 是否处于靠近屏幕边缘自动缩小的状态条模式

	// 屏幕边缘收缩状态条几何与防抖状态
	DockedEdge                   string  // 当前停靠边缘方向 ("top", "left", "right", "bottom")
	LastNormalFrame              ui.Rect // 最近一次正常窗口的内容区屏幕坐标与尺寸
	SavedNormalFrame             ui.Rect // 进入边缘状态条前保存的正常窗口矩形
	SuppressEdgeBarUntilMoveAway bool    // 点击“恢复正常”按钮后，在窗口移出边缘前暂时屏蔽自动收缩

	// 开机自动启动、窗口置顶、全局系统字体与边缘状态条缩放钩子（测试可注入自定义回调）
	AutostartHook     func(enabled bool) error
	TopmostHook       func(enabled bool)
	FontFamilyHook    func(family string)
	ShrinkWindowHook  func(edge string, normalFrame ui.Rect)
	RestoreWindowHook func(savedFrame ui.Rect)
	topmostSynced     bool // 是否已在窗口首帧完成初始置顶状态同步

	// 系统字体库惰性缓存与分页浏览状态（仅在首次访问时读取一次系统字体，渲染帧内零开销）
	systemFontsLoaded  bool     // 是否已读取并过滤当前电脑已安装的字体列表
	systemFonts        []string // 当前电脑已安装的可读系统字体族列表（已过滤符号字体）
	ShowAllSystemFonts bool     // 在“🌐 语言”设置中是否展开完整系统字体库列表
	SystemFontPage     int      // 完整系统字体库列表的当前分页页码（从 0 开始）

	// 界面辅助交互状态
	NewsCategory       string             // 资讯页当前选中的分类过滤
	SleepDuration      time.Duration      // 睡眠页选中的倒计时时长
	SleepSound         sleep.AmbientSound // 睡眠页选中的环境音
	SettingsTab        string             // 设置页当前选中的子分类 ("font", "wallpaper", "lang", "clock", "pro", "about")
	ShowProModal       bool               // 是否在主窗口展示 Pro 会员订阅与 7 天试用弹窗面板
	ShowAddCityModal   bool               // 是否展开“添加世界时钟城市”面板
	DuplicateCityAlert string             // 重复添加城市提醒弹窗的城市名称（非空时展示模态对话框）
	SelectedContinent  string             // 选城面板当前选中的大洲过滤条件
	CitySearchQuery    string             // 选城面板当前输入的搜索关键词
	CitySearchField    flex.Field         // 选城搜索文本输入框组件状态
	lastFieldText      string             // 上一帧搜索框文本快照，用于检测用户输入变化
	ShowNewAlarmModal  bool               // 是否展开“新建闹钟”面板
	NewAlarmTitle      string             // 新建闹钟的标题
	NewAlarmHour       int                // 新建闹钟的小时 (0-23)
	NewAlarmMinute     int                // 新建闹钟的分钟 (0-59)
	NewAlarmSchedule   alarm.ScheduleType // 新建闹钟的重复规则
	NewAlarmWeekdays   [7]bool            // 新建闹钟的自定义星期掩码
	NewAlarmSound      string             // 新建闹钟选中的铃声名称 ("Classic Chime", "Gentle Chime", "Digital Bell")

	// 倒计时任务新建/编辑面板状态
	ShowTimerModal    bool       // 是否展开“新建/编辑倒计时任务”面板
	EditingTimerID    string     // 正在编辑的任务 ID（为空表示新建自定义任务）
	TimerNameField    flex.Field // 倒计时任务名称输入框组件状态
	TimerModalHours   int        // 倒计时设定小时 (0-23)
	TimerModalMinutes int        // 倒计时设定分钟 (0-59)
	TimerModalSeconds int        // 倒计时设定秒数 (0-59)

	// Flex 声明式布局视图容器（跨帧复用内部布局缓冲区以实现零额外分配）
	View flex.View

	// 当前帧统一的本地时间与 UTC 时间戳快照
	Now     time.Time
	UTC     time.Time
	NowHook func() time.Time // 测试与仿真时间注入钩子（若为空则使用 time.Now()）

	// 最近一次非致命持久化或开机自启错误（供日志排障与诊断视图查询）
	LastError string

	// 硬件性能优化缓存：缓存当天的公历/农历双历、所在地与节日徽章，以及选城搜索过滤列表（避免每秒/每帧重复计算与堆分配）
	dailyCache         DailyClockCache
	cachedCatalogValid bool
	cachedCatalogQuery string
	cachedCatalogCont  string
	cachedCatalog      []world.City
}

// DailyClockCache 缓存同一自然日、同一时区偏移与同一语言下的阳历/农历双历文本、所在地徽章与节日徽章，
// 将原本每秒重复执行的 1900-2050 农历推算与节日扫描降至每天仅计算 1 次。
type DailyClockCache struct {
	valid        bool
	year         int
	month        time.Month
	day          int
	tzOffset     int
	lang         string
	SysLoc       clock.SystemLocation
	LocationText string
	SolarText    string
	LunarText    string
	HolidayBadge string
}

// DailyClockMeta 返回当前本地时间的日历、所在地与节日缓存快照（同一自然日内 O(1) 零内存分配命中）。
func (a *AppState) DailyClockMeta(localNow time.Time, langStr string) DailyClockCache {
	y, m, d := localNow.Date()
	_, tzOff := localNow.Zone()
	if a.dailyCache.valid &&
		a.dailyCache.year == y &&
		a.dailyCache.month == m &&
		a.dailyCache.day == d &&
		a.dailyCache.tzOffset == tzOff &&
		a.dailyCache.lang == langStr {
		return a.dailyCache
	}
	sysLoc := clock.DetectSystemLocation(localNow)
	locBadge := sysLoc.FormatBadge(langStr)
	solarStr, lunarStr := clock.FormatDualCalendar(localNow, langStr)
	holidays := clock.GetHolidays(localNow, sysLoc.CountryCode)
	holBadge := clock.FormatHolidayBadge(holidays, langStr)
	a.dailyCache = DailyClockCache{
		valid:        true,
		year:         y,
		month:        m,
		day:          d,
		tzOffset:     tzOff,
		lang:         langStr,
		SysLoc:       sysLoc,
		LocationText: locBadge,
		SolarText:    solarStr,
		LunarText:    lunarStr,
		HolidayBadge: holBadge,
	}
	return a.dailyCache
}

// FilteredCatalog 返回经搜索关键词与大洲过滤后的 193 国城市列表（带输入缓存，避免弹窗每帧重绘重复遍历与切片分配）。
func (a *AppState) FilteredCatalog() []world.City {
	if a.cachedCatalogValid &&
		a.cachedCatalogQuery == a.CitySearchQuery &&
		a.cachedCatalogCont == a.SelectedContinent {
		return a.cachedCatalog
	}
	a.cachedCatalog = world.SearchCatalog(a.CitySearchQuery, a.SelectedContinent)
	a.cachedCatalogQuery = a.CitySearchQuery
	a.cachedCatalogCont = a.SelectedContinent
	a.cachedCatalogValid = true
	return a.cachedCatalog
}

// NewAppState initializes application state with persistent storage.
func NewAppState(store *storage.Store) *AppState {
	if store == nil {
		store = storage.NewStore("")
	}
	s := store.Get()

	// Initialize managers with persisted data
	worldMgr := world.NewManager(s.WorldCities)
	alarmSched := alarm.NewScheduler(s.Alarms)
	timerMgr := timer.NewManagerWithTimers(s.Timers)
	sw := timer.NewStopwatch()
	wSvc := weather.NewService()
	wSvc.SetCoordResolver(func(cityID string) (float64, float64, bool) {
		if c, ok := world.FindCityByID(cityID); ok {
			return c.Latitude, c.Longitude, true
		}
		return 0, 0, false
	})
	tr := tracker.NewTracker(nil)
	sl := sleep.NewSession()
	news := rss.NewFeedStore()
	wpMgr := wallpaper.NewManager(s.Wallpaper)
	audioEng := audio.NewEngine()
	licMgr := license.NewManager(s.License, time.Now())
	ipSvc := iploc.NewService()
	var weekdays [7]bool
	weekdays[2] = true
	weekdays[3] = true
	weekdays[4] = true
	weekdays[5] = true

	activeTab := TabClock
	if s.PopoutMode {
		activeTab = TabPopout
	}

	st := &AppState{
		Store:             store,
		World:             worldMgr,
		Scheduler:         alarmSched,
		TimerMgr:          timerMgr,
		Stopwatch:         sw,
		Weather:           wSvc,
		IPLoc:             ipSvc,
		Tracker:           tr,
		Sleep:             sl,
		News:              news,
		Wallpaper:         wpMgr,
		Audio:             audioEng,
		License:           licMgr,
		ActiveTab:         activeTab,
		IsPopout:          s.PopoutMode,
		NewsCategory:      "All",
		SleepDuration:     30 * time.Minute,
		SleepSound:        sleep.SoundRain,
		SettingsTab:       "lang",
		NewAlarmHour:      8,
		NewAlarmMinute:    0,
		NewAlarmTitle:     "New Alarm",
		NewAlarmSchedule:  alarm.ScheduleDaily,
		NewAlarmWeekdays:  weekdays,
		NewAlarmSound:     "Classic Chime",
		TimerModalHours:   0,
		TimerModalMinutes: 10,
		TimerModalSeconds: 0,
	}
	st.SyncFontFamily()
	return st
}

// IsProUnlocked 判断当前是否处于 7 天全功能免费试用期内或已开通 Pro 会员。
// 当试用期结束且未付费时返回 false，应用自动优雅降级为免费基础版（保留基础时钟、2 城市、1 闹钟、1 倒计时与秒表）。
func (a *AppState) IsProUnlocked(now time.Time) bool {
	if a.License == nil {
		return true
	}
	if now.IsZero() {
		now = a.Now
	}
	return a.License.IsFeatureUnlocked(now)
}

// Lang 返回当前选中的界面显示语言（未手动指定时自动检测操作系统语言；使用 GetPrefs 零切片分配读取）。
// Lang returns current selected language, auto-detecting OS language when unset.
func (a *AppState) Lang() i18n.Language {
	l := i18n.Language(a.Store.GetPrefs().Language)
	if l == "" {
		return i18n.DetectSystemLanguage()
	}
	return l
}

// T 根据当前激活语言翻译指定词条 key。
// T returns translated string for key in current language.
func (a *AppState) T(key string) string {
	return i18n.T(a.Lang(), key)
}

// recordError 记录非致命的持久化或系统集成错误，并输出标准日志以便排障（不再静默丢弃错误）。
func (a *AppState) recordError(op string, err error) {
	if err == nil {
		return
	}
	a.LastError = op + ": " + err.Error()
	log.Printf("[worldclock] %s failed: %v", op, err)
}

// ClearLastError 清除已记录的最近错误提示。
func (a *AppState) ClearLastError() {
	a.LastError = ""
}

// Persist 将内存中的世界城市、闹钟、倒计时任务、悬浮窗状态、壁纸配置与 Pro 订阅状态同步持久化至磁盘。
// Persist syncs active in-memory lists back into storage.
func (a *AppState) Persist() {
	err := a.Store.Update(func(cfg *storage.Settings) {
		cfg.WorldCities = a.World.Cities()
		cfg.Alarms = a.Scheduler.Alarms()
		cfg.Timers = a.TimerMgr.ExportTimers()
		cfg.PopoutMode = a.IsPopout
		cfg.Wallpaper = a.Wallpaper.Config()
		if a.License != nil {
			cfg.License = a.License.Config()
		}
	})
	if err != nil {
		a.recordError("persist settings", err)
	}
}

// UpdateSettings 在同步当前内存列表状态的前提下执行自定义设置修改回调 fn 并立即持久化。
// UpdateSettings updates settings in Store while guaranteeing that live WorldCities, Alarms,
// Timers, PopoutMode, and Wallpaper state are always synchronized before writing to disk.
func (a *AppState) UpdateSettings(fn func(*storage.Settings)) {
	err := a.Store.Update(func(cfg *storage.Settings) {
		cfg.WorldCities = a.World.Cities()
		cfg.Alarms = a.Scheduler.Alarms()
		cfg.Timers = a.TimerMgr.ExportTimers()
		cfg.PopoutMode = a.IsPopout
		cfg.Wallpaper = a.Wallpaper.Config()
		if a.License != nil {
			cfg.License = a.License.Config()
		}
		if fn != nil {
			fn(cfg)
		}
	})
	if err != nil {
		a.recordError("update settings", err)
	}
}

// RequestShowWindow 从任意后台协程安全请求在 UI 主线程恢复并显示主窗口。
// RequestShowWindow queues a request to show/restore the main window on the UI thread.
func (a *AppState) RequestShowWindow() {
	a.wakeMu.Lock()
	a.pendingShowWindow = true
	a.wakeMu.Unlock()
	a.Invalidate()
}

// RequestCloseWindow 将关闭窗口并退出应用的请求延迟至 OnWake 执行，避免在 Paint/flex.View.Draw 期间同步触发 Win32 WM_CLOSE 重入。
func (a *AppState) RequestCloseWindow() {
	a.ForceQuit = true
	a.wakeMu.Lock()
	a.pendingCloseWindow = true
	a.wakeMu.Unlock()
	a.Invalidate()
}

// QueueWallpaperFiles 将异步文件选择框选中的图片路径列表入队，交由 UI 主线程加载。
// QueueWallpaperFiles queues selected wallpaper file paths from an async file dialog for the UI thread.
func (a *AppState) QueueWallpaperFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	a.wakeMu.Lock()
	a.pendingWallpaperFiles = append([]string(nil), paths...)
	a.wakeMu.Unlock()
	a.Invalidate()
}

// QueueWallpaperFolder 将异步文件夹选择框选中的目录路径入队，交由 UI 主线程加载。
// QueueWallpaperFolder queues a selected wallpaper folder path from an async folder dialog for the UI thread.
func (a *AppState) QueueWallpaperFolder(dir string) {
	if dir == "" {
		return
	}
	a.wakeMu.Lock()
	a.pendingWallpaperFolder = dir
	a.wakeMu.Unlock()
	a.Invalidate()
}

// ProcessPendingWake 在 UI 主线程的 OnWake 回调中安全消费跨线程唤醒事件与延迟窗口操作
// （恢复显示主窗口、加载壁纸、执行边缘状态条缩放/恢复、同步窗口置顶状态）。
// 所有可能向 Win32 窗口同步派发 WM_SIZE/WM_WINDOWPOSCHANGED 的原生 API 均统一在此处（Paint/flex.View.Draw 之外）执行，
// 彻底杜绝绘制帧内重入导致 flex.Frame 节点缓冲损坏或数组越界闪退。
// ProcessPendingWake runs on the window thread inside OnWake before painting.
func (a *AppState) ProcessPendingWake() {
	a.wakeMu.Lock()
	showWin := a.pendingShowWindow
	closeWin := a.pendingCloseWindow
	files := a.pendingWallpaperFiles
	folder := a.pendingWallpaperFolder
	edgeOp := a.pendingEdgeOp
	edgeDir := a.pendingEdgeDir
	edgeFrame := a.pendingEdgeFrame
	topmostSet := a.pendingTopmostSet
	topmostVal := a.pendingTopmostVal
	a.pendingShowWindow = false
	a.pendingCloseWindow = false
	a.pendingWallpaperFiles = nil
	a.pendingWallpaperFolder = ""
	a.pendingEdgeOp = pendingEdgeNone
	a.pendingEdgeDir = ""
	a.pendingEdgeFrame = ui.Rect{}
	a.pendingTopmostSet = false
	a.wakeMu.Unlock()

	if closeWin {
		if a.Window != nil {
			a.Window.Close()
		}
		if a.Application != nil {
			a.Application.Quit()
		}
		return
	}
	if showWin && a.Window != nil {
		a.Window.Show()
	}
	if len(files) > 0 {
		if len(files) == 1 {
			_ = a.Wallpaper.LoadImage(files[0])
		} else {
			a.Wallpaper.LoadImages(files)
		}
		a.Persist()
	}
	if folder != "" {
		_, _ = a.Wallpaper.LoadFolder(folder)
		a.Persist()
	}
	switch edgeOp {
	case pendingEdgeShrink:
		if a.ShrinkWindowHook != nil {
			a.ShrinkWindowHook(edgeDir, edgeFrame)
		} else if platformShrinkWindowToEdgeBar(edgeDir, edgeFrame) {
			// 本次收缩在鼠标拖拽模态循环期间触发，已发送 WM_CANCELMODE 终止拖拽；
			// 安排一次性 45ms 兜底校验（非轮询），防止系统拖动收尾覆盖刚缩小的状态条尺寸。
			dirCopy := edgeDir
			frameCopy := edgeFrame
			a.wakeMu.Lock()
			if a.edgeVerifyTimer != nil {
				a.edgeVerifyTimer.Stop()
			}
			var verifyTimer *time.Timer
			verifyTimer = time.AfterFunc(45*time.Millisecond, func() {
				a.wakeMu.Lock()
				if a.edgeVerifyTimer == verifyTimer {
					a.edgeVerifyTimer = nil
				}
				if a.pendingEdgeOp == pendingEdgeNone {
					a.pendingEdgeOp = pendingEdgeVerifyShrink
					a.pendingEdgeDir = dirCopy
					a.pendingEdgeFrame = frameCopy
				}
				a.wakeMu.Unlock()
				a.Invalidate()
			})
			a.edgeVerifyTimer = verifyTimer
			a.wakeMu.Unlock()
		}
	case pendingEdgeVerifyShrink:
		if a.IsEdgeBar && a.ShrinkWindowHook == nil {
			platformEnsureEdgeBarSize(edgeDir, edgeFrame)
		}
	case pendingEdgeRestore:
		if a.RestoreWindowHook != nil {
			a.RestoreWindowHook(edgeFrame)
		} else {
			platformRestoreWindowFromEdgeBar(edgeFrame)
		}
	}
	if topmostSet {
		if a.TopmostHook != nil {
			a.TopmostHook(topmostVal)
		} else {
			platformSetWindowTopmost(topmostVal)
		}
	}
}

// ResetScroll 在切换标签页或子标签页时将对应 ScrollArea 的滚动位置重置回顶部。
// ResetScroll resets scroll offset back to top.
func (a *AppState) ResetScroll() {
	if ss := a.View.ScrollState(IDScrollSettings); ss != nil {
		ss.Offset = 0
	}
}

// ResetModalScroll 将世界时钟选城弹窗的滚动位置重置回顶部。
// ResetModalScroll resets city modal scroll back to top.
func (a *AppState) ResetModalScroll() {
	if ss := a.View.ScrollState(IDScrollCityModal); ss != nil {
		ss.Offset = 0
	}
}

// SetCitySearchQuery 更新选城面板搜索关键词并同步刷新输入框组件文本与滚动条位置。
// SetCitySearchQuery updates the city search query and synchronizes the interactive text field.
func (a *AppState) SetCitySearchQuery(q string) {
	a.CitySearchQuery = q
	a.CitySearchField.SetText(q)
	a.lastFieldText = q
	a.ResetModalScroll()
}

// ClockColor 返回用户自定义的时钟数字高亮颜色；若未指定则回退为主题前景色。
// ClockColor returns user-customized clock font color or theme foreground.
func (a *AppState) ClockColor(theme ui.Theme) ui.Color {
	col := a.Store.GetPrefs().ClockFontColor
	switch col {
	case "white":
		return ui.RGB24(0xEDEDED)
	case "gold":
		return ui.RGB24(0xFFBE0B)
	case "olive":
		return ui.RGB24(0x708238)
	case "cyan":
		return ui.RGB24(0x4CC9F0)
	case "purple":
		return ui.RGB24(0xB5838D)
	case "coral":
		return ui.RGB24(0xE76F51)
	default:
		return theme.Foreground
	}
}

// EffectiveClockFontSize 计算经全局界面缩放系数 (FontScale) 加权后的主时钟有效字号。
// EffectiveClockFontSize returns user-customized font size scaled by FontScale.
func (a *AppState) EffectiveClockFontSize() float32 {
	cfg := a.Store.GetPrefs()
	sz := float32(cfg.ClockFontSize)
	if sz <= 0 {
		sz = 64
	}
	scale := cfg.FontScale
	if scale <= 0 {
		scale = 1.0
	}
	return sz * scale
}

// Invalidate 跨协程安全地通知 Viva 渲染管线触发下一帧重绘。
// Invalidate requests a repaint across goroutine boundaries.
func (a *AppState) Invalidate() {
	if a.Invalidator != nil {
		a.Invalidator.Invalidate()
	}
}

// SchedulePreciseWake 在后台安排一个精准的一次性唤醒定时器，确保即使窗口隐藏在系统托盘或处于空闲状态，
// 也能在闹钟到达、倒计时到期、番茄钟阶段切换或睡眠模式结束的最早时刻精准唤醒 UI 线程。
// 若目标时间戳与已预约的 bgTimerTarget 相同则直接复用，杜绝每帧 Paint 重复分配 time.AfterFunc。
func (a *AppState) SchedulePreciseWake(target time.Time) {
	if a.Invalidator == nil || target.IsZero() {
		return
	}
	delay := time.Until(target)
	if delay <= 0 {
		a.Invalidate()
		return
	}
	a.bgTimerMu.Lock()
	defer a.bgTimerMu.Unlock()
	if a.bgTimer != nil && target.Equal(a.bgTimerTarget) {
		return
	}
	if a.bgTimer != nil {
		a.bgTimer.Stop()
	}
	a.bgTimerTarget = target
	a.bgTimer = time.AfterFunc(delay, func() {
		a.bgTimerMu.Lock()
		if a.bgTimerTarget.Equal(target) {
			a.bgTimerTarget = time.Time{}
			a.bgTimer = nil
		}
		a.bgTimerMu.Unlock()
		a.Invalidate()
	})
}

// CancelPreciseWake 停止并清理已预约的后台精准唤醒定时器（在无待唤醒事件或窗口关闭时调用）。
func (a *AppState) CancelPreciseWake() {
	a.bgTimerMu.Lock()
	defer a.bgTimerMu.Unlock()
	if a.bgTimer != nil {
		a.bgTimer.Stop()
		a.bgTimer = nil
	}
	a.bgTimerTarget = time.Time{}
}

// ceilToSecond 将目标时间向上取整至整秒，既保持连续 Paint 帧的目标时间戳稳定以配合去重，
// 又确保结果绝不早于真实到期时刻（杜绝到期前最后 500ms 向下取整导致 delay<=0 空转）。
func ceilToSecond(t time.Time) time.Time {
	trunc := t.Truncate(time.Second)
	if !t.Equal(trunc) {
		return trunc.Add(time.Second)
	}
	return trunc
}

// NextWakeDeadline 计算所有已启用闹钟、运行中倒计时、活动番茄钟以及睡眠定时的最早到期时刻。
// 对运行中倒计时/番茄/睡眠的到期时刻向上对齐整秒，确保连续 Paint 帧中目标时间戳稳定且不早于实际到期点。
func (a *AppState) NextWakeDeadline(now time.Time) (time.Time, bool) {
	var earliest time.Time
	consider := func(t time.Time) {
		if t.IsZero() {
			return
		}
		if earliest.IsZero() || t.Before(earliest) {
			earliest = t
		}
	}

	if a.Scheduler != nil {
		if nextAlarm, ok := a.Scheduler.NextOccurrence(now); ok {
			consider(nextAlarm)
		}
	}
	if a.TimerMgr != nil {
		for _, tm := range a.TimerMgr.Timers() {
			if tm.State == timer.StateRunning && tm.Remaining > 0 {
				consider(ceilToSecond(now.Add(tm.Remaining)))
			}
		}
	}
	if a.Tracker != nil {
		st := a.Tracker.Status()
		if st == tracker.StatusWorking || st == tracker.StatusShortBreak || st == tracker.StatusBigBreak {
			_, _, _, rem := a.Tracker.Stats()
			if rem > 0 {
				consider(ceilToSecond(now.Add(rem)))
			}
		}
	}
	if a.Sleep != nil {
		if rem := a.Sleep.Remaining(now); rem > 0 {
			consider(ceilToSecond(now.Add(rem)))
		}
	}
	return earliest, !earliest.IsZero()
}

// SetAutoStart 更新“开机自动启动”设置并同步写入操作系统当前用户的登录启动项。
func (a *AppState) SetAutoStart(enabled bool) {
	a.UpdateSettings(func(s *storage.Settings) {
		s.AutoStart = enabled
	})
	var err error
	if a.AutostartHook != nil {
		err = a.AutostartHook(enabled)
	} else {
		err = SyncSystemAutostart(enabled)
	}
	if err != nil {
		a.recordError("sync autostart", err)
	}
}

// SetTopmost 更新“窗口置顶锁定”设置并调度操作系统底层 API 将主窗口设为总在最前 (HWND_TOPMOST) 或取消置顶。
// 真实桌面环境下通过 wakeMu + Invalidate 延迟至 OnWake 执行，避免在 Paint 绘制期间同步触发 Win32 窗口消息重入。
func (a *AppState) SetTopmost(enabled bool) {
	a.UpdateSettings(func(s *storage.Settings) {
		s.Topmost = enabled
	})
	a.topmostSynced = true
	if a.TopmostHook != nil {
		a.wakeMu.Lock()
		a.pendingTopmostSet = false
		a.wakeMu.Unlock()
		a.TopmostHook(enabled)
	} else {
		a.wakeMu.Lock()
		a.pendingTopmostSet = true
		a.pendingTopmostVal = enabled
		a.wakeMu.Unlock()
	}
	a.Invalidate()
}

// SyncTopmost 将持久化配置中的窗口置顶状态同步到操作系统窗口句柄。
func (a *AppState) SyncTopmost() {
	enabled := a.Store.GetPrefs().Topmost
	a.topmostSynced = true
	if a.TopmostHook != nil {
		a.wakeMu.Lock()
		a.pendingTopmostSet = false
		a.wakeMu.Unlock()
		a.TopmostHook(enabled)
	} else if enabled {
		a.wakeMu.Lock()
		a.pendingTopmostSet = true
		a.pendingTopmostVal = true
		a.wakeMu.Unlock()
		a.Invalidate()
	}
}

// SystemFonts 惰性加载并缓存当前电脑操作系统已安装的可读字体族列表（自动过滤符号字体，整个生命周期仅枚举一次）。
func (a *AppState) SystemFonts() []string {
	if !a.systemFontsLoaded {
		a.systemFonts = LoadInstalledSystemFonts()
		a.systemFontsLoaded = true
	}
	return a.systemFonts
}

// SetFontFamily 校验并应用用户选择的系统字体作为应用全局字体（若目标字体不存在或不可读则自动回退为系统默认字体）。
func (a *AppState) SetFontFamily(family string) {
	safe := ResolveSafeFontFamily(family, a.SystemFonts())
	a.UpdateSettings(func(s *storage.Settings) {
		s.FontFamily = safe
	})
	if a.FontFamilyHook != nil {
		a.FontFamilyHook(safe)
	} else {
		ApplyProcessFontFamily(safe)
	}
	a.Invalidate()
}

// SyncFontFamily 在启动时校验持久化配置中的 FontFamily 是否在当前电脑可用；
// 若配置文件跨电脑迁移后原字体不存在，则自动平滑回退为系统默认字体并应用至 Viva DirectWrite 引擎。
func (a *AppState) SyncFontFamily() {
	requested := a.Store.GetPrefs().FontFamily
	if requested == "" {
		if a.FontFamilyHook != nil {
			a.FontFamilyHook("")
		} else {
			ApplyProcessFontFamily("")
		}
		return
	}
	safe := ResolveSafeFontFamily(requested, a.SystemFonts())
	if safe != requested {
		a.UpdateSettings(func(s *storage.Settings) {
			s.FontFamily = safe
		})
	}
	if a.FontFamilyHook != nil {
		a.FontFamilyHook(safe)
	} else {
		ApplyProcessFontFamily(safe)
	}
}

// ApplyDigitsFont 为时钟与计时器数字应用字体样式：
// 当使用“系统默认”字体 (FontFamily == "") 时启用等宽数字 (.Mono())；
// 当用户在“🌐 语言”中指定了系统字体时，使用 SetInterfaceFontFamily 设置的全局系统字体，使时钟数字与界面文字统一呈现所选字体。
func (a *AppState) ApplyDigitsFont(b flex.Box) flex.Box {
	if a.Store.GetPrefs().FontFamily == "" {
		return b.Mono()
	}
	return b
}

// EnterEdgeBar 进入屏幕边缘精简状态条模式，并异步调度将桌面窗口缩小为顶部/边缘紧凑横条。
// 原生窗口缩放（SetWindowPos）严格延迟到 OnWake（ProcessPendingWake）中执行，避免在 Paint/flex.View.Draw
// 期间同步触发 WM_SIZE 造成 Paint 重入并破坏外层布局缓冲引发闪退。
func (a *AppState) EnterEdgeBar(edge string) {
	if a.License != nil && !a.License.IsFeatureUnlocked(time.Now()) {
		return
	}
	if edge == "" {
		edge = "top"
	}
	if a.LastNormalFrame.Width > 0 && a.LastNormalFrame.Height > 0 {
		a.SavedNormalFrame = a.LastNormalFrame
	} else if a.SavedNormalFrame.Width <= 0 {
		a.SavedNormalFrame = ui.Rect{X: 120, Y: 90, Width: 840, Height: 580}
	}
	a.IsEdgeBar = true
	a.DockedEdge = edge
	a.wakeMu.Lock()
	a.pendingEdgeOp = pendingEdgeShrink
	a.pendingEdgeDir = edge
	a.pendingEdgeFrame = a.SavedNormalFrame
	a.wakeMu.Unlock()
	a.Invalidate()
}

// CancelEdgeVerifyTimer 停止并清理尚未触发的 45ms 边缘收缩兜底校验定时器（退出状态条或关闭窗口时调用）。
func (a *AppState) CancelEdgeVerifyTimer() {
	a.wakeMu.Lock()
	defer a.wakeMu.Unlock()
	if a.edgeVerifyTimer != nil {
		a.edgeVerifyTimer.Stop()
		a.edgeVerifyTimer = nil
	}
}

// ExitEdgeBar 退出屏幕边缘状态条模式，恢复正常窗口界面与尺寸，并设置防抖锁避免立即再次触发收缩。
// 原生窗口尺寸恢复同样延迟到 OnWake（ProcessPendingWake）中执行，防止 Paint 内同步触发 WM_SIZE 重入。
func (a *AppState) ExitEdgeBar() {
	a.IsEdgeBar = false
	a.SuppressEdgeBarUntilMoveAway = true
	a.wakeMu.Lock()
	if a.edgeVerifyTimer != nil {
		a.edgeVerifyTimer.Stop()
		a.edgeVerifyTimer = nil
	}
	a.pendingEdgeOp = pendingEdgeRestore
	a.pendingEdgeDir = ""
	a.pendingEdgeFrame = a.SavedNormalFrame
	a.wakeMu.Unlock()
	a.Invalidate()
}

// HandleFrameChange 处理窗口位置或尺寸变化事件（由 Viva Config.OnFrameChange 回调驱动）。
// 当检测到窗口靠近屏幕边缘且已启用边缘收缩功能时，自动将窗口收缩为状态条模式。
func (a *AppState) HandleFrameChange(frame ui.Rect) {
	if a.License != nil && !a.License.IsFeatureUnlocked(time.Now()) {
		return
	}
	if frame.Width <= 0 || frame.Height <= 0 {
		return
	}
	if a.Window != nil && (a.Window.Maximized() || a.Window.Minimized() || a.Window.Fullscreen()) {
		return
	}
	if a.IsEdgeBar {
		// 防自愈保护：若处于状态条模式期间被系统拖动收尾意外拉回大尺寸，预约一次尺寸锁稳校验
		if frame.Height > 220 {
			a.wakeMu.Lock()
			if a.pendingEdgeOp == pendingEdgeNone {
				a.pendingEdgeOp = pendingEdgeVerifyShrink
				a.pendingEdgeDir = a.DockedEdge
				a.pendingEdgeFrame = a.SavedNormalFrame
			}
			a.wakeMu.Unlock()
			a.Invalidate()
		}
		return
	}

	workArea := platformGetMonitorWorkArea(frame)
	edge := DetectScreenEdge(frame, workArea)
	if edge == "" {
		a.LastNormalFrame = frame
		if a.SuppressEdgeBarUntilMoveAway && IsAwayFromEdge(frame, workArea, a.DockedEdge) {
			a.SuppressEdgeBarUntilMoveAway = false
		}
		return
	}

	if !a.Store.GetPrefs().EdgeDockEnabled {
		a.LastNormalFrame = frame
		return
	}
	if a.SuppressEdgeBarUntilMoveAway {
		return
	}

	if a.LastNormalFrame.Width <= 0 || a.LastNormalFrame.Height <= 0 {
		a.LastNormalFrame = ui.Rect{X: frame.X, Y: frame.Y, Width: 840, Height: 580}
	}
	a.EnterEdgeBar(edge)
}
