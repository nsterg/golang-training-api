package handler

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func runSafe(logger *log.Logger, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			logger.Printf("panic recovered: %v", r)
		}
	}()

	go fn()
}

func TestRunSafe_RecoversPanic(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	runSafe(logger, func() {
		panic("boom")
	})

	logged := buf.String()
	if !strings.Contains(logged, "panic recovered: boom") {
		t.Fatalf("expected recovered panic to be logged, got: %q", logged)
	}
}
