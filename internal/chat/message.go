package chat

import (
	"encoding/json"
	"fmt"
	"time"
)

// ChatMessage is the JSON payload exchanged between peers over a room topic.
type ChatMessage struct {
	Type      string `json:"type"`
	Content   string `json:"content"`
	Sender    string `json:"sender"`
	Timestamp int64  `json:"timestamp"`
}

// NewText builds a text message sent by sender.
func NewText(sender, content string) ChatMessage {
	return ChatMessage{
		Type:      "text",
		Content:   content,
		Sender:    sender,
		Timestamp: time.Now().Unix(),
	}
}

// NewSystem builds a room event message (join/leave).
func NewSystem(content string) ChatMessage {
	return ChatMessage{
		Type:      "system",
		Content:   content,
		Sender:    "system",
		Timestamp: time.Now().Unix(),
	}
}

// Parse decodes a message received from the topic.
func Parse(data []byte) (ChatMessage, error) {
	var msg ChatMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return ChatMessage{}, err
	}
	return msg, nil
}

// String renders the message for the console: "[15:04:05] sender: content".
func (m ChatMessage) String() string {
	return m.Display("")
}

// Display renders the message with senderSuffix appended to the sender name,
// e.g. " (you)" for the local user's own messages.
func (m ChatMessage) Display(senderSuffix string) string {
	return fmt.Sprintf("[%s] %s%s: %s",
		time.Unix(m.Timestamp, 0).Format("15:04:05"), m.Sender, senderSuffix, m.Content)
}
