package providers

import (
	"strings"
	"testing"
)

func TestReadSSE(t *testing.T) {
	stream := ": keep-alive\n" +
		"event: message_start\n" +
		"data: {\"a\":1}\n\n" +
		"data: line one\n" +
		"data: line two\r\n\r\n" +
		"data: " + strings.Repeat("x", 200_000) + "\n\n" +
		"data: [DONE]\n\n" +
		"data: after done\n\n"

	var got []sseEvent
	err := readSSE(strings.NewReader(stream), func(e sseEvent) error {
		got = append(got, e)
		return nil
	})
	if err != nil {
		t.Fatalf("readSSE: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d events, want 3", len(got))
	}
	if got[0].Event != "message_start" || string(got[0].Data) != `{"a":1}` {
		t.Errorf("event 0 = %q %q", got[0].Event, got[0].Data)
	}
	if got[1].Event != "" || string(got[1].Data) != "line one\nline two" {
		t.Errorf("event 1 = %q %q", got[1].Event, got[1].Data)
	}
	if len(got[2].Data) != 200_000 {
		t.Errorf("event 2 has %d bytes, want 200000", len(got[2].Data))
	}
}

func TestReadSSEWithoutTrailingBlankLine(t *testing.T) {
	var got []string
	err := readSSE(strings.NewReader("data: last"), func(e sseEvent) error {
		got = append(got, string(e.Data))
		return nil
	})
	if err != nil || len(got) != 1 || got[0] != "last" {
		t.Fatalf("got %v, %v", got, err)
	}
}
