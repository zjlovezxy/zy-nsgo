package player

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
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

// StateSnapshot is a read-only view of playback state, safe to hand to the UI layer.
type StateSnapshot struct {
	Source       string
	Paused       bool
	Muted        bool
	Volume       float32
	Rate         float32
	Position     time.Duration
	Duration     time.Duration
	Buffering    bool
	Error        string
	SkipIntroSec int
	SkipOutroSec int
	Ready        bool
	HasPlayer    bool
}

// Controller manages a mygo *ui.VideoPlayer: playback state, resume-seeking,
// intro/outro skipping, auto-advance, and progress persistence.
//
// It is safe for concurrent use: the UI thread calls SyncFrame/Player/Snapshot
// every frame while worker goroutines may call Play/Stop and the setters.
// The underlying *ui.VideoPlayer is created through an injectable opener so
// tests can run without a media framework.
type Controller struct {
	mu     sync.Mutex
	playMu sync.Mutex // serializes Play calls so only one player is open at a time

	opener func(rawURL string) (*ui.VideoPlayer, error)
	player *ui.VideoPlayer

	source       string
	paused       bool
	muted        bool
	volume       float32
	rate         float32
	position     time.Duration
	duration     time.Duration
	buffering    bool
	errMsg       string
	skipIntroSec int
	skipOutroSec int

	store        *store.Store
	proxy        *proxy.Server
	current      PlayRequest
	pendingSeek  time.Duration
	seekApplied  bool
	lastSaved    time.Time
	outroSkipped bool
	endedHandled bool
	OnEpisodeEnd func()
	Invalidate   func() // optional redraw trigger, called after state changes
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

// NewController constructs a playback controller bound to the store and an
// optional local proxy server. opener opens the resolved play URL into a
// *ui.VideoPlayer; pass nil to use video.OpenURL (the system media framework).
func NewController(st *store.Store, px *proxy.Server, opener func(string) (*ui.VideoPlayer, error)) *Controller {
	if opener == nil {
		opener = video.OpenURL
	}
	vol := float32(1.0)
	muted := false
	skipIntro := 0
	skipOutro := 0
	if st != nil {
		if rawVol, err := st.GetSetting(settingPlayerVolume); err == nil {
			vol = parseSavedVolume(rawVol)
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
		opener:       opener,
		volume:       vol,
		muted:        muted,
		rate:         1.0,
		skipIntroSec: skipIntro,
		skipOutroSec: skipOutro,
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

// Play loads a new episode URL, restores any saved resume position, and starts playback.
// It returns an error when the media framework refuses to open the source.
func (c *Controller) Play(req PlayRequest) error {
	c.playMu.Lock()
	defer c.playMu.Unlock()

	c.mu.Lock()
	if c.player != nil {
		c.player.Close()
		c.player = nil
	}
	c.current = req
	c.pendingSeek = 0
	c.seekApplied = false
	c.outroSkipped = false
	c.endedHandled = false
	c.lastSaved = time.Time{}
	c.errMsg = ""
	c.position = 0
	c.duration = 0
	c.buffering = false

	if c.store != nil && req.SiteKey != "" && req.VodID != "" {
		if rec, err := c.store.GetProgress(req.SiteKey, req.VodID); err == nil {
			c.pendingSeek = computeResumePosition(rec, req.URL)
		}
	}
	if c.pendingSeek == 0 && c.skipIntroSec > 0 {
		c.pendingSeek = time.Duration(c.skipIntroSec) * time.Second
	}
	target := ResolvePlayURL(req, c.proxy)
	opener := c.opener
	c.mu.Unlock()

	p, err := opener(target)
	if err != nil {
		c.mu.Lock()
		c.source = target
		c.paused = true
		c.errMsg = "打开播放源失败: " + err.Error()
		c.mu.Unlock()
		c.invalidate()
		return err
	}

	c.mu.Lock()
	c.player = p
	c.source = target
	c.paused = false
	c.applyStateLocked(p)
	c.mu.Unlock()
	c.invalidate()
	return nil
}

// applyStateLocked pushes the controller's volume/mute/rate/pause state onto
// a freshly opened player. Caller must hold c.mu.
func (c *Controller) applyStateLocked(p *ui.VideoPlayer) {
	p.SetVolume(float64(c.volume))
	p.SetMuted(c.muted)
	if c.rate > 0 {
		p.SetRate(float64(c.rate))
	}
	if c.paused {
		p.Pause()
	}
}

// SetSkipIntro updates and persists the intro skip duration in seconds.
func (c *Controller) SetSkipIntro(sec int) {
	if sec < 0 {
		sec = 0
	}
	c.mu.Lock()
	c.skipIntroSec = sec
	c.mu.Unlock()
	if c.store != nil {
		_ = c.store.SetSetting(settingSkipIntroSec, strconv.Itoa(sec))
	}
	c.invalidate()
}

// SetSkipOutro updates and persists the outro skip duration in seconds.
func (c *Controller) SetSkipOutro(sec int) {
	if sec < 0 {
		sec = 0
	}
	c.mu.Lock()
	c.skipOutroSec = sec
	c.mu.Unlock()
	if c.store != nil {
		_ = c.store.SetSetting(settingSkipOutroSec, strconv.Itoa(sec))
	}
	c.invalidate()
}

// TogglePause toggles playback pause state.
func (c *Controller) TogglePause() {
	c.mu.Lock()
	c.paused = !c.paused
	paused := c.paused
	p := c.player
	c.mu.Unlock()
	if p != nil {
		if paused {
			p.Pause()
		} else {
			p.Play()
		}
	}
	c.invalidate()
}

// SetPaused explicitly sets playback pause state.
func (c *Controller) SetPaused(paused bool) {
	c.mu.Lock()
	c.paused = paused
	p := c.player
	c.mu.Unlock()
	if p != nil {
		if paused {
			p.Pause()
		} else {
			p.Play()
		}
	}
	c.invalidate()
}

// SetRate updates playback speed (e.g. 1.0, 1.5, 2.0).
func (c *Controller) SetRate(rate float32) {
	if rate <= 0 {
		rate = 1.0
	}
	c.mu.Lock()
	c.rate = rate
	p := c.player
	c.mu.Unlock()
	if p != nil {
		p.SetRate(float64(rate))
	}
	c.invalidate()
}

// SetVolume updates playback volume (0..1) and persists it across videos and sessions.
// A non-positive volume is represented via Muted=true because some backends
// treat Volume=0 as full volume.
func (c *Controller) SetVolume(vol float32) {
	if vol <= 0 {
		c.SetMuted(true)
		return
	}
	if vol > 1.0 {
		vol = 1.0
	}
	if vol < 0.01 {
		vol = 0.01
	}
	c.mu.Lock()
	c.volume = vol
	c.muted = false
	p := c.player
	c.mu.Unlock()
	if p != nil {
		p.SetVolume(float64(vol))
		p.SetMuted(false)
	}
	if c.store != nil {
		_ = c.store.SetSetting(settingPlayerVolume, fmt.Sprintf("%.2f", vol))
		_ = c.store.SetSetting(settingPlayerMuted, "false")
	}
	c.invalidate()
}

// SetMuted sets audio mute state and persists it.
func (c *Controller) SetMuted(m bool) {
	c.mu.Lock()
	c.muted = m
	p := c.player
	c.mu.Unlock()
	if p != nil {
		p.SetMuted(m)
	}
	if c.store != nil {
		val := "false"
		if m {
			val = "true"
		}
		_ = c.store.SetSetting(settingPlayerMuted, val)
	}
	c.invalidate()
}

// ToggleMute toggles audio mute state and persists it.
func (c *Controller) ToggleMute() {
	c.mu.Lock()
	c.muted = !c.muted
	m := c.muted
	p := c.player
	c.mu.Unlock()
	if p != nil {
		p.SetMuted(m)
	}
	if c.store != nil {
		val := "false"
		if m {
			val = "true"
		}
		_ = c.store.SetSetting(settingPlayerMuted, val)
	}
	c.invalidate()
}

// AdjustVolume changes volume by delta (e.g. +0.1 / -0.1) and persists it.
func (c *Controller) AdjustVolume(delta float32) {
	c.mu.Lock()
	cur := c.volume
	if c.muted {
		cur = 0
	}
	c.mu.Unlock()
	c.SetVolume(cur + delta)
}

// Seek jumps the underlying player to position.
func (c *Controller) Seek(position time.Duration) {
	if position < 0 {
		position = 0
	}
	c.mu.Lock()
	c.position = position
	p := c.player
	c.mu.Unlock()
	if p != nil {
		p.Seek(position)
	}
	c.invalidate()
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

// SeekRelative jumps relative to the current playback position (e.g. +10s / -10s).
func (c *Controller) SeekRelative(delta time.Duration) {
	c.mu.Lock()
	cur, dur := c.position, c.duration
	c.mu.Unlock()
	c.Seek(clampSeekTarget(cur, dur, delta))
}

// SetError records a playback-related error message (e.g. a failed detail
// load) for the UI to display, and requests a redraw.
func (c *Controller) SetError(msg string) {
	c.mu.Lock()
	c.errMsg = msg
	c.mu.Unlock()
	c.invalidate()
}

// SyncFrame is called by the UI every rendered frame. It pulls Position,
// Duration, Buffering, Ready, Ended and Err from the underlying player,
// applies pending resume/intro seeks once ready, triggers outro skip and
// episode-end callbacks, and persists progress at most every 5 seconds.
func (c *Controller) SyncFrame() {
	c.mu.Lock()
	p := c.player
	c.mu.Unlock()
	if p == nil {
		return
	}

	pos := p.Position()
	dur := p.Duration()
	buf := p.Buffering()
	ready := p.Ready()
	ended := p.Ended()
	perr := p.Err()

	c.mu.Lock()
	c.position = pos
	if dur > 0 {
		c.duration = dur
	}
	c.buffering = buf
	if perr != nil {
		c.errMsg = perr.Error()
	}

	// Apply the resume/intro seek once the player is ready.
	if !c.seekApplied && c.pendingSeek > 0 && ready && dur > 0 {
		seekTo := c.pendingSeek
		c.pendingSeek = 0
		c.seekApplied = true
		c.position = seekTo
		p.Seek(seekTo)
	}

	// Episode ended (player reports Ended).
	if perr == nil && !c.endedHandled && ended && dur > 0 {
		c.endedHandled = true
		c.persistProgressLocked(dur, dur)
		cb := c.OnEpisodeEnd
		c.mu.Unlock()
		if cb != nil {
			cb()
		}
		return
	}

	// Outro skip: enter the last SkipOutroSec seconds of the episode.
	if perr == nil && dur > 0 && pos > 0 && !c.outroSkipped && c.skipOutroSec > 0 {
		outroDur := time.Duration(c.skipOutroSec) * time.Second
		if dur > outroDur+5*time.Second && dur-pos <= outroDur {
			c.outroSkipped = true
			c.persistProgressLocked(dur, dur)
			cb := c.OnEpisodeEnd
			c.mu.Unlock()
			if cb != nil {
				cb()
			}
			return
		}
	}

	if time.Since(c.lastSaved) >= 5*time.Second {
		c.persistProgressLocked(pos, dur)
	}
	c.mu.Unlock()
}

// Snapshot returns a read-only copy of the playback state for UI rendering.
func (c *Controller) Snapshot() StateSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return StateSnapshot{
		Source:       c.source,
		Paused:       c.paused,
		Muted:        c.muted,
		Volume:       c.volume,
		Rate:         c.rate,
		Position:     c.position,
		Duration:     c.duration,
		Buffering:    c.buffering,
		Error:        c.errMsg,
		SkipIntroSec: c.skipIntroSec,
		SkipOutroSec: c.skipOutroSec,
		Ready:        c.player != nil && c.player.Ready(),
		HasPlayer:    c.player != nil,
	}
}

// Player returns the underlying *ui.VideoPlayer for ui.Video(c, p) rendering,
// or nil when no source is open.
func (c *Controller) Player() *ui.VideoPlayer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.player
}

// Stop pauses playback and persists the current progress, keeping the player
// resource alive (used when leaving the detail view temporarily).
func (c *Controller) Stop() {
	c.mu.Lock()
	p := c.player
	c.paused = true
	c.persistProgressLocked(c.position, c.duration)
	c.mu.Unlock()
	if p != nil {
		p.Pause()
	}
	c.invalidate()
}

// Close stops playback, releases the player resource, and clears the state.
func (c *Controller) Close() {
	c.playMu.Lock()
	defer c.playMu.Unlock()
	c.mu.Lock()
	p := c.player
	c.player = nil
	if p != nil {
		c.persistProgressLocked(c.position, c.duration)
	}
	c.source = ""
	c.paused = true
	c.position = 0
	c.duration = 0
	c.buffering = false
	c.errMsg = ""
	c.pendingSeek = 0
	c.seekApplied = false
	c.current = PlayRequest{}
	c.mu.Unlock()
	if p != nil {
		p.Close()
	}
	c.invalidate()
}

func (c *Controller) persistProgressLocked(pos, dur time.Duration) {
	if c.store == nil || c.current.SiteKey == "" || c.current.VodID == "" {
		return
	}
	if pos.Milliseconds() <= 0 {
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
		UpdatedAt:   time.Now().UnixMilli(),
	})
}

func (c *Controller) invalidate() {
	if c.Invalidate != nil {
		c.Invalidate()
	}
}
