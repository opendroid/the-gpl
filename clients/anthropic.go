package clients

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Tutor model settings. TutorMessageParams is the one place they are applied,
// and tools/tutorcompare uses it for its "production" setup, so a comparison
// always tests what the site and CLI send.
const (
	// TutorModel answers tutor questions. It replaced Haiku 4.5 after the
	// 2026-12-21 comparison (#96, #98): about 5x cheaper per call at similar speed.
	TutorModel = sdk.ModelClaudeHaiku5_5
	// TutorEffort is low because Haiku 5.5's default, medium, cut off 4 of 10
	// answers in that comparison and was slower.
	TutorEffort = sdk.OutputConfigEffortLow
	// TutorMaxTokens bounds one answer. Haiku 5.5's thinking tokens count against
	// it, so it is well above the ~1,000 visible tokens of a typical answer.
	TutorMaxTokens = 4096
)

// ErrTruncated reports an answer cut off at TutorMaxTokens. AnthropicClient.Ask
// returns it together with the partial answer, so a caller can show the partial
// answer while knowing not to cache it.
var ErrTruncated = errors.New("answer cut off at the output limit")

// errRefused reports that the model declined to answer.
var errRefused = errors.New("claude declined to answer")

// truncatedNote is appended to a partial answer so the reader knows it stops early.
const truncatedNote = "\n\n*(This answer was cut off at the length limit. A narrower question should get a complete answer.)*"

// AnthropicClient defines methods available to talk to the Anthropic API.
// Generate the mock interface for this.
//
//go:generate go tool mockgen -destination=../mocks/clients/mock_anthropic.go -package=mocks -source=anthropic.go AnthropicClient
type AnthropicClient interface {
	// Ask returns Claude's answer. When the answer is cut off at the output
	// limit it returns the partial answer and an error wrapping ErrTruncated.
	Ask(ctx context.Context, systemPrompt, userContent string) (string, error)
}

// anthropicClient is the real AnthropicClient implementation, backed by the Anthropic SDK.
type anthropicClient struct {
	client sdk.Client
}

// NewAnthropicClient creates an AnthropicClient, resolving the Anthropic API key
// from Google Cloud Secret Manager (when GOOGLE_CLOUD_PROJECT is set) or the
// ANTHROPIC_API_KEY environment variable otherwise.
func NewAnthropicClient(ctx context.Context) (AnthropicClient, error) {
	apiKey, err := getAnthropicAPIKey(ctx)
	if err != nil {
		return nil, err
	}
	return &anthropicClient{client: sdk.NewClient(option.WithAPIKey(apiKey))}, nil
}

// TutorMessageParams builds the request the tutor sends for one question:
// TutorModel with adaptive thinking at TutorEffort, capped at TutorMaxTokens.
func TutorMessageParams(systemPrompt, userContent string) sdk.MessageNewParams {
	return sdk.MessageNewParams{
		Model:        TutorModel,
		MaxTokens:    TutorMaxTokens,
		Thinking:     sdk.ThinkingConfigParamUnion{OfAdaptive: &sdk.ThinkingConfigAdaptiveParam{}},
		OutputConfig: sdk.OutputConfigParam{Effort: TutorEffort},
		System: []sdk.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []sdk.MessageParam{
			sdk.NewUserMessage(sdk.NewTextBlock(userContent)),
		},
	}
}

// AnswerText joins the text blocks of msg. With thinking on, the first content
// block is a thinking block, so reading only Content[0] would lose the answer.
func AnswerText(msg *sdk.Message) string {
	var b strings.Builder
	for _, c := range msg.Content {
		if c.Type == "text" {
			b.WriteString(c.Text)
		}
	}
	return b.String()
}

// Ask sends systemPrompt and userContent to Claude and returns its answer.
// A refusal is an error. An answer cut off at the output limit comes back with
// truncatedNote appended and an error wrapping ErrTruncated.
func (a *anthropicClient) Ask(ctx context.Context, systemPrompt, userContent string) (string, error) {
	msg, err := a.client.Messages.New(ctx, TutorMessageParams(systemPrompt, userContent))
	if err != nil {
		return "", fmt.Errorf("claude API error: %w", err)
	}
	slog.Info("anthropic: answered",
		"model", msg.Model, "stop", msg.StopReason,
		"in", msg.Usage.InputTokens, "out", msg.Usage.OutputTokens,
		"thinking", msg.Usage.OutputTokensDetails.ThinkingTokens)

	text := AnswerText(msg)
	switch msg.StopReason {
	case sdk.StopReasonRefusal:
		return "", errRefused
	case sdk.StopReasonMaxTokens:
		if text == "" {
			return "", fmt.Errorf("%w before any answer text", ErrTruncated)
		}
		return text + truncatedNote, fmt.Errorf("%w (%d output tokens)", ErrTruncated, msg.Usage.OutputTokens)
	}
	if text == "" {
		return "", errors.New("empty response from claude")
	}
	return text, nil
}
