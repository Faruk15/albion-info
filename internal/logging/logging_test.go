package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigureWritesStructuredTextLogs(t *testing.T) {
	var buf bytes.Buffer
	logger := Configure(&buf, slog.LevelInfo)

	logger.Info("application_started", "flow", "startup", "component", "test")

	got := buf.String()
	for _, want := range []string{"level=INFO", "msg=application_started", "flow=startup", "component=test"} {
		if !strings.Contains(got, want) {
			t.Fatalf("log output missing %q: %s", want, got)
		}
	}
}

func TestConfigureRespectsLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := Configure(&buf, slog.LevelInfo)

	logger.Debug("hidden_debug", "flow", "test")
	logger.Info("visible_info", "flow", "test")

	got := buf.String()
	if strings.Contains(got, "hidden_debug") {
		t.Fatalf("debug log should be filtered at info level: %s", got)
	}
	if !strings.Contains(got, "visible_info") {
		t.Fatalf("info log missing: %s", got)
	}
}
