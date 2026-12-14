package chat

import (
	"testing"
	"time"
)

func TestNewText(t *testing.T) {
	before := time.Now().Unix()
	msg := NewText("alice", "hi")
	after := time.Now().Unix()

	if msg.Type != "text" || msg.Sender != "alice" || msg.Content != "hi" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if msg.Timestamp < before || msg.Timestamp > after {
		t.Fatalf("timestamp %d outside [%d, %d]", msg.Timestamp, before, after)
	}
}

func TestNewSystem(t *testing.T) {
	msg := NewSystem("peer alice joined the room")

	if msg.Type != "system" || msg.Sender != "system" || msg.Content != "peer alice joined the room" {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestParse(t *testing.T) {
	msg, err := Parse([]byte(`{"type":"text","content":"hi","sender":"bob","timestamp":1797269773}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.Type != "text" || msg.Content != "hi" || msg.Sender != "bob" || msg.Timestamp != 1797269773 {
		t.Fatalf("unexpected message: %+v", msg)
	}
}

func TestParseInvalidJSON(t *testing.T) {
	if _, err := Parse([]byte("not json")); err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestString(t *testing.T) {
	msg := ChatMessage{Type: "text", Content: "hi", Sender: "bob", Timestamp: 1797269773}
	want := "[" + time.Unix(1797269773, 0).Format("15:04:05") + "] bob: hi"

	if got := msg.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestDisplay(t *testing.T) {
	msg := ChatMessage{Type: "text", Content: "hi", Sender: "bob", Timestamp: 1797269773}
	want := "[" + time.Unix(1797269773, 0).Format("15:04:05") + "] bob (you): hi"

	if got := msg.Display(" (you)"); got != want {
		t.Fatalf("Display() = %q, want %q", got, want)
	}
}
