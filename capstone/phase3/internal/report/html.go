package report

import (
	"bytes"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ablens/internal/result"
)

type HTML struct{}

func (HTML) Name() string { return "html" }

func (HTML) Write(dir string, res *result.Result) (string, error) {
	page, err := RenderHTML(res)
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "report.html")
	return p, os.WriteFile(p, page, 0o644)
}

type barView struct {
	Label  string
	X1, X2 float64
	Text   string
	Class  string
}

type metricView struct {
	Metric, Kind        string
	Control, Treatment  result.VariantSummary
	Lift, TestLine      string
	TestError           string
	Significant         bool
	HasTest             bool
	Bars                []barView
	ZeroX               float64
	ChartHeight, ChartW int
}

type kv struct {
	Key   string
	Value string
}

type pageView struct {
	Res          *result.Result
	VerdictClass string
	Quality      []kv
	Reasons      []kv
	SRMClass     string
	SRMText      string
	Metrics      []metricView
	Timings      []kv
}

const chartW = 560

func verdictClass(v string) string {
	switch v {
	case "SHIP":
		return "ship"
	case "DO NOT SHIP":
		return "noship"
	case "INVALID DATA":
		return "invalid"
	}
	return "inconclusive"
}

func buildMetricView(m result.MetricResult, alpha float64) metricView {
	mv := metricView{Metric: m.Metric, Kind: m.Kind, Control: m.Control, Treatment: m.Treatment, TestError: m.TestError, ChartW: chartW}
	mv.Lift = fmt.Sprintf("%.6g", m.AbsLift)
	if m.RelLift != nil {
		mv.Lift += fmt.Sprintf(" (relative %s)", pct(*m.RelLift))
	}
	type span struct {
		label, class string
		lo, hi       float64
	}
	var spans []span
	if m.Test != nil {
		t := m.Test
		mv.HasTest = true
		mv.Significant = t.Significant
		mv.TestLine = fmt.Sprintf("%s: statistic %.4f, %s (%s at alpha %.3g)", t.Name, t.Statistic, result.FormatP(t.PValue), sig(t.Significant), alpha)
		spans = append(spans, span{fmt.Sprintf("Analytic %.0f%% CI", (1-alpha)*100), "analytic", t.CILow, t.CIHigh})
	}
	if m.Bootstrap != nil {
		spans = append(spans, span{fmt.Sprintf("Bootstrap %.0f%% CI", (1-alpha)*100), "boot", m.Bootstrap.CILow, m.Bootstrap.CIHigh})
	}
	if len(spans) == 0 {
		return mv
	}
	lo, hi := 0.0, 0.0
	for _, s := range spans {
		lo, hi = math.Min(lo, s.lo), math.Max(hi, s.hi)
	}
	pad := (hi - lo) * 0.1
	if pad == 0 {
		pad = 1
	}
	lo, hi = lo-pad, hi+pad
	x := func(v float64) float64 { return 10 + (v-lo)/(hi-lo)*float64(chartW-20) }
	mv.ZeroX = x(0)
	for _, s := range spans {
		mv.Bars = append(mv.Bars, barView{Label: s.label, Class: s.class, X1: x(s.lo), X2: x(s.hi), Text: fmt.Sprintf("[%.4g, %.4g]", s.lo, s.hi)})
	}
	mv.ChartHeight = 30 + 34*len(spans)
	return mv
}

func RenderHTML(res *result.Result) ([]byte, error) {
	q := res.Quality
	pv := pageView{Res: res, VerdictClass: verdictClass(res.Verdict)}
	pv.Quality = []kv{
		{"Rows read", fmt.Sprint(q.TotalRows)},
		{"Valid rows analysed", fmt.Sprint(q.ValidRows)},
		{"Malformed rows", fmt.Sprint(q.MalformedRows)},
		{"Unknown-variant rows", fmt.Sprint(q.UnknownVariant)},
		{"Duplicate event rows removed", fmt.Sprint(q.DuplicateEvents)},
		{"Users seen in both variants (excluded)", fmt.Sprintf("%d (%d rows)", q.CrossVariantUsers, q.CrossVariantRows)},
	}
	pv.SRMClass = "pass"
	if q.SRM.Flagged {
		pv.SRMClass = "fail"
	}
	pv.SRMText = fmt.Sprintf("observed %d / %d, expected %.0f / %.0f, chi-square %.3f, %s",
		q.SRM.Observed[0], q.SRM.Observed[1], q.SRM.Expected[0], q.SRM.Expected[1], q.SRM.ChiSquare, result.FormatP(q.SRM.PValue))
	keys := make([]string, 0, len(q.MalformedReasons))
	for k := range q.MalformedReasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		pv.Reasons = append(pv.Reasons, kv{k, fmt.Sprint(q.MalformedReasons[k])})
	}
	for _, m := range res.Metrics {
		pv.Metrics = append(pv.Metrics, buildMetricView(m, res.Alpha))
	}
	tk := make([]string, 0, len(res.Timings))
	for k := range res.Timings {
		tk = append(tk, k)
	}
	sort.Strings(tk)
	for _, k := range tk {
		pv.Timings = append(pv.Timings, kv{strings.ReplaceAll(k, "_", " "), fmt.Sprintf("%.3f s", res.Timings[k])})
	}
	var buf bytes.Buffer
	if err := htmlTemplate.Execute(&buf, pv); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var htmlTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"add": func(a, b int) int { return a + b },
	"mul": func(a, b int) int { return a * b },
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>A/B Experiment Report: {{.Res.Experiment}}</title>
<style>
:root{--bg:#fff;--fg:#1b1f24;--muted:#5b6670;--line:#d8dee4;--card:#f6f8fa;--ship:#1a7f37;--noship:#cf222e;--inconclusive:#9a6700;--invalid:#8250df;--ci:#0969da;--boot:#bf3989}
@media (prefers-color-scheme:dark){:root{--bg:#0d1117;--fg:#e6edf3;--muted:#8b949e;--line:#30363d;--card:#161b22;--ship:#3fb950;--noship:#f85149;--inconclusive:#d29922;--invalid:#a371f7;--ci:#58a6ff;--boot:#db61a2}}
body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
main{max-width:860px;margin:0 auto;padding:24px 16px 48px}
h1{font-size:1.6rem;margin:0 0 16px}h2{font-size:1.2rem;margin:32px 0 8px}h3{font-size:1.05rem;margin:0 0 8px}
.verdict{border-left:6px solid var(--invalid);background:var(--card);padding:12px 16px;border-radius:6px}
.verdict strong{font-size:1.25rem}
.ship{border-color:var(--ship)}.noship{border-color:var(--noship)}.inconclusive{border-color:var(--inconclusive)}.invalid{border-color:var(--invalid)}
table{border-collapse:collapse;width:100%;margin:8px 0}th,td{text-align:left;padding:6px 10px;border-bottom:1px solid var(--line)}
th{color:var(--muted);font-weight:600}td.num,th.num{text-align:right;font-variant-numeric:tabular-nums}
.card{background:var(--card);border:1px solid var(--line);border-radius:8px;padding:12px 16px;margin:12px 0}
.pass{color:var(--ship);font-weight:600}.fail{color:var(--noship);font-weight:600}
.muted{color:var(--muted)}ul{margin:4px 0;padding-left:20px}
svg text{fill:var(--fg);font-size:11px;paint-order:stroke;stroke:var(--card);stroke-width:4px;stroke-linejoin:round}svg .axis{stroke:var(--muted);stroke-dasharray:3 3}
.analytic{stroke:var(--ci)}.boot{stroke:var(--boot)}svg line.bar{stroke-width:6;stroke-linecap:round}
</style>
</head>
<body>
<main>
<h1>A/B Experiment Report: {{.Res.Experiment}}</h1>
<div class="verdict {{.VerdictClass}}"><strong>{{.Res.Verdict}}</strong><br>{{.Res.VerdictReason}}</div>

<h2>Data quality</h2>
<table>
<tbody>
{{range .Quality}}<tr><td>{{.Key}}</td><td class="num">{{.Value}}</td></tr>
{{end}}<tr><td>Sample ratio check</td><td class="num"><span class="{{.SRMClass}}">{{if eq .SRMClass "fail"}}FAIL{{else}}pass{{end}}</span>: {{.SRMText}}</td></tr>
</tbody>
</table>
{{if .Reasons}}<p class="muted">Malformed row reasons:</p>
<ul>{{range .Reasons}}<li>{{.Key}}: {{.Value}}</li>{{end}}</ul>{{end}}

<h2>Results</h2>
{{range .Metrics}}<div class="card">
<h3>{{.Metric}} <span class="muted">({{.Kind}})</span></h3>
<table>
<thead><tr><th>Variant</th><th class="num">n</th><th class="num">Mean</th></tr></thead>
<tbody>
<tr><td>{{.Control.Name}}</td><td class="num">{{.Control.N}}</td><td class="num">{{printf "%.6g" .Control.Mean}}</td></tr>
<tr><td>{{.Treatment.Name}}</td><td class="num">{{.Treatment.N}}</td><td class="num">{{printf "%.6g" .Treatment.Mean}}</td></tr>
</tbody>
</table>
<p>Absolute lift: <strong>{{.Lift}}</strong></p>
{{if .HasTest}}<p>{{.TestLine}}</p>{{else}}<p class="muted">Test not run: {{.TestError}}</p>{{end}}
{{if .Bars}}<svg role="img" aria-label="Confidence intervals for the difference in {{.Metric}}" viewBox="0 0 {{.ChartW}} {{.ChartHeight}}" width="100%" style="max-width:{{.ChartW}}px">
<line class="axis" x1="{{printf "%.1f" .ZeroX}}" y1="6" x2="{{printf "%.1f" .ZeroX}}" y2="{{.ChartHeight}}"/>
<text x="{{printf "%.1f" .ZeroX}}" y="{{.ChartHeight}}" text-anchor="middle" dy="-2">0</text>
{{range $i, $b := .Bars}}<g transform="translate(0,{{printf "%d" (add 22 (mul $i 34))}})">
<text x="10" y="-8">{{$b.Label}} {{$b.Text}}</text>
<line class="bar {{$b.Class}}" x1="{{printf "%.1f" $b.X1}}" y1="4" x2="{{printf "%.1f" $b.X2}}" y2="4"/>
</g>{{end}}
</svg>{{end}}
</div>
{{end}}
<h2>Timings</h2>
<ul>{{range .Timings}}<li>{{.Key}}: {{.Value}}</li>{{end}}</ul>
</main>
</body>
</html>
`))
