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

type agyOutput struct {
	Command *struct {
		Data *struct {
			Groups []struct {
				Name    *string `json:"name"`
				Buckets []struct {
					Window            *string  `json:"window"`
					RemainingFraction *float64 `json:"remaining_fraction"`
					// Optional fields stay raw, so decodeSupplied can tell a supplied null from an omitted key.
					ResetTime json.RawMessage `json:"reset_time"`
					Disabled  json.RawMessage `json:"disabled"`
				} `json:"buckets"`
			} `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

// decodeSupplied decodes an optional field agy sent into v and refuses null, which encoding/json would otherwise
// leave looking like an omitted field.
func decodeSupplied(raw json.RawMessage, v any) error {
	if string(raw) == "null" {
		return errors.New("is null")
	}
	return json.Unmarshal(raw, v)
}

// parseAntigravity returns one window per bucket, or an error when any required field is missing, of the wrong type
// or out of range (design D4): a partial answer would make a dropped window look nonexistent. Only a bucket agy marks
// disabled may lack reset_time (#804).
func parseAntigravity(out []byte) ([]Window, error) {
	var doc agyOutput
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, err
	}
	if doc.Command == nil || doc.Command.Data == nil {
		return nil, fmt.Errorf("no command.data")
	}
	var windows []Window
	for gi, g := range doc.Command.Data.Groups {
		if g.Name == nil || *g.Name == "" {
			return nil, fmt.Errorf("group %d has no name", gi)
		}
		if g.Buckets == nil {
			return nil, fmt.Errorf("group %q has no buckets", *g.Name)
		}
		for bi, b := range g.Buckets {
			if b.Window == nil || *b.Window == "" {
				return nil, fmt.Errorf("group %q bucket %d has no window", *g.Name, bi)
			}
			f := b.RemainingFraction
			if f == nil || math.IsNaN(*f) || *f < 0 || *f > 1 {
				return nil, fmt.Errorf("group %q bucket %d remaining_fraction missing or outside 0-1", *g.Name, bi)
			}
			disabled := false
			if b.Disabled != nil {
				if err := decodeSupplied(b.Disabled, &disabled); err != nil {
					return nil, fmt.Errorf("group %q bucket %d disabled: %w", *g.Name, bi, err)
				}
			}
			if b.ResetTime == nil && !disabled {
				return nil, fmt.Errorf("group %q bucket %d has no reset_time", *g.Name, bi)
			}
			w := Window{Group: *g.Name, Window: *b.Window, RemainingFraction: f}
			if b.ResetTime != nil {
				var sent string
				if err := decodeSupplied(b.ResetTime, &sent); err != nil {
					return nil, fmt.Errorf("group %q bucket %d reset_time: %w", *g.Name, bi, err)
				}
				reset, err := time.Parse(time.RFC3339, sent)
				if err != nil {
					return nil, fmt.Errorf("group %q bucket %d reset_time: %w", *g.Name, bi, err)
				}
				// agy sends the Unix epoch for a window that has not been used; it is no reset time.
				if reset.Unix() != 0 {
					if err := encodable(reset); err != nil {
						return nil, fmt.Errorf("group %q bucket %d reset_time cannot be reported: %w", *g.Name, bi, err)
					}
					w.ResetsAt = &reset
				}
			}
			if disabled {
				// agy still sends remaining_fraction 1 here; shown, it would read as a full limit.
				w = Window{Group: *g.Name, Window: *b.Window, Disabled: true}
			}
			windows = append(windows, w)
		}
	}
	if len(windows) == 0 {
		return nil, fmt.Errorf("no usage windows")
	}
	return windows, nil
}
