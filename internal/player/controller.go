package player

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"

	"zy-nsgo/internal/proxy"
	"zy-nsgo/internal/store"
)

// PlayRequest describes an episode playback request.
type PlayRequest struct {
	SiteKey     string
	VodID       string
	VodName     string
	VodPic      string
	PlaySource  string
	EpisodeName string
	URL         string
	Headers     map[string]string
	UseProxy    bool
}

// Controller manages MyGo's native ui.VideoPlayer (AVFoundation / Media Foundation / GStreamer),
// resume-seeking, skip intro/outro, and playback progress persistence.
type Controller struct {
	Player       *ui.Signal[*ui.VideoPlayer]
	Error        *ui.Signal[string]
	Volume       *ui.Signal[float64]
	Muted        *ui.Signal[bool]
	Rate         *ui.Signal[float64]
	SkipIntroSec *ui.Signal[int]
	SkipOutroSec *ui.Signal[int]

	store        *store.Store
	proxy        *proxy.Server
	current      PlayRequest
	pendingSeek  time.Duration
	lastSaved    time.Time
	outroSkipped bool
	endedFired   bool
	OnEpisodeEnd func()
}

const (
	settingPlayerVolume = "player_volume"
	settingPlayerMuted  = "player_muted"
	settingSkipIntroSec = "skip_intro_sec"
	settingSkipOutroSec = "skip_outro_sec"
)

func parseSavedVolume(raw string) float32 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 1.0
	}
	v, err := strconv.ParseFloat(raw, 32)
	if err != nil || v <= 0 {
		return 1.0
	}
	if v > 1.0 {
		return 1.0
	}
	if v < 0.01 {
		return 0.01
	}
	return float32(v)
}

func parseNonNegativeInt(raw string) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 0 {
		return 0
	}
	return v
}

// NewController constructs a reactive playback controller backed by MyGo's native ui/video engine.
func NewController(st *store.Store, px *proxy.Server) *Controller {
	vol := 1.0
	muted := false
	skipIntro := 0
	skipOutro := 0
	if st != nil {
		if rawVol, err := st.GetSetting(settingPlayerVolume); err == nil {
			vol = float64(parseSavedVolume(rawVol))
		}
		if rawMuted, err := st.GetSetting(settingPlayerMuted); err == nil && rawMuted == "true" {
			muted = true
		}
		if rawIntro, err := st.GetSetting(settingSkipIntroSec); err == nil {
			skipIntro = parseNonNegativeInt(rawIntro)
		}
		if rawOutro, err := st.GetSetting(settingSkipOutroSec); err == nil {
			skipOutro = parseNonNegativeInt(rawOutro)
		}
	}
	return &Controller{
		Player:       ui.NewSignalFunc[*ui.VideoPlayer](nil, func(a, b *ui.VideoPlayer) bool { return a == b }),
		Error:        ui.NewSignal(""),
		Volume:       ui.NewSignal(vol),
		Muted:        ui.NewSignal(muted),
		Rate:         ui.NewSignal(1.0),
		SkipIntroSec: ui.NewSignal(skipIntro),
		SkipOutroSec: ui.NewSignal(skipOutro),
		store:        st,
		proxy:        px,
	}
}

// ResolvePlayURL returns either a direct URL or a local proxy URL when UseProxy is enabled
// for HLS playlists or streams requiring custom request headers.
func ResolvePlayURL(req PlayRequest, px *proxy.Server) string {
	raw := strings.TrimSpace(req.URL)
	if raw == "" || !req.UseProxy || px == nil || px.BaseURL() == "" {
		return raw
	}
	if len(req.Headers) > 0 || isHLSURL(raw) {
		return px.WrapURL(raw, req.Headers)
	}
	return raw
}

func isHLSURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return strings.Contains(strings.ToLower(raw), ".m3u8")
	}
	return strings.HasSuffix(strings.ToLower(u.Path), ".m3u8")
}

// computeResumePosition returns the saved resume position if meaningful (>3s and >5s before end).
func computeResumePosition(rec *store.HistoryRecord, episodeURL string) time.Duration {
	if rec == nil || rec.PositionMS <= 3000 {
		return 0
	}
	if rec.EpisodeURL != "" && episodeURL != "" && rec.EpisodeURL != episodeURL {
		return 0
	}
	if rec.DurationMS > 0 && rec.DurationMS-rec.PositionMS <= 5000 {
		return 0
	}
	return time.Duration(rec.PositionMS) * time.Millisecond
}

func clampSeekTarget(cur, dur, delta time.Duration) time.Duration {
	target := cur + delta
	if target < 0 {
		return 0
	}
	if dur > 0 && target > dur {
		return dur
	}
	return target
}

// Play opens a new native ui.VideoPlayer for req, closing any previous player.
func (c *Controller) Play(req PlayRequest) {
	c.Stop()
	c.current = req
	c.pendingSeek = 0
	c.outroSkipped = false
	c.endedFired = false
	c.lastSaved = time.Time{}
	c.Error.Set("")

	if c.store != nil && req.SiteKey != "" && req.VodID != "" {
		if rec, err := c.store.GetProgress(req.SiteKey, req.VodID); err == nil {
			c.pendingSeek = computeResumePosition(rec, req.URL)
		}
	}
	if c.pendingSeek == 0 {
		if intro := c.SkipIntroSec.Get(); intro > 0 {
			c.pendingSeek = time.Duration(intro) * time.Second
		}
	}

	resolved := ResolvePlayURL(req, c.proxy)
	if resolved == "" {
		c.Error.Set("播放地址为空")
		return
	}
	vp, err := video.OpenURL(resolved)
	if err != nil {
		c.Error.Set("打开视频失败: " + err.Error())
		return
	}
	vp.SetVolume(c.Volume.Get())
	vp.SetMuted(c.Muted.Get())
	vp.SetRate(c.Rate.Get())
	c.Player.Set(vp)
}

// Stop persists progress and closes the active native VideoPlayer.
func (c *Controller) Stop() {
	if vp := c.Player.Get(); vp != nil {
		c.persistProgress(vp.Position(), vp.Duration())
		vp.Close()
		c.Player.Set(nil)
	}
}

// Tick should be called periodically on the main thread (e.g. every 500ms) while playing
// to handle pending resume/intro seeks, progress persistence, error reporting, and outro/end auto-next.
func (c *Controller) Tick() {
	vp := c.Player.Get()
	if vp == nil {
		return
	}
	if err := vp.Err(); err != nil && c.Error.Get() == "" {
		c.Error.Set(err.Error())
	}
	if c.pendingSeek > 0 && vp.Ready() {
		seekTo := c.pendingSeek
		c.pendingSeek = 0
		vp.Seek(seekTo)
		return
	}
	pos := vp.Position()
	dur := vp.Duration()
	if time.Since(c.lastSaved) >= 5*time.Second && pos > 0 {
		c.persistProgress(pos, dur)
	}
	if !c.outroSkipped && dur > 0 && pos > 0 {
		if outro := c.SkipOutroSec.Get(); outro > 0 {
			outroDur := time.Duration(outro) * time.Second
			if dur > outroDur+5*time.Second && dur-pos <= outroDur {
				c.outroSkipped = true
				c.persistProgress(dur, dur)
				if c.OnEpisodeEnd != nil {
					c.OnEpisodeEnd()
				}
				return
			}
		}
	}
	if vp.Ended() && !c.endedFired {
		c.endedFired = true
		c.persistProgress(dur, dur)
		if c.OnEpisodeEnd != nil {
			c.OnEpisodeEnd()
		}
	}
}

func (c *Controller) TogglePause() {
	vp := c.Player.Get()
	if vp == nil {
		return
	}
	if vp.Playing() {
		vp.Pause()
		c.persistProgress(vp.Position(), vp.Duration())
	} else {
		vp.Play()
	}
}

func (c *Controller) Pause() {
	if vp := c.Player.Get(); vp != nil && vp.Playing() {
		vp.Pause()
		c.persistProgress(vp.Position(), vp.Duration())
	}
}

func (c *Controller) SetRate(rate float64) {
	if rate <= 0 {
		rate = 1.0
	}
	c.Rate.Set(rate)
	if vp := c.Player.Get(); vp != nil {
		vp.SetRate(rate)
	}
}

func (c *Controller) SetVolume(vol float64) {
	if vol <= 0 {
		c.Muted.Set(true)
		if vp := c.Player.Get(); vp != nil {
			vp.SetMuted(true)
		}
		if c.store != nil {
			_ = c.store.SetSetting(settingPlayerMuted, "true")
		}
		return
	}
	if vol > 1.0 {
		vol = 1.0
	}
	c.Volume.Set(vol)
	c.Muted.Set(false)
	if vp := c.Player.Get(); vp != nil {
		vp.SetVolume(vol)
		vp.SetMuted(false)
	}
	if c.store != nil {
		_ = c.store.SetSetting(settingPlayerVolume, fmt.Sprintf("%.2f", vol))
		_ = c.store.SetSetting(settingPlayerMuted, "false")
	}
}

func (c *Controller) ToggleMute() {
	next := !c.Muted.Get()
	c.Muted.Set(next)
	if vp := c.Player.Get(); vp != nil {
		vp.SetMuted(next)
	}
	if c.store != nil {
		val := "false"
		if next {
			val = "true"
		}
		_ = c.store.SetSetting(settingPlayerMuted, val)
	}
}

func (c *Controller) AdjustVolume(delta float64) {
	cur := c.Volume.Get()
	if c.Muted.Get() {
		cur = 0
	}
	c.SetVolume(cur + delta)
}

func (c *Controller) Seek(position time.Duration) {
	if position < 0 {
		position = 0
	}
	if vp := c.Player.Get(); vp != nil {
		vp.Seek(position)
	}
}

func (c *Controller) SeekBy(delta time.Duration) {
	vp := c.Player.Get()
	if vp == nil {
		return
	}
	target := clampSeekTarget(vp.Position(), vp.Duration(), delta)
	vp.Seek(target)
}

func (c *Controller) SetSkipIntro(sec int) {
	if sec < 0 {
		sec = 0
	}
	c.SkipIntroSec.Set(sec)
	if c.store != nil {
		_ = c.store.SetSetting(settingSkipIntroSec, strconv.Itoa(sec))
	}
}

func (c *Controller) SetSkipOutro(sec int) {
	if sec < 0 {
		sec = 0
	}
	c.SkipOutroSec.Set(sec)
	if c.store != nil {
		_ = c.store.SetSetting(settingSkipOutroSec, strconv.Itoa(sec))
	}
}

func (c *Controller) persistProgress(pos, dur time.Duration) {
	if c.store == nil || c.current.SiteKey == "" || c.current.VodID == "" {
		return
	}
	c.lastSaved = time.Now()
	_ = c.store.SaveProgress(store.HistoryRecord{
		SiteKey:     c.current.SiteKey,
		VodID:       c.current.VodID,
		VodName:     c.current.VodName,
		VodPic:      c.current.VodPic,
		PlaySource:  c.current.PlaySource,
		EpisodeName: c.current.EpisodeName,
		EpisodeURL:  c.current.URL,
		PositionMS:  pos.Milliseconds(),
		DurationMS:  dur.Milliseconds(),
		UpdatedAt:   time.Now().Unix(),
	})
}
