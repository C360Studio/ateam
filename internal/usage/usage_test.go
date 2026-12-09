package usage

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// countingReader returns a Reader whose sources are replaced by a counter; each read reports its sequence number as
// the claude host's reason, or "cancelled" when the context it was given is done, so a test can tell which read a
// caller got. When block is non-nil, a read closes entered and waits for block.
func countingReader(clock *time.Time, reads *atomic.Int32, entered chan<- struct{}, block <-chan struct{}) *Reader {
	r := NewReader()
	r.now = func() time.Time { return *clock }
	r.read = func(ctx context.Context) Report {
		if block != nil {
			close(entered)
			<-block
		}
		n := reads.Add(1)
		reason := string(rune('0' + n))
		if ctx.Err() != nil {
			reason = "cancelled"
		}
		return Report{Hosts: []Host{{Host: "claude", Status: StatusUnknown, Reason: reason}}}
	}
	return r
}

// spec: harness / Subscription usage readings
func TestReaderCachesForSixtySeconds(t *testing.T) {
	clock := time.Date(2026, 12, 8, 22, 0, 0, 0, time.UTC)
	var reads atomic.Int32
	r := countingReader(&clock, &reads, nil, nil)
	ctx := context.Background()

	// Reference expectation from the requirement: a reading is reused while younger than 60 s, re-read at 60 s.
	steps := []struct {
		advance time.Duration
		want    string
	}{
		{0, "1"},
		{59*time.Second + 999*time.Millisecond, "1"},
		{time.Millisecond, "2"}, // exactly 60 s after the first reading
		{30 * time.Second, "2"},
		{30 * time.Second, "3"},
	}
	for i, s := range steps {
		clock = clock.Add(s.advance)
		if got := r.Read(ctx).Hosts[0].Reason; got != s.want {
			t.Fatalf("step %d (+%s): got read %s, want %s", i, s.advance, got, s.want)
		}
	}
	if reads.Load() != 3 {
		t.Fatalf("reads = %d, want 3", reads.Load())
	}
}

// spec: harness / Subscription usage readings
func TestReaderSharesOneReadAcrossConcurrentRequests(t *testing.T) {
	clock := time.Date(2026, 12, 8, 22, 0, 0, 0, time.UTC)
	var reads atomic.Int32
	entered, block := make(chan struct{}), make(chan struct{})
	r := countingReader(&clock, &reads, entered, block)

	// The first request starts the read, then is cancelled while it is in flight; the read must still complete
	// uncancelled and be shared with every request that arrived meanwhile.
	ctx, cancel := context.WithCancel(context.Background())
	const n = 8
	got := make([]string, n)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		got[0] = r.Read(ctx).Hosts[0].Reason
	}()
	<-entered
	cancel()
	for i := 1; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = r.Read(context.Background()).Hosts[0].Reason
		}()
	}
	time.Sleep(20 * time.Millisecond) // let the other requests reach the reader's lock while the read is blocked
	close(block)
	wg.Wait()
	if reads.Load() != 1 {
		t.Fatalf("reads = %d, want 1 shared by %d concurrent requests", reads.Load(), n)
	}
	for i, g := range got {
		if g != "1" {
			t.Fatalf("request %d got read %q, want 1", i, g)
		}
	}
}

// spec: harness / Subscription usage readings
func TestReadAllListsFourHostsInOrder(t *testing.T) {
	t.Setenv("PATH", t.TempDir())       // no agy
	t.Setenv("CODEX_HOME", t.TempDir()) // no Codex logs
	isolateHome(t)                      // no status line cache
	rep := NewReader().Read(context.Background())
	want := []string{"claude", "codex", "antigravity", "gemini"}
	if len(rep.Hosts) != len(want) {
		t.Fatalf("hosts = %+v", rep.Hosts)
	}
	for i, h := range rep.Hosts {
		if h.Host != want[i] || h.Status != StatusUnknown || h.Reason == "" || h.ReadAt != nil || h.Windows != nil {
			t.Fatalf("host %d = %+v, want %s unknown with a reason and no reading", i, h, want[i])
		}
	}
}
