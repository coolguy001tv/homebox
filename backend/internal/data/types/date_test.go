package types

import (
	"encoding/json"
	"testing"
)

func TestDateJSONRoundTripKeepsCalendarDate(t *testing.T) {
	var date Date
	if err := json.Unmarshal([]byte(`"2026-12-17"`), &date); err != nil {
		t.Fatalf("unmarshal date-only value: %v", err)
	}
	if got := date.String(); got != "2026-12-17" {
		t.Fatalf("date = %q, want 2026-12-17", got)
	}

	raw, err := json.Marshal(date)
	if err != nil {
		t.Fatalf("marshal date-only value: %v", err)
	}
	if string(raw) != `"2026-12-17"` {
		t.Fatalf("json = %s, want \"2026-12-17\"", raw)
	}
}

func TestDateZeroMarshalsAsEmptyString(t *testing.T) {
	var date Date
	raw, err := json.Marshal(date)
	if err != nil {
		t.Fatalf("marshal zero date: %v", err)
	}
	if string(raw) != `""` {
		t.Fatalf("json = %s, want \"\"", raw)
	}
}
