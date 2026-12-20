package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/atharvamhaske/gofunc/internal/analysis"
)

type leak struct {
	frames []analysis.Frame
	// counts holds the goroutines on this stack in each sample.
	counts []int64
	// confirmed is how many of them the runtime proved can never wake up.
	confirmed int64
}

func (l leak) growth() int64 { return l.counts[len(l.counts)-1] - l.counts[0] }

type leakReport struct {
	base       string
	interval   time.Duration
	totals     []int64
	confirmed  []leak
	growing    []leak
	confirmErr error
}

func leaks(ctx context.Context, args []string, out io.Writer) error {
	set := flag.NewFlagSet("leaks", flag.ContinueOnError)
	interval := set.Duration("interval", 10*time.Second, "time between samples (up to 1h)")
	samples := set.Int("samples", 3, "goroutine snapshots to take (3 to 100)")
	fail := set.Bool("fail", false, "exit with an error when a leaked or growing stack is found")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return errors.New("usage: gofunc leaks [-interval 10s] [-samples 3] [-fail] <host:port>")
	}
	r, err := findLeaks(ctx, set.Arg(0), *interval, *samples)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(out, r.String()); err != nil {
		return err
	}
	if *fail && len(r.confirmed)+len(r.growing) > 0 {
		return fmt.Errorf("found %d leaked and %d growing stacks", len(r.confirmed), len(r.growing))
	}
	return nil
}

// findLeaks samples the goroutine profile of a running program, then asks the
// runtime for goroutines it can prove are leaked, which Go 1.27 and later support.
func findLeaks(ctx context.Context, target string, interval time.Duration, samples int) (*leakReport, error) {
	if samples < 3 || samples > 100 {
		return nil, errors.New("samples must be 3 to 100")
	}
	if interval <= 0 || interval > time.Hour {
		return nil, errors.New("interval must be positive and at most 1h")
	}
	r := &leakReport{base: pprofBase(target), interval: interval}
	client := &http.Client{Timeout: 30 * time.Second}
	snapshot := func(name string) (map[string]analysis.StackCount, error) {
		data, err := fetch(ctx, client, r.base+"/debug/pprof/"+name)
		if err != nil {
			return nil, err
		}
		return analysis.ParseGoroutines(data)
	}
	var snaps []map[string]analysis.StackCount
	for i := range samples {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(interval):
			}
		}
		snap, err := snapshot("goroutine")
		if err != nil {
			return nil, fmt.Errorf("sample %d: %w; does the program import net/http/pprof and serve it at %s?", i+1, err, r.base)
		}
		snaps = append(snaps, snap)
	}
	leaked, err := snapshot("goroutineleak")
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	r.confirmErr = err
	r.classify(snaps, leaked)
	return r, nil
}

func (r *leakReport) classify(snaps []map[string]analysis.StackCount, leaked map[string]analysis.StackCount) {
	stacks := map[string][]analysis.Frame{}
	for _, snap := range append(snaps[:len(snaps):len(snaps)], leaked) {
		for key, s := range snap {
			stacks[key] = s.Frames
		}
	}
	r.totals = make([]int64, len(snaps))
	for key, frames := range stacks {
		l := leak{frames: frames, counts: make([]int64, len(snaps)), confirmed: leaked[key].Count}
		// Goroutines caught mid-request come and go, so only a rise in every
		// sample counts as growth.
		rising := true
		for i, snap := range snaps {
			l.counts[i] = snap[key].Count
			r.totals[i] += l.counts[i]
			rising = rising && (i == 0 || l.counts[i] > l.counts[i-1])
		}
		if l.confirmed > 0 {
			r.confirmed = append(r.confirmed, l)
		} else if rising {
			r.growing = append(r.growing, l)
		}
	}
	rank := func(ls []leak, weight func(leak) int64) {
		sort.Slice(ls, func(i, j int) bool {
			if a, b := weight(ls[i]), weight(ls[j]); a != b {
				return a > b
			}
			return fmt.Sprint(ls[i].frames) < fmt.Sprint(ls[j].frames)
		})
	}
	rank(r.confirmed, func(l leak) int64 { return l.confirmed })
	rank(r.growing, leak.growth)
}

func (r *leakReport) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s goroutines in %d samples, %s apart\n", r.base, trend(r.totals), len(r.totals), r.interval)
	b.WriteString("\nLeaked (the Go runtime proved these can never wake up)\n")
	switch {
	case r.confirmErr != nil:
		fmt.Fprintf(&b, "  Not checked: %v. Programs built with Go 1.27 or later serve this profile.\n", r.confirmErr)
	case len(r.confirmed) == 0:
		b.WriteString("  None. The runtime cannot prove leaks on channels or locks that live code can still reach.\n")
	}
	for _, l := range r.confirmed {
		writeLeak(&b, fmt.Sprintf("%d leaked, sampled %s", l.confirmed, trend(l.counts)), l.frames)
	}
	b.WriteString("\nGrowing (count rose in every sample)\n")
	if len(r.growing) == 0 {
		b.WriteString("  None.\n")
		return b.String()
	}
	const shown = 10
	for _, l := range r.growing[:min(shown, len(r.growing))] {
		writeLeak(&b, trend(l.counts), l.frames)
	}
	if n := len(r.growing) - shown; n > 0 {
		fmt.Fprintf(&b, "  ... %d more growing stacks\n", n)
	}
	b.WriteString("  Rising load also grows stacks. Sample longer, or under steady load, to tell it from a leak.\n")
	return b.String()
}

// writeLeak prints the runtime call a goroutine is parked in, then the
// non-runtime frames that led there.
func writeLeak(b *strings.Builder, head string, frames []analysis.Frame) {
	parked := ""
	var user []analysis.Frame
	for _, f := range frames {
		if !strings.HasPrefix(f.Function, "runtime.") {
			user = append(user, f)
		} else if len(user) == 0 {
			parked = " in " + f.Function
		}
	}
	fmt.Fprintf(b, "  %s%s\n", head, parked)
	const shown = 8
	for _, f := range user[:min(shown, len(user))] {
		fmt.Fprintf(b, "    %s (%s:%d)\n", f.Function, f.File, f.Line)
	}
	if n := len(user) - shown; n > 0 {
		fmt.Fprintf(b, "    ... %d more frames\n", n)
	}
}

func trend(counts []int64) string {
	parts := make([]string, len(counts))
	for i, n := range counts {
		parts[i] = fmt.Sprint(n)
	}
	return strings.Join(parts, " -> ")
}
