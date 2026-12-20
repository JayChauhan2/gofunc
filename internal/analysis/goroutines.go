package analysis

import (
	"errors"
	"fmt"

	"github.com/google/pprof/profile"
)

// StackCount is the number of goroutines that share one stack, innermost frame first.
type StackCount struct {
	Frames []Frame
	Count  int64
}

// ParseGoroutines groups a goroutine or goroutineleak pprof profile by stack.
// Keys are comparable between profiles of the same process. Unlike
// ParseProfile it keeps line numbers, which tell apart two waits in one function.
func ParseGoroutines(data []byte) (map[string]StackCount, error) {
	if len(data) > MaxArtifactBytes {
		return nil, errors.New("profile exceeds 64 MiB limit")
	}
	p, err := profile.ParseData(data)
	if err != nil {
		return nil, err
	}
	if err := p.CheckValid(); err != nil {
		return nil, err
	}
	if len(p.SampleType) != 1 || p.SampleType[0].Unit != "count" {
		return nil, errors.New("not a goroutine profile")
	}
	out := map[string]StackCount{}
	for _, s := range p.Sample {
		stack := []Frame{}
		for _, loc := range s.Location {
			for _, line := range loc.Line {
				if line.Function != nil {
					stack = append(stack, Frame{line.Function.Name, line.Function.Filename, uint64(max(0, line.Line))})
				}
			}
		}
		key := fmt.Sprint(stack)
		out[key] = StackCount{stack, out[key].Count + s.Value[0]}
	}
	return out, nil
}
