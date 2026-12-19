package usage

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// spec: harness / Subscription usage readings
func TestParseAntigravityRecordedOutput(t *testing.T) {
	out, err := os.ReadFile("testdata/agy-usage.json")
	if err != nil {
		t.Fatal(err)
	}
	windows, err := parseAntigravity(out)
	if err != nil {
		t.Fatalf("parseAntigravity: %v", err)
	}
	// Expected values copied by hand from testdata/agy-usage.json (agy 1.5.25, recorded 2026-12-08).
	want := []struct {
		group, window string
		fraction      float64
		reset         string // "" means omitted
	}{
		{"Gemini Models", "weekly", 0.8411336541175842, "2026-12-13T11:08:50Z"},
		{"Gemini Models", "5h", 0.8904542326927185, "2026-12-08T22:36:29Z"},
		{"Claude and GPT models", "weekly", 1, ""},
		{"Claude and GPT models", "5h", 1, ""},
	}
	if len(windows) != len(want) {
		t.Fatalf("got %d windows, want %d: %+v", len(windows), len(want), windows)
	}
	for i, w := range want {
		got := windows[i]
		if got.Group != w.group || got.Window != w.window || got.RemainingFraction == nil || *got.RemainingFraction != w.fraction {
			t.Errorf("window %d = %+v, want %+v", i, got, w)
		}
		if got.UsedPercent != nil || got.WindowMinutes != nil {
			t.Errorf("window %d carries Codex fields: %+v", i, got)
		}
		switch {
		case w.reset == "" && got.ResetsAt != nil:
			t.Errorf("window %d: epoch reset_time shown as %v, want omitted", i, got.ResetsAt)
		case w.reset != "" && (got.ResetsAt == nil || got.ResetsAt.Format(time.RFC3339) != w.reset):
			t.Errorf("window %d resets_at = %v, want %s", i, got.ResetsAt, w.reset)
		}
	}
}

// spec: harness / Subscription usage readings
func TestParseAntigravityDisabledBucket(t *testing.T) {
	out, err := os.ReadFile("testdata/agy-usage-disabled.json")
	if err != nil {
		t.Fatal(err)
	}
	// Expected values copied by hand from testdata/agy-usage-disabled.json (agy 1.6.1, recorded 2026-12-19). The
	// used-up weekly limit is a real 0; the disabled five-hour limit, sent with remaining_fraction 1, has no figure.
	recorded := `[` +
		`{"group":"Gemini Models","window":"weekly","remaining_fraction":0.41184136271476746,"resets_at":"2026-12-20T11:08:50Z"},` +
		`{"group":"Gemini Models","window":"5h","remaining_fraction":0.9799966812133789,"resets_at":"2026-12-19T19:49:29Z"},` +
		`{"group":"Claude and GPT models","window":"weekly","remaining_fraction":0,"resets_at":"2026-12-19T22:28:20Z"},` +
		`{"group":"Claude and GPT models","window":"5h","disabled":true}]`
	cases := []struct{ name, in, want string }{
		{"recorded output", string(out), recorded},
		{"valid reset_time supplied",
			`{"command":{"data":{"groups":[{"name":"G","buckets":[{"window":"5h","disabled":true,"remaining_fraction":0.5,"reset_time":"2026-12-19T22:28:20Z"}]}]}}}`,
			`[{"group":"G","window":"5h","disabled":true}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			windows, err := parseAntigravity([]byte(tc.in))
			if err != nil {
				t.Fatalf("parseAntigravity: %v", err)
			}
			got, err := json.Marshal(windows)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("windows =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

// spec: harness / Subscription usage readings
func TestParseAntigravityRejectsMalformed(t *testing.T) {
	bucket := func(fields string) string {
		return `{"command":{"data":{"groups":[{"name":"G","buckets":[` + fields + `]}]}}}`
	}
	cases := map[string]string{
		"not JSON":                     `agy: not logged in`,
		"no command":                   `{"status":"SUCCESS"}`,
		"no data":                      `{"command":{"name":"usage"}}`,
		"no groups":                    `{"command":{"data":{"groups":[]}}}`,
		"missing buckets":              `{"command":{"data":{"groups":[{"name":"A","buckets":[{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}]},{"name":"G"}]}}}`,
		"empty buckets":                `{"command":{"data":{"groups":[{"name":"G","buckets":[]}]}}}`,
		"group without name":           `{"command":{"data":{"groups":[{"buckets":[{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}]}]}}}`,
		"fraction above 1":             bucket(`{"window":"5h","remaining_fraction":1.2,"reset_time":"2026-12-08T22:36:29Z"}`),
		"fraction below 0":             bucket(`{"window":"5h","remaining_fraction":-0.1,"reset_time":"2026-12-08T22:36:29Z"}`),
		"fraction missing":             bucket(`{"window":"5h","reset_time":"2026-12-08T22:36:29Z"}`),
		"fraction as string":           bucket(`{"window":"5h","remaining_fraction":"0.5","reset_time":"2026-12-08T22:36:29Z"}`),
		"window missing":               bucket(`{"remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}`),
		"reset_time missing":           bucket(`{"window":"5h","remaining_fraction":0.5}`),
		"reset_time not RFC":           bucket(`{"window":"5h","remaining_fraction":0.5,"reset_time":"in 18 minutes"}`),
		"reset_time +24:00":            bucket(`{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29+24:00"}`),
		"disabled, fraction above 1":   bucket(`{"window":"5h","disabled":true,"remaining_fraction":1.2}`),
		"disabled, fraction missing":   bucket(`{"window":"5h","disabled":true}`),
		"disabled, reset_time not RFC": bucket(`{"window":"5h","disabled":true,"remaining_fraction":1,"reset_time":"in 18 minutes"}`),
		"disabled, reset_time +24:00":  bucket(`{"window":"5h","disabled":true,"remaining_fraction":1,"reset_time":"2026-12-08T22:36:29+24:00"}`),
		"disabled, window missing":     bucket(`{"disabled":true,"remaining_fraction":1}`),
		"disabled false, no reset":     bucket(`{"window":"5h","disabled":false,"remaining_fraction":1}`),
		"disabled as string":           bucket(`{"window":"5h","disabled":"true","remaining_fraction":1,"reset_time":"2026-12-19T22:28:20Z"}`),
		"disabled null":                bucket(`{"window":"5h","disabled":null,"remaining_fraction":1,"reset_time":"2026-12-19T22:28:20Z"}`),
		"disabled, reset_time null":    bucket(`{"window":"5h","disabled":true,"remaining_fraction":1,"reset_time":null}`),
		"disabled, reset_time number":  bucket(`{"window":"5h","disabled":true,"remaining_fraction":1,"reset_time":1797719300}`),
		"disabled, fraction null":      bucket(`{"window":"5h","disabled":true,"remaining_fraction":null}`),
		"disabled, window null":        bucket(`{"window":null,"disabled":true,"remaining_fraction":1}`),
		"active, reset_time null":      bucket(`{"window":"5h","remaining_fraction":0.5,"reset_time":null}`),
		"one bad among good":           bucket(`{"window":"weekly","remaining_fraction":0.5,"reset_time":"2026-12-13T11:08:50Z"},{"window":"5h","remaining_fraction":2,"reset_time":"2026-12-08T22:36:29Z"}`),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if w, err := parseAntigravity([]byte(in)); err == nil {
				t.Fatalf("parseAntigravity accepted %s: %+v", in, w)
			}
		})
	}
	// +23:59 is the largest zone a reset time can be written with (review R1 boundary control).
	if w, err := parseAntigravity([]byte(bucket(`{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29+23:59"}`))); err != nil || len(w) != 1 || w[0].ResetsAt == nil {
		t.Fatalf("+23:59 reset_time: windows %+v, err %v", w, err)
	}
	// The range ends are valid readings: 0 left and all left.
	for _, f := range []string{"0", "1"} {
		w, err := parseAntigravity([]byte(bucket(`{"window":"5h","remaining_fraction":` + f + `,"reset_time":"2026-12-08T22:36:29Z"}`)))
		if err != nil || len(w) != 1 || w[0].RemainingFraction == nil || w[0].ResetsAt == nil {
			t.Fatalf("fraction %s: windows %+v, err %v", f, w, err)
		}
		if f == "0" && *w[0].RemainingFraction != 0 {
			t.Fatalf("fraction 0 read as %v", *w[0].RemainingFraction)
		}
	}
}

// Every form of the two optional fields, alone, repeated and repeated in another letter case. The expected result is
// the rule in the spec, not the parser: each field appears at most once, disabled is a boolean, a supplied reset_time
// is a valid time, and only a disabled bucket may omit it.
//
// spec: harness / Subscription usage readings
func TestParseAntigravityOptionalFieldForms(t *testing.T) {
	disabledForms := map[string]bool{`true`: true, `false`: true, `null`: false, `"true"`: false, `1`: false, `{}`: false, `[]`: false}
	resetForms := map[string]bool{`"2026-12-19T22:28:20Z"`: true, `"1970-01-01T00:00:00Z"`: true, `null`: false, `1`: false, `true`: false,
		`""`: false, `"soon"`: false, `"2026-12-19T22:28:20+24:00"`: false, `{}`: false, `[]`: false}
	type form struct {
		json             string // the field's members, each with a leading comma
		supplied, valid  bool
		disabled, resets bool
	}
	forms := func(key string, values map[string]bool) []form {
		out := []form{{valid: true}}
		for v, ok := range values {
			one := `,"` + key + `":` + v
			out = append(out, form{json: one, supplied: true, valid: ok, disabled: v == `true`, resets: v == `"2026-12-19T22:28:20Z"`})
			for second := range values {
				for _, k := range []string{key, strings.ToUpper(key)} {
					out = append(out, form{json: one + `,"` + k + `":` + second, supplied: true})
				}
			}
		}
		return out
	}
	accepted, rejected := 0, 0
	for _, d := range forms("disabled", disabledForms) {
		for _, r := range forms("reset_time", resetForms) {
			in := `{"command":{"data":{"groups":[{"name":"G","buckets":[{"window":"5h","remaining_fraction":1` + d.json + r.json + `}]}]}}}`
			want := d.valid && r.valid && (r.supplied || d.disabled)
			windows, err := parseAntigravity([]byte(in))
			if (err == nil) != want {
				t.Fatalf("%s: windows %+v, err %v; want accepted %v", in, windows, err, want)
			}
			if !want {
				rejected++
				continue
			}
			accepted++
			w := windows[0]
			if len(windows) != 1 || w.Disabled != d.disabled || (w.RemainingFraction == nil) != d.disabled || (w.ResetsAt != nil) != (r.resets && !d.disabled) {
				t.Fatalf("%s: windows %+v", in, windows)
			}
		}
	}
	// disabled true with each of 3 reset forms (omitted, valid, epoch); omitted and false with each of 2.
	if accepted != 7 || rejected == 0 {
		t.Fatalf("accepted %d forms, want 7; rejected %d", accepted, rejected)
	}
}

// A repeated key above the bucket must not carry one bucket's disabled flag over to another.
//
// spec: harness / Subscription usage readings
func TestParseAntigravityRepeatedContainersKeepBucketsApart(t *testing.T) {
	buckets := func(key, fields string) string {
		return `"` + key + `":[{"window":"5h","remaining_fraction":1` + fields + `}]`
	}
	group := func(key, fields string) string {
		return `"` + key + `":[{"name":"G",` + buckets("buckets", fields) + `}]`
	}
	const disabled = `,"disabled":true`
	for name, in := range map[string]string{
		"buckets": `{"command":{"data":{"groups":[{"name":"G",` + buckets("buckets", disabled) + `,` + buckets("buckets", "") + `}]}}}`,
		"BUCKETS": `{"command":{"data":{"groups":[{"name":"G",` + buckets("buckets", disabled) + `,` + buckets("BUCKETS", "") + `}]}}}`,
		"groups":  `{"command":{"data":{` + group("groups", disabled) + `,` + group("groups", "") + `}}}`,
		"data":    `{"command":{"data":{` + group("groups", disabled) + `},"data":{` + group("groups", "") + `}}}`,
		"command": `{"command":{"data":{` + group("groups", disabled) + `}},"command":{"data":{` + group("groups", "") + `}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if w, err := parseAntigravity([]byte(in)); err == nil {
				t.Fatalf("parseAntigravity accepted an active bucket with no reset_time: %+v", w)
			}
		})
	}
}
