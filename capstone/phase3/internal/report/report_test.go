package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ablens/internal/result"
	"ablens/internal/stats"
)

func sample() *result.Result {
	rel := 0.1
	return &result.Result{
		Experiment: "demo", Alpha: 0.05, Verdict: "SHIP", VerdictReason: "improved",
		Quality: result.Quality{
			TotalRows: 100, ValidRows: 90, MalformedRows: 5, DuplicateEvents: 3,
			MalformedReasons: map[string]int{"invalid revenue": 5},
			SRM:              result.SRM{Observed: [2]int{45, 45}, Expected: [2]float64{45, 45}, PValue: 1},
		},
		Metrics: []result.MetricResult{{
			Metric: "converted", Kind: "binary", AbsLift: 0.01, RelLift: &rel,
			Control:   result.VariantSummary{Name: "control", N: 45, Mean: 0.1},
			Treatment: result.VariantSummary{Name: "treatment", N: 45, Mean: 0.11},
			Test:      &stats.TestResult{Name: "two-proportion z-test", PValue: 0.01, Significant: true, CILow: 0.002, CIHigh: 0.018},
			Bootstrap: &result.Bootstrap{Iterations: 100, Workers: 2, CILow: 0.001, CIHigh: 0.02},
		}, {
			Metric: "revenue", Kind: "continuous", TestError: "zero variance: test is undefined",
		}},
		Timings: map[string]float64{"total": 1.5},
	}
}

func TestWriteAllProducesValidFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "out")
	paths, err := WriteAll(dir, sample())
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 {
		t.Fatalf("paths: %v", paths)
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var back result.Result
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("report.json is not valid JSON: %v", err)
	}
	if back.Verdict != "SHIP" || back.Quality.DuplicateEvents != 3 || back.Metrics[0].Test.PValue != 0.01 {
		t.Errorf("round trip mismatch: %+v", back)
	}
}

func TestMarkdownContent(t *testing.T) {
	md := RenderMarkdown(sample())
	for _, want := range []string{
		"# A/B Experiment Report: demo", "**Verdict: SHIP**", "Duplicate event rows removed | 3",
		"invalid revenue: 5", "two-proportion z-test", "Bootstrap 95% CI (100 resamples, 2 workers)",
		"Test not run: zero variance", "relative 10.00%", "total: 1.500",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
	s := sample()
	s.Quality.SRM.Flagged = true
	if !strings.Contains(RenderMarkdown(s), "FAIL") {
		t.Error("SRM failure not shown")
	}
}

func TestReporterNames(t *testing.T) {
	names := []string{}
	for _, r := range All() {
		names = append(names, r.Name())
	}
	if strings.Join(names, ",") != "json,markdown,html" {
		t.Errorf("names: %v", names)
	}
}

func TestHTMLContentAndEscaping(t *testing.T) {
	s := sample()
	s.Experiment = "<script>alert(1)</script>"
	page, err := RenderHTML(s)
	if err != nil {
		t.Fatal(err)
	}
	h := string(page)
	if strings.Contains(h, "<script>alert(1)</script>") || !strings.Contains(h, "&lt;script&gt;") {
		t.Error("experiment name must be HTML-escaped")
	}
	for _, want := range []string{"<strong>SHIP</strong>", "Duplicate event rows removed", "invalid revenue", "Analytic 95% CI", "Bootstrap 95% CI", "<svg", "Test not run: zero variance"} {
		if !strings.Contains(h, want) {
			t.Errorf("html missing %q", want)
		}
	}
	if strings.Count(h, "<svg") != 1 {
		t.Errorf("only the metric with intervals should draw a chart, got %d", strings.Count(h, "<svg"))
	}
	s.Quality.SRM.Flagged = true
	s.Verdict = "INVALID DATA"
	page, _ = RenderHTML(s)
	if !strings.Contains(string(page), `class="fail"`) || !strings.Contains(string(page), "verdict invalid") {
		t.Error("SRM failure and invalid verdict classes missing")
	}
}

func TestHTMLWrittenToDisk(t *testing.T) {
	dir := t.TempDir()
	p, err := HTML{}.Write(dir, sample())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil || !strings.HasPrefix(string(data), "<!doctype html>") || filepath.Base(p) != "report.html" {
		t.Errorf("unexpected html file: %v %q", err, filepath.Base(p))
	}
}

func TestHTMLChartGeometry(t *testing.T) {
	mv := buildMetricView(sample().Metrics[0], 0.05)
	if len(mv.Bars) != 2 || mv.ZeroX <= 0 {
		t.Fatalf("bars=%d zeroX=%v", len(mv.Bars), mv.ZeroX)
	}
	for _, b := range mv.Bars {
		if b.X1 >= b.X2 || b.X1 < 0 || b.X2 > float64(chartW) {
			t.Errorf("bar out of bounds: %+v", b)
		}
	}
	if len(buildMetricView(sample().Metrics[1], 0.05).Bars) != 0 {
		t.Error("untested metric without bootstrap should have no chart")
	}
}
