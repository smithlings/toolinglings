package main

import (
	"testing"

	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }

func TestTexts(t *testing.T) { kittest.Blocks(t, "", 2, "git-cliff") }
