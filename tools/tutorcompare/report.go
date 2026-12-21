package main

import (
	"fmt"
	"html/template"
	"io"
	"text/tabwriter"
	"time"
)

// armSummary is one arm's totals over every question.
type armSummary struct {
	Name                            string
	OK, Errors, MaxTokens, Refusals int
	MeanLatency, MaxLatency         time.Duration
	MeanIn, MeanOut, MeanThinking   int64
	TotalCost                       float64
	// PerThousand projects TotalCost to 1,000 successful calls (cache misses).
	PerThousand float64
}

// summarize totals each arm's results. Means and PerThousand cover successful
// calls only; a failed call has no tokens or cost.
func summarize(arms []arm, rows []row) []armSummary {
	sums := make([]armSummary, len(arms))
	for j, a := range arms {
		s := armSummary{Name: a.Name}
		var lat time.Duration
		var in, out, thinking int64
		for _, r := range rows {
			res := r.Results[j]
			if res.Err != "" {
				s.Errors++
				continue
			}
			s.OK++
			switch res.Stop {
			case "max_tokens":
				s.MaxTokens++
			case "refusal":
				s.Refusals++
			}
			lat += res.Latency
			s.MaxLatency = max(s.MaxLatency, res.Latency)
			in += res.In
			out += res.Out
			thinking += res.Thinking
			s.TotalCost += res.Cost
		}
		if s.OK > 0 {
			k := int64(s.OK)
			s.MeanLatency = lat / time.Duration(k)
			s.MeanIn, s.MeanOut, s.MeanThinking = in/k, out/k, thinking/k
			s.PerThousand = s.TotalCost / float64(s.OK) * 1000
		}
		sums[j] = s
	}
	return sums
}

// printSummary writes the per-arm totals as an aligned text table.
func printSummary(w io.Writer, sums []armSummary) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Arm\tOK\tErrors\tHit max_tokens\tRefusals\tMean latency\tMax latency\tMean in\tMean out\tMean thinking\tTotal cost\tPer 1,000 calls")
	for _, s := range sums {
		_, _ = fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%.1fs\t%.1fs\t%d\t%d\t%d\t$%.4f\t$%.2f\n",
			s.Name, s.OK, s.Errors, s.MaxTokens, s.Refusals,
			s.MeanLatency.Seconds(), s.MaxLatency.Seconds(),
			s.MeanIn, s.MeanOut, s.MeanThinking, s.TotalCost, s.PerThousand)
	}
	_ = tw.Flush()
}

// report is everything the HTML template shows.
type report struct {
	When      string
	Project   string
	Arms      []arm
	Summaries []armSummary
	Rows      []row
}

var reportTmpl = template.Must(template.New("report").Funcs(template.FuncMap{
	"secs":   func(d time.Duration) string { return fmt.Sprintf("%.1fs", d.Seconds()) },
	"dollar": func(f float64, prec int) string { return fmt.Sprintf("$%.*f", prec, f) },
}).Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Tutor model comparison</title>
<style>
body { font-family: Helvetica, Arial, sans-serif; margin: 24px; color: #111; }
table { border-collapse: collapse; width: 100%; table-layout: fixed; margin-bottom: 8px; }
th, td { border: 1px solid #ccc; padding: 8px; vertical-align: top; text-align: left; }
th { background: #f4f4f4; }
td.num { text-align: right; }
pre { white-space: pre-wrap; overflow-wrap: anywhere; font-family: "JetBrains Mono", Menlo, monospace; font-size: 12px; margin: 0; }
.meta { color: #555; font-size: 12px; margin-bottom: 6px; }
.warn { color: #b00020; font-weight: bold; }
h2 { font-size: 16px; margin-top: 32px; }
</style>
</head>
<body>
<h1>Tutor model comparison</h1>
<p>{{.When}} · {{len .Rows}} questions from <code>tutor_cache</code> in project {{.Project}}, newest first.</p>
<h2>Summary</h2>
<table>
<tr><th>Arm</th><th>OK</th><th>Errors</th><th>Hit max_tokens</th><th>Refusals</th><th>Mean latency</th><th>Max latency</th><th>Mean in</th><th>Mean out</th><th>Mean thinking</th><th>Total cost</th><th>Per 1,000 calls</th></tr>
{{range .Summaries}}<tr><td>{{.Name}}</td><td class="num">{{.OK}}</td><td class="num">{{.Errors}}</td><td class="num">{{.MaxTokens}}</td><td class="num">{{.Refusals}}</td><td class="num">{{secs .MeanLatency}}</td><td class="num">{{secs .MaxLatency}}</td><td class="num">{{.MeanIn}}</td><td class="num">{{.MeanOut}}</td><td class="num">{{.MeanThinking}}</td><td class="num">{{dollar .TotalCost 4}}</td><td class="num">{{dollar .PerThousand 2}}</td></tr>
{{end}}</table>
<p class="meta">Output tokens include thinking tokens, which are billed as output. Settings per arm: {{range $i, $a := .Arms}}{{if $i}}; {{end}}{{$a.Name}}: {{$a.Model}}, max_tokens {{$a.MaxTokens}}{{if $a.Effort}}, adaptive thinking, effort {{$a.Effort}}{{end}}{{end}}.</p>
{{range .Rows}}
<h2>{{.N}}. {{.Question}}</h2>
<p class="meta">Chapter: {{if .Chapter}}{{.Chapter}}{{else}}none{{end}}</p>
<table>
<tr>{{range $.Arms}}<th>{{.Name}}</th>{{end}}</tr>
<tr>{{range .Results}}<td>
<div class="meta">{{if .Err}}<span class="warn">error: {{.Err}}</span>{{else}}{{if eq .Stop "end_turn"}}{{.Stop}}{{else}}<span class="warn">{{.Stop}}</span>{{end}} · {{.In}} in / {{.Out}} out{{if .Thinking}} ({{.Thinking}} thinking){{end}} · {{secs .Latency}} · {{dollar .Cost 5}}{{end}}</div>
<pre>{{.Answer}}</pre>
</td>{{end}}</tr>
</table>
{{end}}
</body>
</html>
`))

// writeReport renders r as a self-contained HTML page. html/template escapes
// questions and answers, which come from users and the model.
func writeReport(w io.Writer, r report) error {
	if err := reportTmpl.Execute(w, r); err != nil {
		return fmt.Errorf("render report: %w", err)
	}
	return nil
}
