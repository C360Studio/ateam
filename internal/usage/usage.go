// Package usage reads each host's subscription usage from sources the user's own CLI exposes locally, with the time
// of each reading, and reports "unknown" wherever no trustworthy reading exists (never 0, HAAG R4).
package usage

import (
	"context"
	"sync"
	"time"
)

// Status values for Host.Status.
const (
	StatusOK      = "ok"
	StatusUnknown = "unknown"
)

// cacheTTL is how long one reading of every source is reused (design D1): a board polling every few seconds starts
// at most one agy process and one Codex scan a minute.
const cacheTTL = 60 * time.Second

// Window is one usage window as its host reported it. Pointer fields keep a real 0 distinct from absence. A
// Disabled window is one its host says does not currently apply; it carries no figure and no reset time.
type Window struct {
	Group             string     `json:"group,omitempty"`
	Window            string     `json:"window,omitempty"`
	WindowMinutes     *int64     `json:"window_minutes,omitempty"`
	RemainingFraction *float64   `json:"remaining_fraction,omitempty"`
	UsedPercent       *float64   `json:"used_percent,omitempty"`
	ResetsAt          *time.Time `json:"resets_at,omitempty"`
	Disabled          bool       `json:"disabled,omitempty"`
}

// Host is one host's reading: ok with its windows and reading time, or unknown with a reason and no figure.
type Host struct {
	Host      string     `json:"host"`
	Status    string     `json:"status"`
	Reason    string     `json:"reason,omitempty"`
	Source    string     `json:"source"`
	Stability string     `json:"stability,omitempty"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	PlanType  string     `json:"plan_type,omitempty"`
	Windows   []Window   `json:"windows,omitempty"`
}

// Report lists every host in a fixed order: claude, codex, antigravity, gemini.
type Report struct {
	Hosts []Host `json:"hosts"`
}

// Reader reads all sources on demand and keeps the result for cacheTTL. The zero value is not usable; use NewReader.
type Reader struct {
	now        func() time.Time
	agyTimeout time.Duration
	read       func(ctx context.Context) Report // tests replace it to count reads

	mu       sync.Mutex // held for a whole read, so concurrent requests share one run
	cached   Report
	cachedAt time.Time
	have     bool

	// Per-run tokens (#745) keep their own lock, so a token read never waits on agy.
	tokMu     sync.Mutex
	tokCached TokenReport
	tokKey    string
	tokAt     time.Time
	tokHave   bool

	// The memos are shared by the usage and token reads, so Codex logs are scanned once for both (#745 D2).
	claudeMemo fileMemo[claudeFile]
	codexMemo  fileMemo[codexFile]
}

// NewReader returns a Reader using the real clock, agy on PATH and Codex logs under $CODEX_HOME or ~/.codex.
func NewReader() *Reader {
	r := &Reader{now: time.Now, agyTimeout: 10 * time.Second}
	r.read = r.readAll
	return r
}

// Read returns the cached report when it is younger than cacheTTL, else reads every source again.
func (r *Reader) Read(ctx context.Context) Report {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.have && r.now().Sub(r.cachedAt) < cacheTTL {
		return r.cached
	}
	// The reading is shared by every later request for a minute, so one client going away must not cut it short
	// and cache a spurious failure for everyone else.
	rep := r.read(context.WithoutCancel(ctx))
	r.cached, r.cachedAt, r.have = rep, r.now(), true
	return rep
}

func (r *Reader) readAll(ctx context.Context) Report {
	return Report{Hosts: []Host{
		readClaude(r.now()),
		readCodexWith(r.scanCodex),
		r.readAntigravity(ctx),
		{Host: "gemini", Status: StatusUnknown, Source: "Gemini CLI", Reason: "Gemini CLI exposes no readable usage"},
	}}
}

// encodable reports whether t can be written into the report. time.Parse and time.Unix accept times that
// time.Time.MarshalJSON refuses (year 10000 and later, a +24:00 zone); one such source time would otherwise fail the
// whole response's encoding, so every parsed source time is checked before a host is reported ok (review R1).
func encodable(t time.Time) error {
	_, err := t.MarshalJSON()
	return err
}

func unknown(host, source, stability, reason string) Host {
	return Host{Host: host, Status: StatusUnknown, Source: source, Stability: stability, Reason: reason}
}
