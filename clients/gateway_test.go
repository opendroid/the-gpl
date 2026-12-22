package clients_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/opendroid/the-gpl/clients"
	clientsMock "github.com/opendroid/the-gpl/mocks/clients"
)

// TestGateway_Ask_Success tests a plain question with no chapter context.
func TestGateway_Ask_Success(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	mockClient := clientsMock.NewMockAnthropicClient(mockCtrl)
	mockClient.EXPECT().
		Ask(gomock.Any(), gomock.Any(), "What is a goroutine?").
		Return("A goroutine is a lightweight thread.", nil).
		Times(1)

	gw := clients.NewGateway(nil, mockClient, nil, nil)
	answer, err := gw.Ask(context.Background(), "What is a goroutine?", "")
	assert.NoError(t, err)
	assert.Equal(t, "A goroutine is a lightweight thread.", answer)
}

// TestGateway_Ask_ChapterContext tests that chapter context is folded into the
// user content sent to the client.
func TestGateway_Ask_ChapterContext(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	mockClient := clientsMock.NewMockAnthropicClient(mockCtrl)
	mockClient.EXPECT().
		Ask(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ interface{}, _ string, userContent string) (string, error) {
			assert.True(t, strings.Contains(userContent, "Chapter context:"))
			assert.True(t, strings.Contains(userContent, "package chapter5"))
			assert.True(t, strings.Contains(userContent, "How does HTML traversal work?"))
			return "It walks the DOM tree.", nil
		}).
		Times(1)

	gw := clients.NewGateway(nil, mockClient, nil, nil)
	answer, err := gw.Ask(context.Background(), "How does HTML traversal work?", "package chapter5")
	assert.NoError(t, err)
	assert.Equal(t, "It walks the DOM tree.", answer)
}

// TestGateway_Ask_Error tests that client errors propagate to the caller.
func TestGateway_Ask_Error(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	mockClient := clientsMock.NewMockAnthropicClient(mockCtrl)
	mockClient.EXPECT().
		Ask(gomock.Any(), gomock.Any(), gomock.Any()).
		Return("", fmt.Errorf("claude API error: rate limited")).
		Times(1)

	gw := clients.NewGateway(nil, mockClient, nil, nil)
	answer, err := gw.Ask(context.Background(), "What is a goroutine?", "")
	assert.Error(t, err)
	assert.Equal(t, "", answer)
}

// TestGateway_Converse_Success tests a Dialogflow conversation via the Gateway.
func TestGateway_Converse_Success(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	mockBot := clientsMock.NewMockDialogflowBot(mockCtrl)
	mockBot.EXPECT().
		Converse(gomock.Any(), "hello").
		Return([]string{"hi there"}, nil).
		Times(1)

	gw := clients.NewGateway(mockBot, nil, nil, nil)
	s := clients.NewDialogflowSession(clients.DialogflowDraft, "test-project")
	responses, err := gw.Converse(s, "hello")
	assert.NoError(t, err)
	assert.Equal(t, []string{"hi there"}, responses)
}

// TestTutorUserContent pins the user message format: the bare question without
// chapter context, and the context-then-question layout with it.
func TestTutorUserContent(t *testing.T) {
	assert.Equal(t, "What is a nil map?", clients.TutorUserContent("What is a nil map?", ""))
	assert.Equal(t,
		"Chapter context:\nChapter 4\n\nQuestion: What is a nil map?",
		clients.TutorUserContent("What is a nil map?", "Chapter 4"))
}

// TestGateway_Ask_SendsSharedPromptAndContent checks that Gateway.Ask sends
// exactly TutorSystemPrompt and TutorUserContent, which offline tools replay.
func TestGateway_Ask_SendsSharedPromptAndContent(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	assert.NotEmpty(t, clients.TutorSystemPrompt())
	mockClient := clientsMock.NewMockAnthropicClient(mockCtrl)
	mockClient.EXPECT().
		Ask(gomock.Any(), clients.TutorSystemPrompt(), clients.TutorUserContent("q", "ctx")).
		Return("a", nil).
		Times(1)

	_, err := clients.NewGateway(nil, mockClient, nil, nil).Ask(context.Background(), "q", "ctx")
	assert.NoError(t, err)
}

// TestGateway_Search: the Gateway passes the search to its Wikipedia client
// and returns what it found.
func TestGateway_Search(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	wiki := clientsMock.NewMockWikiSearcher(mockCtrl)
	want := []clients.WikiResult{{Title: "Coroutine", URL: "https://en.wikipedia.org/wiki/Coroutine"}}
	wiki.EXPECT().Search(gomock.Any(), "goroutine").Return(want, nil).Times(1)

	got, err := clients.NewGateway(nil, nil, wiki, nil).Search(context.Background(), "goroutine")

	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

// TestGateway_Search_noClient: a Gateway made without a Wikipedia client
// returns an error rather than panicking.
func TestGateway_Search_noClient(t *testing.T) {
	_, err := clients.NewGateway(nil, nil, nil, nil).Search(context.Background(), "goroutine")
	assert.ErrorContains(t, err, "no Wikipedia client")
}

// TestGateway_Run: Run hands the program to the Gateway's Playground client
// and returns its result.
func TestGateway_Run(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	play := clientsMock.NewMockGoPlayground(mockCtrl)
	want := clients.PlayResult{Events: []clients.PlayEvent{{Message: "hi\n", Kind: "stdout"}}}
	play.EXPECT().Run(gomock.Any(), "package main").Return(want, nil).Times(1)

	got, err := clients.NewGateway(nil, nil, nil, play).Run(context.Background(), "package main")

	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

// TestGateway_Run_noClient: a Gateway made without a Playground client returns
// an error rather than panicking.
func TestGateway_Run_noClient(t *testing.T) {
	_, err := clients.NewGateway(nil, nil, nil, nil).Run(context.Background(), "package main")
	assert.ErrorContains(t, err, "no Go Playground client")
}
