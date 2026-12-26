package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/smithlings/toolinglings/internal/kit"
	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }

func TestTexts(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("needs Node")
	}
	unit, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	kit.Do(&kit.C{Unit: unit, Out: os.Stderr}, func(c *kit.C) {
		address, stop := registry(c, node, false)
		defer stop()
		t.Setenv("npm_config_registry", address)
		t.Setenv("npm_config_cache", t.TempDir())
		kittest.Blocks(t, "", 5, "node")
	})
}
