package web

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// askTemplate is the tutor page template, relative to this package's directory.
const askTemplate = "../../public/templates/ask.gohtml"

// selectOptions returns the chapter <select> values rendered in ask.gohtml, read
// from the template itself so the test cannot drift from the page.
func selectOptions(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(askTemplate)
	if err != nil {
		t.Fatalf("read %s: %v", askTemplate, err)
	}
	var opts []string
	for _, m := range regexp.MustCompile(`<option value="([^"]*)">`).FindAllStringSubmatch(string(b), -1) {
		opts = append(opts, m[1])
	}
	if len(opts) == 0 {
		t.Fatalf("no <option> elements found in %s", askTemplate)
	}
	return opts
}

// Test_chapterPrompts_coverEverySelectOption verifies every dropdown option has
// at least one suggested question with non-empty label and question.
func Test_chapterPrompts_coverEverySelectOption(t *testing.T) {
	for _, opt := range selectOptions(t) {
		prompts, ok := chapterPrompts[opt]
		if !ok || len(prompts) == 0 {
			t.Errorf("chapterPrompts missing entries for option %q", opt)
			continue
		}
		for i, p := range prompts {
			if strings.TrimSpace(p.Label) == "" || strings.TrimSpace(p.Q) == "" {
				t.Errorf("option %q prompt %d has empty Label or Q", opt, i)
			}
		}
	}
}

// Test_selectOptions_coverEveryChapter verifies the dropdown offers "No chapter"
// and every chapter in bookChapters, and nothing that askHandler would reject.
func Test_selectOptions_coverEveryChapter(t *testing.T) {
	opts := selectOptions(t)
	want := []string{""}
	for _, c := range bookChapters {
		want = append(want, strconv.Itoa(c.Number))
	}
	assert.ElementsMatch(t, want, opts)
	for _, o := range opts {
		assert.True(t, validChapter(o), "option %q must pass validChapter", o)
	}
}

// Test_ChapterContext verifies chapter context is produced for a known chapter
// and empty for no chapter.
func Test_ChapterContext(t *testing.T) {
	if got := ChapterContext(""); got != "" {
		t.Errorf("ChapterContext(\"\") = %q, want empty", got)
	}
	got := ChapterContext("5")
	if got == "" || !strings.Contains(got, "Chapter 5") || !strings.Contains(got, "Functions") {
		t.Errorf("ChapterContext(\"5\") = %q, want it to mention Chapter 5 / Functions", got)
	}
	if got := ChapterContext("99"); got != "" {
		t.Errorf("ChapterContext(\"99\") = %q, want empty for unknown chapter", got)
	}
}
