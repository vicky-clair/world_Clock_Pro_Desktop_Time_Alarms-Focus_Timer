// Package iploc 提供基于公网 IP 的地理位置（国家、城市、经纬度）异步探测与缓存。
package iploc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Info 保存公网 IP 探测结果。
type Info struct {
	IP          string    `json:"query"`
	Country     string    `json:"country"`     // 本地化国家名（如 "中国", "新加坡", "United States"）
	CountryCode string    `json:"countryCode"` // 如 "CN", "SG", "US"
	RegionName  string    `json:"regionName"`  // 省/州名
	City        string    `json:"city"`        // 城市名
	Latitude    float64   `json:"lat"`         // 纬度
	Longitude   float64   `json:"lon"`         // 经度
	Timezone    string    `json:"timezone"`    // 时区标识
	ISP         string    `json:"isp"`         // 网络运营商
	UpdatedAt   time.Time `json:"updatedAt"`   // 更新时间
	IsSuccess   bool      `json:"isSuccess"`   // 是否探测成功
}

// MaskIP 对 IP 地址进行脱敏显示（如 "45.129.228.101" -> "45.129.***.101"），保护用户网络隐私。
func MaskIP(ip string) string {
	ip = strings.TrimSpace(ip)
	parts := strings.Split(ip, ".")
	if len(parts) == 4 {
		return fmt.Sprintf("%s.%s.***.%s", parts[0], parts[1], parts[3])
	}
	if strings.Contains(ip, ":") {
		colonParts := strings.Split(ip, ":")
		if len(colonParts) >= 4 {
			return fmt.Sprintf("%s:%s:****:%s", colonParts[0], colonParts[1], colonParts[len(colonParts)-1])
		}
	}
	return ip
}

// FormatLocation 返回包含“国家 省份 城市”的完整地理位置文本。
// 例如："中国 广东 广州"、"中国 北京"、"新加坡"、"美国 加利福尼亚 洛杉矶"。
func (info Info) FormatLocation() string {
	if !info.IsSuccess || info.Country == "" {
		return ""
	}
	// 城市国家（如新加坡、摩纳哥等），国家名与城市名相同，直接返回国家名
	if strings.EqualFold(info.City, info.Country) {
		return info.Country
	}

	var parts []string
	parts = append(parts, info.Country)

	// 若省份存在且不与国家名或城市名重复，则追加省份
	if info.RegionName != "" &&
		!strings.EqualFold(info.RegionName, info.Country) &&
		!strings.EqualFold(info.RegionName, info.City) {
		parts = append(parts, info.RegionName)
	}

	// 追加城市名
	if info.City != "" && !strings.EqualFold(info.City, info.Country) {
		parts = append(parts, info.City)
	}

	return strings.Join(parts, " ")
}

// FormatBadge 根据当前界面语言返回 IP 所在国家的展示徽章文本（包含完整公网 IP 地址）。
func (info Info) FormatBadge(lang string) string {
	if !info.IsSuccess || info.Country == "" {
		return ""
	}
	ipStr := strings.TrimSpace(info.IP)
	switch lang {
	case "zh":
		if ipStr != "" {
			return fmt.Sprintf("🌐 IP 所在国家：%s (%s)", info.Country, ipStr)
		}
		return fmt.Sprintf("🌐 IP 所在国家：%s", info.Country)
	case "zh-TW":
		if ipStr != "" {
			return fmt.Sprintf("🌐 IP 所在國家/地區：%s (%s)", info.Country, ipStr)
		}
		return fmt.Sprintf("🌐 IP 所在國家/地區：%s", info.Country)
	case "ja":
		if ipStr != "" {
			return fmt.Sprintf("🌐 IP の国：%s (%s)", info.Country, ipStr)
		}
		return fmt.Sprintf("🌐 IP の国：%s", info.Country)
	default:
		if ipStr != "" {
			return fmt.Sprintf("🌐 IP Country: %s (%s)", info.Country, ipStr)
		}
		return fmt.Sprintf("🌐 IP Country: %s", info.Country)
	}
}

const (
	defaultIPEndpoint  = "https://ipwho.is/"
	maxIPResponseBytes = 64 * 1024 // 64 KiB 响应体硬上限，防超大/恶意响应内存放大
)

// backoffDuration 按 5m → 15m → 60m 返回网络失败后的指数退避等待时长，防止离线重试风暴。
func backoffDuration(failCount int) time.Duration {
	switch {
	case failCount <= 1:
		return 5 * time.Minute
	case failCount == 2:
		return 15 * time.Minute
	default:
		return 60 * time.Minute
	}
}

// blockHTTPSDowngrade 禁止重定向从 HTTPS 降级为明文 HTTP，并限制最大重定向次数。
func blockHTTPSDowngrade(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return fmt.Errorf("stopped after 5 redirects")
	}
	if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("blocked insecure redirect from https to %s", req.URL.Scheme)
	}
	return nil
}

// localizeCountryName 按 ISO 3166-1 alpha-2 国家码将英文国家名本地化为简体中文、繁体中文或日文；未命中时保留上游原值。
func localizeCountryName(code, fallback, lang string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" || (lang != "zh" && lang != "zh-TW" && lang != "ja") {
		return fallback
	}
	zhMap := map[string]string{
		"CN": "中国", "US": "美国", "JP": "日本", "GB": "英国", "SG": "新加坡",
		"HK": "中国香港", "TW": "中国台湾", "MO": "中国澳门", "KR": "韩国", "DE": "德国",
		"FR": "法国", "CA": "加拿大", "AU": "澳大利亚", "NZ": "新西兰", "RU": "俄罗斯",
		"IN": "印度", "BR": "巴西", "NL": "荷兰", "CH": "瑞士", "SE": "瑞典",
		"IT": "意大利", "ES": "西班牙", "MY": "马来西亚", "TH": "泰国", "VN": "越南",
		"ID": "印度尼西亚", "PH": "菲律宾", "AE": "阿联酋", "IE": "爱尔兰",
	}
	zhtwMap := map[string]string{
		"CN": "中國", "US": "美國", "JP": "日本", "GB": "英國", "SG": "新加坡",
		"HK": "香港", "TW": "台灣", "MO": "澳門", "KR": "韓國", "DE": "德國",
		"FR": "法國", "CA": "加拿大", "AU": "澳洲", "NZ": "紐西蘭", "RU": "俄羅斯",
		"IN": "印度", "BR": "巴西", "NL": "荷蘭", "CH": "瑞士", "SE": "瑞典",
		"IT": "義大利", "ES": "西班牙", "MY": "馬來西亞", "TH": "泰國", "VN": "越南",
		"ID": "印尼", "PH": "菲律賓", "AE": "阿聯酋", "IE": "愛爾蘭",
	}
	jaMap := map[string]string{
		"CN": "中国", "US": "アメリカ", "JP": "日本", "GB": "イギリス", "SG": "シンガポール",
		"HK": "香港", "TW": "台湾", "MO": "マカオ", "KR": "韓国", "DE": "ドイツ",
		"FR": "フランス", "CA": "カナダ", "AU": "オーストラリア", "NZ": "ニュージーランド", "RU": "ロシア",
		"IN": "インド", "BR": "ブラジル", "NL": "オランダ", "CH": "スイス", "SE": "スウェーデン",
		"IT": "イタリア", "ES": "スペイン", "MY": "マレーシア", "TH": "タイ", "VN": "ベトナム",
		"ID": "インドネシア", "PH": "フィリピン", "AE": "アラブ首長国連邦", "IE": "アイルランド",
	}
	if lang == "zh" {
		if v, ok := zhMap[code]; ok {
			return v
		}
	} else if lang == "zh-TW" {
		if v, ok := zhtwMap[code]; ok {
			return v
		}
	} else if lang == "ja" {
		if v, ok := jaMap[code]; ok {
			return v
		}
	}
	return fallback
}

// Service 管理公网 IP 定位的后台异步拉取、内存缓存与失败指数退避。
type Service struct {
	mu          sync.RWMutex
	cached      Info
	cachedLang  string
	inFlight    bool
	failCount   int
	nextRetryAt time.Time
	endpointURL string
	httpClient  *http.Client
	fetchFunc   func(lang string) (Info, error) // 用于单元测试注入 mock
}

// NewService 创建 IP 定位服务实例。
func NewService() *Service {
	return &Service{
		endpointURL: defaultIPEndpoint,
		httpClient: &http.Client{
			Timeout:       4 * time.Second,
			CheckRedirect: blockHTTPSDowngrade,
		},
	}
}

// Info 返回当前已缓存的 IP 信息快照。
func (s *Service) Info() Info {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cached
}

// SetMockFetcher 用于测试环境注入模拟数据。
func (s *Service) SetMockFetcher(fn func(lang string) (Info, error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fetchFunc = fn
	s.failCount = 0
	s.nextRetryAt = time.Time{}
}

// SetCached 用于直接设置或预加载已解析的 IP 定位信息（供测试与特定离线预设使用）。
func (s *Service) SetCached(info Info, lang string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	info.IsSuccess = true
	info.UpdatedAt = time.Now()
	s.cached = info
	s.cachedLang = lang
	s.failCount = 0
	s.nextRetryAt = time.Time{}
}

// EnsureFresh 获取当前缓存的 IP 定位信息；若未获取过或缓存超过 6 小时且未处于失败退避期，后台异步触发一次刷新。
func (s *Service) EnsureFresh(lang string, onUpdate func()) Info {
	now := time.Now()
	s.mu.RLock()
	info := s.cached
	langChanged := s.cachedLang != "" && s.cachedLang != lang
	inBackoff := !s.nextRetryAt.IsZero() && now.Before(s.nextRetryAt)
	needsFetch := (!info.IsSuccess || langChanged || now.Sub(info.UpdatedAt) > 6*time.Hour) && !inBackoff
	s.mu.RUnlock()

	if needsFetch {
		s.TriggerFetchAsync(lang, onUpdate)
	}
	return info
}

// TriggerFetchAsync 后台异步拉取 IP 定位信息（遵循并发去重与失败指数退避）。
func (s *Service) TriggerFetchAsync(lang string, onComplete func()) {
	now := time.Now()
	s.mu.Lock()
	if s.inFlight || (!s.nextRetryAt.IsZero() && now.Before(s.nextRetryAt)) {
		s.mu.Unlock()
		return
	}
	s.inFlight = true
	fetcher := s.fetchFunc
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.inFlight = false
			s.mu.Unlock()
		}()

		var info Info
		var err error
		if fetcher != nil {
			info, err = fetcher(lang)
		} else {
			info, err = s.doFetch(lang)
		}

		if err == nil && info.Country != "" {
			info.Country = localizeCountryName(info.CountryCode, info.Country, lang)
			info.IsSuccess = true
			info.UpdatedAt = time.Now()
			s.mu.Lock()
			s.cached = info
			s.cachedLang = lang
			s.failCount = 0
			s.nextRetryAt = time.Time{}
			s.mu.Unlock()

			if onComplete != nil {
				onComplete()
			}
			return
		}

		// 网络失败或上游异常：记录指数退避（5m → 15m → 60m），避免离线环境下每帧重试风暴
		s.mu.Lock()
		s.failCount++
		s.nextRetryAt = time.Now().Add(backoffDuration(s.failCount))
		s.mu.Unlock()
	}()
}

func (s *Service) doFetch(lang string) (Info, error) {
	s.mu.RLock()
	endpoint := s.endpointURL
	client := s.httpClient
	s.mu.RUnlock()
	if endpoint == "" {
		endpoint = defaultIPEndpoint
	}

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Info{}, err
	}
	req.Header.Set("User-Agent", "XiaoruIntegratedClockDesktop/1.0 (+https://github.com/vicky-clair/world_Clock_Pro_Desktop_Time_Alarms-Focus_Timer)")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return Info{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("ip geo status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxIPResponseBytes+1))
	if err != nil {
		return Info{}, err
	}
	if len(body) > maxIPResponseBytes {
		return Info{}, fmt.Errorf("ip geo response exceeded %d bytes", maxIPResponseBytes)
	}

	var raw struct {
		Success     *bool   `json:"success"`
		IP          string  `json:"ip"`
		Country     string  `json:"country"`
		CountryCode string  `json:"country_code"`
		Region      string  `json:"region"`
		City        string  `json:"city"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Timezone    struct {
			ID string `json:"id"`
		} `json:"timezone"`
		Connection struct {
			ISP string `json:"isp"`
		} `json:"connection"`
	}

	if err := json.Unmarshal(body, &raw); err != nil {
		return Info{}, err
	}
	if raw.Success != nil && !*raw.Success {
		return Info{}, fmt.Errorf("ip geo service reported failure")
	}
	if strings.TrimSpace(raw.Country) == "" {
		return Info{}, fmt.Errorf("ip geo response missing country")
	}

	return Info{
		IP:          raw.IP,
		Country:     localizeCountryName(raw.CountryCode, raw.Country, lang),
		CountryCode: raw.CountryCode,
		RegionName:  raw.Region,
		City:        raw.City,
		Latitude:    raw.Latitude,
		Longitude:   raw.Longitude,
		Timezone:    raw.Timezone.ID,
		ISP:         raw.Connection.ISP,
	}, nil
}
