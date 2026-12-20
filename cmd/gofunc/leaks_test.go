package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	"strings"
	"testing"
	"time"

	"github.com/atharvamhaske/gofunc/internal/analysis"
)

func TestLeaksFindsGrowingStack(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", func(w http.ResponseWriter, r *http.Request) {
		// One more goroutine waits on release before every snapshot. This test
		// still holds release, so the runtime cannot call them leaked.
		started := make(chan struct{})
		go func() { close(started); <-release }()
		<-started
		pprof.Index(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var out strings.Builder
	err := leaks(context.Background(), []string{"-interval", "20ms", "-samples", "3", "-fail", srv.URL}, &out)
	if err == nil || !strings.Contains(err.Error(), "growing") {
		t.Fatalf("-fail returned %v\n%s", err, out.String())
	}
	_, growing, _ := strings.Cut(out.String(), "\nGrowing")
	if !strings.Contains(growing, "TestLeaksFindsGrowingStack") || !strings.Contains(growing, "leaks_test.go:") {
		t.Fatalf("growing stack missing:\n%s", out.String())
	}
}

func TestLeaksRejectsBadInput(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	for want, args := range map[string][]string{
		"usage":          {},
		"samples must":   {"-samples", "2", srv.URL},
		"interval must":  {"-interval", "0s", srv.URL},
		"net/http/pprof": {srv.URL},
	} {
		if err := leaks(context.Background(), args, io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("leaks(%q) = %v, want %q", args, err, want)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := findLeaks(ctx, srv.URL, time.Minute, 3); err == nil {
		t.Error("cancelled context accepted")
	}
}

func TestClassifyLeaks(t *testing.T) {
	snap := func(counts map[string]int64) map[string]analysis.StackCount {
		m := map[string]analysis.StackCount{}
		for name, n := range counts {
			m[name] = analysis.StackCount{Frames: []analysis.Frame{{Function: name}}, Count: n}
		}
		return m
	}
	var r leakReport
	r.classify([]map[string]analysis.StackCount{
		snap(map[string]int64{"steady": 4, "spiky": 1, "slow": 1, "late": 1, "done": 3, "leaked": 2}),
		snap(map[string]int64{"steady": 4, "spiky": 9, "slow": 2, "late": 1, "new": 5, "leaked": 2}),
		snap(map[string]int64{"steady": 4, "spiky": 2, "slow": 3, "late": 2, "new": 7, "leaked": 2}),
	}, snap(map[string]int64{"leaked": 2}))
	names := func(ls []leak) string {
		var s []string
		for _, l := range ls {
			s = append(s, l.frames[0].Function)
		}
		return strings.Join(s, ",")
	}
	if got := names(r.growing); got != "new,slow" {
		t.Errorf("growing = %s", got)
	}
	if got := names(r.confirmed); got != "leaked" {
		t.Errorf("confirmed = %s", got)
	}
	if got := trend(r.totals); got != "12 -> 23 -> 20" {
		t.Errorf("totals = %s", got)
	}
}
