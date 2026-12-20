package usage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"time"
)

const (
	agySource    = "agy usage --json"
	agyStability = "documented"
)

func (r *Reader) readAntigravity(ctx context.Context) Host {
	ctx, cancel := context.WithTimeout(ctx, r.agyTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "agy", "usage", "--json")
	// A child that inherits stdout would keep Output waiting after agy is killed; stop waiting a second later.
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	readAt := r.now().UTC()
	if ctx.Err() != nil {
		return unknown("antigravity", agySource, agyStability, fmt.Sprintf("agy usage did not finish within %s", r.agyTimeout))
	}
	if err != nil {
		return unknown("antigravity", agySource, agyStability, "agy usage failed: "+err.Error())
	}
	windows, err := parseAntigravity(out)
	if err != nil {
		return unknown("antigravity", agySource, agyStability, "unparseable agy usage output: "+err.Error())
	}
	return Host{Host: "antigravity", Status: StatusOK, Source: agySource, Stability: agyStability, ReadAt: &readAt, Windows: windows}
}

// agyGemini names the only group read; agy also reports other providers' models, which ateam leaves out (#825).
const agyGemini = "Gemini Models"

// agyOutput keeps groups and buckets raw: another group's buckets are never decoded, so a fault there cannot hide the
// Gemini figures, and a repeated key replaces the earlier value instead of being decoded over it.
type agyOutput struct {
	Command *struct {
		Data *struct {
			Groups []json.RawMessage `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

type agyGroup struct {
	Name    *string         `json:"name"`
	Buckets json.RawMessage `json:"buckets"`
}

type agyBucket struct {
	Window            *string          `json:"window"`
	RemainingFraction *float64         `json:"remaining_fraction"`
	ResetTime         optional[string] `json:"reset_time"`
	Disabled          optional[bool]   `json:"disabled"`
}

// optional is a field agy may omit. It checks every occurrence as it is decoded: encoding/json would read a null as an
// omitted field, and let a repeated key, matched in any letter case, replace a malformed value unseen.
type optional[T any] struct {
	set   bool
	value T
}

func (o *optional[T]) UnmarshalJSON(raw []byte) error {
	if o.set {
		return errors.New("a bucket repeats reset_time or disabled")
	}
	if string(raw) == "null" {
		return errors.New("a bucket has a null reset_time or disabled")
	}
	o.set = true
	return json.Unmarshal(raw, &o.value)
}

// parseAntigravity returns one window per Gemini bucket, or an error when a required field is missing, of the wrong
// type or out of range (design D4): a partial answer would make a dropped window look nonexistent. agy can leave
// reset_time out (#804, #825); that window then has no reset time.
func parseAntigravity(out []byte) ([]Window, error) {
	var doc agyOutput
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, err
	}
	if doc.Command == nil || doc.Command.Data == nil {
		return nil, fmt.Errorf("no command.data")
	}
	var windows []Window
	for gi, raw := range doc.Command.Data.Groups {
		var g agyGroup
		if err := json.Unmarshal(raw, &g); err != nil {
			return nil, fmt.Errorf("group %d: %w", gi, err)
		}
		if g.Name == nil || *g.Name == "" {
			return nil, fmt.Errorf("group %d has no name", gi)
		}
		if *g.Name != agyGemini {
			continue
		}
		var buckets []agyBucket
		if g.Buckets != nil {
			if err := json.Unmarshal(g.Buckets, &buckets); err != nil {
				return nil, fmt.Errorf("group %q: %w", agyGemini, err)
			}
		}
		if len(buckets) == 0 {
			return nil, fmt.Errorf("group %q has no buckets", agyGemini)
		}
		for bi, b := range buckets {
			w, err := b.parse()
			if err != nil {
				return nil, fmt.Errorf("group %q bucket %d %w", agyGemini, bi, err)
			}
			windows = append(windows, w)
		}
	}
	if len(windows) == 0 {
		return nil, fmt.Errorf("no %q group", agyGemini)
	}
	return windows, nil
}

func (b agyBucket) parse() (Window, error) {
	if b.Window == nil || *b.Window == "" {
		return Window{}, errors.New("has no window")
	}
	f := b.RemainingFraction
	if f == nil || math.IsNaN(*f) || *f < 0 || *f > 1 {
		return Window{}, errors.New("remaining_fraction missing or outside 0-1")
	}
	w := Window{Group: agyGemini, Window: *b.Window, RemainingFraction: f}
	if b.ResetTime.set {
		reset, err := time.Parse(time.RFC3339, b.ResetTime.value)
		if err != nil {
			return Window{}, fmt.Errorf("reset_time: %w", err)
		}
		// agy sends the Unix epoch for a window that has not been used; it is no reset time.
		if reset.Unix() != 0 {
			if err := encodable(reset); err != nil {
				return Window{}, fmt.Errorf("reset_time cannot be reported: %w", err)
			}
			w.ResetsAt = &reset
		}
	}
	if b.Disabled.value {
		// agy still sends remaining_fraction 1 here; shown, it would read as a full limit.
		return Window{Group: agyGemini, Window: *b.Window, Disabled: true}, nil
	}
	return w, nil
}
