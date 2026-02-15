package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnalyzeDetectsFlaky(t *testing.T) {
	s := &Store{Records: []Record{
		{Name: "a::T1", Pass: true, Dur: 0.1, Run: "1"},
		{Name: "a::T1", Pass: false, Dur: 0.5, Run: "2"},
		{Name: "a::T1", Pass: true, Dur: 0.1, Run: "3"},
		{Name: "a::T1", Pass: false, Dur: 0.4, Run: "4"},
		{Name: "a::T2", Pass: true, Dur: 0.1, Run: "1"},
		{Name: "a::T2", Pass: true, Dur: 0.1, Run: "2"},
	}}
	res := analyze(s)
	if len(res) != 1 {
		t.Fatalf("want 1 flaky, got %d", len(res))
	}
	if res[0].Name != "a::T1" {
		t.Fatalf("want a::T1, got %s", res[0].Name)
	}
	if res[0].FlipRate != 0.5 {
		t.Fatalf("want 50%%, got %.2f", res[0].FlipRate)
	}
}

func TestRootCauseClassification(t *testing.T) {
	c1 := rootCause(0.8, 1.0, 0.2)
	if c1 != "timing-sensitive (race condition / timeout)" {
		t.Fatalf("want timing, got %s", c1)
	}
	c2 := rootCause(0.1, 1.0, 0.4)
	if c2 != "non-deterministic (shared state / external dep)" {
		t.Fatalf("want nondet, got %s", c2)
	}
	c3 := rootCause(0.1, 1.0, 0.1)
	if c3 != "intermittent (resource contention)" {
		t.Fatalf("want intermittent, got %s", c3)
	}
}

func TestSeverityLevels(t *testing.T) {
	if sev := severity(0.4, 10); sev != "CRITICAL" {
		t.Fatalf("want CRITICAL, got %s", sev)
	}
	if sev := severity(0.2, 3); sev != "HIGH" {
		t.Fatalf("want HIGH, got %s", sev)
	}
	if sev := severity(0.05, 10); sev != "MEDIUM" {
		t.Fatalf("want MEDIUM, got %s", sev)
	}
}

func TestDurStats(t *testing.T) {
	a, s := durStats([]float64{2, 4})
	if a != 3.0 {
		t.Fatalf("want avg=3, got %.2f", a)
	}
	if s != 1.0 {
		t.Fatalf("want std=1, got %.2f", s)
	}
}

func TestNoFlakyWhenAllPass(t *testing.T) {
	s := &Store{Records: []Record{
		{Name: "b::T1", Pass: true, Dur: 0.1, Run: "1"},
		{Name: "b::T1", Pass: true, Dur: 0.1, Run: "2"},
		{Name: "b::T1", Pass: true, Dur: 0.1, Run: "3"},
	}}
	if len(analyze(s)) != 0 {
		t.Fatal("want 0 flaky")
	}
}

func TestIngestJunitXML(t *testing.T) {
	dir := t.TempDir()
	storePath = filepath.Join(dir, "data.json")
	xmlData := `<?xml version="1.0"?>
<testsuites><testsuite name="s">
<testcase classname="pkg" name="TestOK" time="0.01"/>
<testcase classname="pkg" name="TestFail" time="0.5">
  <failure message="boom"/>
</testcase>
</testsuite></testsuites>`
	f := filepath.Join(dir, "r.xml")
	os.WriteFile(f, []byte(xmlData), 0644)
	if err := ingest(f, "run1"); err != nil {
		t.Fatal(err)
	}
	st := loadStore()
	if len(st.Records) != 2 {
		t.Fatalf("want 2 records, got %d", len(st.Records))
	}
	if !st.Records[0].Pass {
		t.Fatal("first should pass")
	}
	if st.Records[1].Pass {
		t.Fatal("second should fail")
	}
}
