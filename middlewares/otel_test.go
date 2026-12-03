package middlewares

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/embedded"
)

type recordingLogger struct {
	embedded.Logger
	records []log.Record
}

func (l *recordingLogger) Emit(_ context.Context, r log.Record) {
	l.records = append(l.records, r)
}

func (l *recordingLogger) Enabled(context.Context, log.EnabledParameters) bool {
	return true
}

func TestOpenTelemetryWriter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantTags []string
		wantSev  log.Severity
		wantText string
	}{
		{
			name:     "tags and known level",
			input:    `{"level":"warn","message":"hello","name":"svc","timestamp":"2026-12-03T09:00:00.000Z","tags":["a","b"]}`,
			wantTags: []string{"a", "b"},
			wantSev:  log.SeverityWarn,
			wantText: "warn",
		},
		{
			name:     "no tags and unknown level",
			input:    `{"level":"trace","message":"hello","name":"svc","timestamp":"2026-12-03T09:00:00.000Z"}`,
			wantTags: []string{},
			wantSev:  log.SeverityDebug,
			wantText: "debug",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := &recordingLogger{}
			w := OpenTelemetryWriter{ctx: context.Background(), logger: logger}

			n, err := w.Write([]byte(tt.input))
			if err != nil {
				t.Fatalf("Write returned error: %v", err)
			}
			if n != len(tt.input) {
				t.Errorf("Write returned n=%d, want %d", n, len(tt.input))
			}
			if len(logger.records) != 1 {
				t.Fatalf("got %d records, want 1", len(logger.records))
			}

			r := logger.records[0]
			if r.EventName() != "svc" {
				t.Errorf("EventName = %q, want %q", r.EventName(), "svc")
			}
			if r.Severity() != tt.wantSev {
				t.Errorf("Severity = %v, want %v", r.Severity(), tt.wantSev)
			}
			if r.SeverityText() != tt.wantText {
				t.Errorf("SeverityText = %q, want %q", r.SeverityText(), tt.wantText)
			}
			if r.Body().Type() != attribute.STRING || r.Body().AsString() == "" {
				t.Errorf("Body = %v, want non-empty string", r.Body())
			}

			var gotTags []string
			found := false
			r.WalkAttributes(func(kv attribute.KeyValue) bool {
				if kv.Key == "tags" {
					found = true
					gotTags = kv.Value.AsStringSlice()
				}
				return true
			})
			if !found {
				t.Fatal("tags attribute missing")
			}
			if len(gotTags) != len(tt.wantTags) {
				t.Fatalf("tags = %v, want %v", gotTags, tt.wantTags)
			}
			for i := range gotTags {
				if gotTags[i] != tt.wantTags[i] {
					t.Errorf("tags = %v, want %v", gotTags, tt.wantTags)
				}
			}
		})
	}
}
