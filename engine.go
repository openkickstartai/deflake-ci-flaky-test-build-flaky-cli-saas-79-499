package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Flaky struct {
	Name             string
	Total, Fails     int
	FlipRate         float64
	AvgDur, StdDur   float64
	Cause, Sev       string
}

func analyze(store *Store) []Flaky {
	type st struct {
		p, f int
		d    []float64
	}
	m := map[string]*st{}
	for _, r := range store.Records {
		s := m[r.Name]
		if s == nil {
			s = &st{}
			m[r.Name] = s
		}
		if r.Pass {
			s.p++
		} else {
			s.f++
		}
		s.d = append(s.d, r.Dur)
	}
	var out []Flaky
	for name, s := range m {
		tot := s.p + s.f
		if tot < 2 || s.f == 0 || s.p == 0 {
			continue
		}
		mn := min(s.p, s.f)
		fr := float64(mn) / float64(tot)
		avg, sd := durStats(s.d)
		out = append(out, Flaky{
			Name: name, Total: tot, Fails: s.f, FlipRate: fr,
			AvgDur: avg, StdDur: sd,
			Cause: rootCause(sd, avg, fr), Sev: severity(fr, tot),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FlipRate > out[j].FlipRate })
	return out
}

func durStats(v []float64) (float64, float64) {
	n := float64(len(v))
	s := 0.0
	for _, x := range v {
		s += x
	}
	a := s / n
	vr := 0.0
	for _, x := range v {
		vr += (x - a) * (x - a)
	}
	return a, math.Sqrt(vr / n)
}

func rootCause(sd, avg, fr float64) string {
	if avg > 0 && sd/avg > 0.5 {
		return "timing-sensitive (race condition / timeout)"
	}
	if fr > 0.3 {
		return "non-deterministic (shared state / external dep)"
	}
	return "intermittent (resource contention)"
}

func severity(fr float64, n int) string {
	if fr > 0.3 && n >= 5 {
		return "CRITICAL"
	}
	if fr > 0.1 {
		return "HIGH"
	}
	return "MEDIUM"
}

func cmdDetect() error {
	res := analyze(loadStore())
	if len(res) == 0 {
		fmt.Println("✓ No flaky tests detected")
		return nil
	}
	fmt.Printf("⚠ %d flaky test(s):\n", len(res))
	for _, r := range res {
		fmt.Printf("  [%s] %s  flip=%.0f%% (%d/%d fail)\n",
			r.Sev, r.Name, r.FlipRate*100, r.Fails, r.Total)
	}
	return nil
}

func cmdReport() error {
	res := analyze(loadStore())
	if len(res) == 0 {
		fmt.Println("✓ All tests stable")
		return nil
	}
	fmt.Printf("# DeFlake Report — %d flaky test(s)\n\n", len(res))
	for i, r := range res {
		cv := 0.0
		if r.AvgDur > 0 {
			cv = r.StdDur / r.AvgDur * 100
		}
		fmt.Printf("%d. [%s] %s\n", i+1, r.Sev, r.Name)
		fmt.Printf("   Flip: %.0f%% | Runs: %d | Fails: %d\n", r.FlipRate*100, r.Total, r.Fails)
		fmt.Printf("   Duration: avg=%.3fs σ=%.3fs CV=%.0f%%\n", r.AvgDur, r.StdDur, cv)
		fmt.Printf("   Cause: %s\n\n", r.Cause)
	}
	return nil
}

func cmdQuarantine() error {
	res := analyze(loadStore())
	if len(res) == 0 {
		fmt.Println("# No tests to quarantine")
		return nil
	}
	names := make([]string, len(res))
	for i, r := range res {
		names[i] = r.Name
	}
	fmt.Println(strings.Join(names, "\n"))
	return nil
}
