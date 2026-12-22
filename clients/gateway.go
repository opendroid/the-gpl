// Package clients aggregates all external API clients used by the-gpl.
package clients

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
)

//go:embed prompt.md
var systemPrompt string

// Gateway all external API calls made by the-gpl. A caller sets only the
// clients it uses; the others may be nil.
type Gateway struct {
	Dialogflow DialogflowBot
	Anthropic  AnthropicClient
	Wiki       WikiSearcher
	Play       GoPlayground
}

// NewGateway returns a new instance of Gateway
func NewGateway(dialogflow DialogflowBot, anthropic AnthropicClient, wiki WikiSearcher, play GoPlayground) *Gateway {
	return &Gateway{Dialogflow: dialogflow, Anthropic: anthropic, Wiki: wiki, Play: play}
}

// errNoWiki is Search's error when the Gateway has no Wikipedia client.
var errNoWiki = errors.New("clients: the gateway has no Wikipedia client")

// errNoPlay is Run's error when the Gateway has no Go Playground client.
var errNoPlay = errors.New("clients: the gateway has no Go Playground client")

// Run sends src to the Gateway's Go Playground client, which builds and runs it
// on the Playground.
func (g *Gateway) Run(ctx context.Context, src string) (PlayResult, error) {
	if g.Play == nil {
		return PlayResult{}, errNoPlay
	}
	return g.Play.Run(ctx, src)
}

// Search sends query to the Gateway's Wikipedia client and returns the articles
// it found, best match first.
func (g *Gateway) Search(ctx context.Context, query string) ([]WikiResult, error) {
	if g.Wiki == nil {
		return nil, errNoWiki
	}
	return g.Wiki.Search(ctx, query)
}

// Ask sends a Go tutor question to Claude via the Gateway's Anthropic client.
// chapterContext is optional additional context (e.g., a chapter README).
func (g *Gateway) Ask(ctx context.Context, question, chapterContext string) (string, error) {
	return g.Anthropic.Ask(ctx, systemPrompt, TutorUserContent(question, chapterContext))
}

// TutorSystemPrompt returns the system prompt the tutor sends with every question.
func TutorSystemPrompt() string { return systemPrompt }

// TutorUserContent builds the user message the tutor sends to the model: the
// question alone, or the question after chapterContext when that is not empty.
// Gateway.Ask and offline tools such as tools/tutorcompare share it, so they
// send the model exactly the same text.
func TutorUserContent(question, chapterContext string) string {
	if chapterContext == "" {
		return question
	}
	return fmt.Sprintf("Chapter context:\n%s\n\nQuestion: %s", chapterContext, question)
}

// Converse sends a message to the Gateway's Dialogflow client and returns the agent's responses.
func (g *Gateway) Converse(s *DialogflowSession, q string) ([]string, error) {
	return g.Dialogflow.Converse(s, q)
}
