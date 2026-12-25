package main

import (
	"testing"

	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }
