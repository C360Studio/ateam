package usage

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Expected values copied by hand from each recording. Every recording also holds another group, whose limits carry an
// epoch reset, a disabled mark or no reset at all; none of it may show.
//
// spec: harness / Subscription usage readings
func TestParseAntigravityRecordedOutput(t *testing.T) {
	for file, want := range map[string]string{
		// agy 1.5.25, recorded 2026-12-08.
		"agy-usage.json": `[{"group":"Gemini Models","window":"weekly","remaining_fraction":0.8411336541175842,"resets_at":"2026-12-13T11:08:50Z"},` +
			`{"group":"Gemini Models","window":"5h","remaining_fraction":0.8904542326927185,"resets_at":"2026-12-08T22:36:29Z"}]`,
		// agy 1.6.1, recorded 2026-12-19.
		"agy-usage-disabled.json": `[{"group":"Gemini Models","window":"weekly","remaining_fraction":0.41184136271476746,"resets_at":"2026-12-20T11:08:50Z"},` +
			`{"group":"Gemini Models","window":"5h","remaining_fraction":0.9799966812133789,"resets_at":"2026-12-19T19:49:29Z"}]`,
		// agy 1.6.1, the groups as quoted in #825, 2026-12-20.
		"agy-usage-no-reset.json": `[{"group":"Gemini Models","window":"weekly","remaining_fraction":1,"resets_at":"2026-12-27T11:08:50Z"},` +
			`{"group":"Gemini Models","window":"5h","remaining_fraction":1,"resets_at":"2026-12-20T18:47:15Z"}]`,
	} {
		t.Run(file, func(t *testing.T) {
			out, err := os.ReadFile("testdata/" + file)
			if err != nil {
				t.Fatal(err)
			}
			checkWindows(t, string(out), want)
		})
	}
}

func checkWindows(t *testing.T, in, want string) {
	t.Helper()
	windows, err := parseAntigravity([]byte(in))
	if err != nil {
		t.Fatalf("parseAntigravity: %v", err)
	}
	got, err := json.Marshal(windows)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("windows =\n%s\nwant\n%s", got, want)
	}
}

// spec: harness / Subscription usage readings
func TestParseAntigravityGeminiBuckets(t *testing.T) {
	const weekly = `{"window":"weekly","remaining_fraction":0,"reset_time":"2026-12-27T11:08:50Z"}`
	const weeklyWant = `{"group":"Gemini Models","window":"weekly","remaining_fraction":0,"resets_at":"2026-12-27T11:08:50Z"}`
	doc := func(second, others string) string {
		return `{"command":{"data":{"groups":[` + others + `{"name":"Gemini Models","buckets":[` + weekly + `,` + second + `]}]}}}`
	}
	const plain = `{"window":"5h","remaining_fraction":0.5}`
	const plainWant = `[` + weeklyWant + `,{"group":"Gemini Models","window":"5h","remaining_fraction":0.5}]`
	const disabledWant = `[` + weeklyWant + `,{"group":"Gemini Models","window":"5h","disabled":true}]`
	for _, tc := range []struct{ name, in, want string }{
		{"no reset_time", doc(plain, ""), plainWant},
		{"disabled, no reset_time", doc(`{"window":"5h","disabled":true,"remaining_fraction":1}`, ""), disabledWant},
		{"disabled, reset_time", doc(`{"window":"5h","disabled":true,"remaining_fraction":0.5,"reset_time":"2026-12-19T22:28:20Z"}`, ""), disabledWant},
		{"malformed bucket in another group", doc(plain, `{"name":"Other","buckets":[{"window":5,"remaining_fraction":"x","reset_time":null}]},`), plainWant},
		{"another group's buckets no list", doc(plain, `{"name":"Other","buckets":"none"},`), plainWant},
		{"another group without buckets", doc(plain, `{"name":"Other"},`), plainWant},
	} {
		t.Run(tc.name, func(t *testing.T) { checkWindows(t, tc.in, tc.want) })
	}
}

// spec: harness / Subscription usage readings
func TestParseAntigravityRejectsMalformed(t *testing.T) {
	bucket := func(fields string) string {
		return `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[` + fields + `]}]}}}`
	}
	cases := map[string]string{
		"not JSON":                     `agy: not logged in`,
		"no command":                   `{"status":"SUCCESS"}`,
		"no data":                      `{"command":{"name":"usage"}}`,
		"no groups":                    `{"command":{"data":{"groups":[]}}}`,
		"missing buckets":              `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}]},{"name":"Gemini Models"}]}}}`,
		"empty buckets":                `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[]}]}}}`,
		"only another group":           `{"command":{"data":{"groups":[{"name":"Other","buckets":[{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}]}]}}}`,
		"null buckets":                 `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":null}]}}}`,
		"group without name":           `{"command":{"data":{"groups":[{"buckets":[{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}]}]}}}`,
		"fraction above 1":             bucket(`{"window":"5h","remaining_fraction":1.2,"reset_time":"2026-12-08T22:36:29Z"}`),
		"fraction below 0":             bucket(`{"window":"5h","remaining_fraction":-0.1,"reset_time":"2026-12-08T22:36:29Z"}`),
		"fraction missing":             bucket(`{"window":"5h","reset_time":"2026-12-08T22:36:29Z"}`),
		"fraction as string":           bucket(`{"window":"5h","remaining_fraction":"0.5","reset_time":"2026-12-08T22:36:29Z"}`),
		"window missing":               bucket(`{"remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29Z"}`),
		"reset_time not RFC":           bucket(`{"window":"5h","remaining_fraction":0.5,"reset_time":"in 18 minutes"}`),
		"reset_time +24:00":            bucket(`{"window":"5h","remaining_fraction":0.5,"reset_time":"2026-12-08T22:36:29+24:00"}`),
		"disabled, fraction above 1":   bucket(`{"window":"5h","disabled":true,"remaining_fraction":1.2}`),
		"disabled, fraction missing":   bucket(`{"window":"5h","disabled":true}`),
		"disabled, reset_time not RFC": bucket(`{"window":"5h","disabled":true,"remaining_fraction":1,"reset_time":"in 18 minutes"}`),
		"disabled, reset_time +24:00":  bucket(`{"window":"5h","disabled":true,"remaining_fraction":1,"reset_time":"2026-12-08T22:36:29+24:00"}`),
		"disabled, window missing":     bucket(`{"disabled":true,"remaining_fraction":1}`),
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
// the rule in the spec, not the parser: each field appears at most once, disabled is a boolean, and a supplied
// reset_time is a valid time.
//
// spec: harness / Subscription usage readings
func TestParseAntigravityOptionalFieldForms(t *testing.T) {
	disabledForms := map[string]bool{`true`: true, `false`: true, `null`: false, `"true"`: false, `1`: false, `{}`: false, `[]`: false}
	resetForms := map[string]bool{`"2026-12-19T22:28:20Z"`: true, `"1970-01-01T00:00:00Z"`: true, `null`: false, `1`: false, `true`: false,
		`""`: false, `"soon"`: false, `"2026-12-19T22:28:20+24:00"`: false, `{}`: false, `[]`: false}
	type form struct {
		json             string // the field's members, each with a leading comma
		valid            bool
		disabled, resets bool
	}
	forms := func(key string, values map[string]bool) []form {
		out := []form{{valid: true}}
		for v, ok := range values {
			one := `,"` + key + `":` + v
			out = append(out, form{json: one, valid: ok, disabled: v == `true`, resets: v == `"2026-12-19T22:28:20Z"`})
			for second := range values {
				for _, k := range []string{key, strings.ToUpper(key)} {
					out = append(out, form{json: one + `,"` + k + `":` + second})
				}
			}
		}
		return out
	}
	accepted, rejected := 0, 0
	for _, d := range forms("disabled", disabledForms) {
		for _, r := range forms("reset_time", resetForms) {
			in := `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"5h","remaining_fraction":1` + d.json + r.json + `}]}]}}}`
			want := d.valid && r.valid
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
	// disabled true, false and omitted, with each of 3 reset forms (omitted, valid, epoch).
	if accepted != 9 || rejected == 0 {
		t.Fatalf("accepted %d forms, want 9; rejected %d", accepted, rejected)
	}
}

// A repeated key above the bucket must not carry one bucket's fields, or one group's buckets, over to another.
//
// spec: harness / Subscription usage readings
func TestParseAntigravityRepeatedContainersKeepBucketsApart(t *testing.T) {
	const first = `"buckets":[{"window":"weekly","remaining_fraction":0,"disabled":true,"reset_time":"2026-12-19T22:28:20Z"}]`
	const last = `"buckets":[{"window":"5h","remaining_fraction":1}]`
	const gemini = `"name":"Gemini Models",`
	const want = `[{"group":"Gemini Models","window":"5h","remaining_fraction":1}]`
	for name, in := range map[string]string{
		"buckets": `{"command":{"data":{"groups":[{` + gemini + first + `,` + last + `}]}}}`,
		"BUCKETS": `{"command":{"data":{"groups":[{` + gemini + first + `,` + strings.Replace(last, "buckets", "BUCKETS", 1) + `}]}}}`,
		"groups":  `{"command":{"data":{"groups":[{` + gemini + first + `}],"groups":[{` + gemini + last + `}]}}}`,
		"data":    `{"command":{"data":{"groups":[{` + gemini + first + `}]},"data":{"groups":[{` + gemini + last + `}]}}}`,
		"command": `{"command":{"data":{"groups":[{` + gemini + first + `}]}},"command":{"data":{"groups":[{` + gemini + last + `}]}}}`,
	} {
		t.Run(name, func(t *testing.T) { checkWindows(t, in, want) })
	}
	in := `{"command":{"data":{"groups":[{"name":"Other",` + last + `}],"groups":[{"name":"Gemini Models"}]}}}`
	if w, err := parseAntigravity([]byte(in)); err == nil {
		t.Fatalf("another group's buckets read as Gemini's: %+v", w)
	}
}
