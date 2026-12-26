package main

import (
	"os"
	"strings"
	"testing"
)

func TestTheFileIsTrue(t *testing.T) {
	file, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(file)) != strings.TrimSpace(describe()) {
		t.Error("openapi.json and the server differ")
	}
}
