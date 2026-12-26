package main

import (
	"testing"

	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswersGo(t *testing.T)         { kittest.Answers(t, check, "go") }
func TestAnswersTypeScript(t *testing.T) { kittest.Answers(t, check, "typescript") }
func TestAnswersPython(t *testing.T)     { kittest.Answers(t, check, "python") }

func TestTexts(t *testing.T) { kittest.Blocks(t, "go", 2) }
