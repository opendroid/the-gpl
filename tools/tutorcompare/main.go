// Command tutorcompare replays recent tutor questions from the Firestore answer
// cache against the production request (clients.TutorMessageParams) and a
// baseline, Haiku 4.5 as it ran before #98, and writes the answers, stop
// reasons, tokens, latency and cost side by side to one HTML file.
//
// It is an offline decision aid for model and prompt changes (#96), not part of
// the server. It calls the Anthropic API with the caller's own credentials (the SDK
// reads ANTHROPIC_API_KEY first) and reads Firestore with Application Default
// Credentials. Run it from the repository root, because importing serve/web
// parses public/templates at start-up. With GOOGLE_APPLICATION_CREDENTIALS set
// to a key file that cannot read Firestore, unset it (see CLAUDE.md, "the ADC
// gotcha"):
//
//	env -u GOOGLE_APPLICATION_CREDENTIALS go run ./tools/tutorcompare --n 20
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	sdk "github.com/anthropics/anthropic-sdk-go"

	"github.com/opendroid/the-gpl/clients"
	"github.com/opendroid/the-gpl/serve/web"
)

// arm is one request configuration under test.
type arm struct {
	Name string
	// Build makes the request for one question. Model, MaxTokens and Effort are
	// read from what it builds, for the report.
	Build     func(system, user string) sdk.MessageNewParams
	Model     sdk.Model
	MaxTokens int64
	Effort    sdk.OutputConfigEffort
	// InPerM and OutPerM are list prices in USD per million tokens.
	InPerM, OutPerM float64
}

// listPrices are Anthropic list prices in USD per million input and output
// tokens, as of 2026-11-03. Haiku 5.5's are for prompts up to 100K tokens; the
// tutor's are under 1K.
var listPrices = map[sdk.Model][2]float64{
	sdk.ModelClaudeHaiku4_5: {1.00, 5.00},
	sdk.ModelClaudeHaiku5_5: {0.10, 0.50},
}

// newArm describes the requests build makes. It panics when the model has no
// list price, so changing clients.TutorModel without adding its price fails
// this package's tests instead of reporting a cost of zero.
func newArm(name string, build func(system, user string) sdk.MessageNewParams) arm {
	p := build("", "")
	price, ok := listPrices[p.Model]
	if !ok {
		panic(fmt.Sprintf("tutorcompare: no list price for model %q", p.Model))
	}
	return arm{
		Name: name, Build: build,
		Model: p.Model, MaxTokens: p.MaxTokens, Effort: p.OutputConfig.Effort,
		InPerM: price[0], OutPerM: price[1],
	}
}

// arms are the configurations compared: exactly what production sends, and
// Haiku 4.5 as it ran before the switch (#98) as a baseline.
var arms = []arm{
	newArm("Production", clients.TutorMessageParams),
	newArm("Haiku 4.5 (before #98)", haiku45Params),
}

// haiku45Params is the request production sent before #98: Haiku 4.5, no
// thinking, max_tokens 1024. Haiku 4.5 rejects the effort parameter.
func haiku45Params(system, user string) sdk.MessageNewParams {
	return sdk.MessageNewParams{
		Model:     sdk.ModelClaudeHaiku4_5,
		MaxTokens: 1024,
		System:    []sdk.TextBlockParam{{Text: system}},
		Messages:  []sdk.MessageParam{sdk.NewUserMessage(sdk.NewTextBlock(user))},
	}
}

// boundInputTokens is a generous per-call input size used only for the
// worst-case spend printed before any call. The system prompt, chapter context
// and a 500-character question come to well under this.
const boundInputTokens = 2000

// callTimeout bounds one model call, retries included.
const callTimeout = 2 * time.Minute

// cost returns the USD cost of a call with the given token counts.
func (a arm) cost(in, out int64) float64 {
	return float64(in)*a.InPerM/1e6 + float64(out)*a.OutPerM/1e6
}

// result is one arm's answer to one question.
type result struct {
	Answer   string
	Stop     string
	In, Out  int64
	Thinking int64
	Latency  time.Duration
	Cost     float64
	Err      string
}

// row is one question and every arm's result for it, in arms order.
type row struct {
	N        int
	Question string
	Chapter  string
	Results  []result
}

func main() {
	n := flag.Int("n", 20, "number of most recent cached questions to replay")
	project := flag.String("project", envOr("GOOGLE_CLOUD_PROJECT", "the-gpl"), "GCP project that holds the tutor_cache collection")
	out := flag.String("out", "tutor-compare.html", "HTML report to write")
	flag.Parse()

	if err := run(context.Background(), *n, *project, *out); err != nil {
		slog.Error("tutorcompare failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, n int, project, outPath string) error {
	if n < 1 {
		return errors.New("--n must be at least 1")
	}
	fs, err := firestore.NewClient(ctx, project)
	if err != nil {
		return fmt.Errorf("firestore client for project %s: %w", project, err)
	}
	defer func() { _ = fs.Close() }()

	qs, err := clients.RecentCachedQuestions(ctx, fs, n)
	if err != nil {
		return err
	}
	if len(qs) == 0 {
		return fmt.Errorf("no cached questions in tutor_cache (project %s)", project)
	}
	if len(qs) < n {
		slog.Warn("fewer cached questions than requested", "requested", n, "found", len(qs))
	}
	fmt.Printf("Replaying %d questions on %d arms (%d calls). Worst case if every answer hits max_tokens: $%.4f\n",
		len(qs), len(arms), len(qs)*len(arms), worstCase(len(qs)))

	client := sdk.NewClient()
	system := clients.TutorSystemPrompt()
	rows := make([]row, len(qs))
	for i, q := range qs {
		user := clients.TutorUserContent(q.Question, web.ChapterContext(q.Chapter))
		rows[i] = row{N: i + 1, Question: q.Question, Chapter: q.Chapter, Results: make([]result, len(arms))}
		// The arms answer each question at the same time, so they see the same
		// network and service conditions; questions run one after another.
		var wg sync.WaitGroup
		for j, a := range arms {
			wg.Add(1)
			go func() {
				defer wg.Done()
				rows[i].Results[j] = ask(ctx, client, a, system, user)
			}()
		}
		wg.Wait()
		slog.Info("question done", "n", i+1, "of", len(qs))
	}

	sums := summarize(arms, rows)
	printSummary(os.Stdout, sums)

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	if err := writeReport(f, report{
		When:      time.Now().UTC().Format("2006-01-02 15:04 UTC"),
		Project:   project,
		Arms:      arms,
		Summaries: sums,
		Rows:      rows,
	}); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	fmt.Printf("Report: %s\n", outPath)
	return nil
}

// ask sends one question to one arm and records what came back. Errors are
// kept in the result so one failed call does not end the run.
func ask(ctx context.Context, client sdk.Client, a arm, system, user string) result {
	params := a.Build(system, user)

	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	start := time.Now()
	msg, err := client.Messages.New(ctx, params)
	r := result{Latency: time.Since(start)}
	if err != nil {
		r.Err = err.Error()
		return r
	}
	r.Stop = string(msg.StopReason)
	r.In = msg.Usage.InputTokens
	r.Out = msg.Usage.OutputTokens
	r.Thinking = msg.Usage.OutputTokensDetails.ThinkingTokens
	r.Cost = a.cost(r.In, r.Out)
	r.Answer = clients.AnswerText(msg)
	return r
}

// worstCase is the spend if every call used boundInputTokens of input and hit
// its arm's max_tokens.
func worstCase(questions int) float64 {
	var per float64
	for _, a := range arms {
		per += a.cost(boundInputTokens, a.MaxTokens)
	}
	return per * float64(questions)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
