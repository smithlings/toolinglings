package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithlings/toolinglings/internal/kit"
	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }

func TestTexts(t *testing.T) { kittest.Blocks(t, "", 6) }

// TestUnreadablePage is not one of the wrong answers in testdata/wrong, because
// root can read every page.
func TestUnreadablePage(t *testing.T) {
	if !canHide() {
		t.Skip("every file can be read here")
	}
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := &kit.C{Root: root, Unit: filepath.Join(root, "units", "05_no_news"), Dir: filepath.Join("testdata", "quiet_grep"), Out: &out}
	if status := kit.Do(c, check); status != kit.NotYet || strings.Count(out.String(), "not yet") != 1 || !strings.Contains(out.String(), "not yet  a page cannot be read") {
		t.Errorf("status %d:\n%s", status, out.String())
	}
}
