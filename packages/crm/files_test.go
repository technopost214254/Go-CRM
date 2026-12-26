package crm

import (
	"bytes"
	"github.com/emersion/go-message/mail"
	"io"
	"testing"
)

func TestAttachmentMessage(t *testing.T) {
	var buf bytes.Buffer
	msg := Message{To: "buyer@example.invalid", EmailID: 1, Subject: "Estimate", Body: "Order", Files: []Attachment{{"estimate.txt", bytes.Repeat([]byte("ok"), 128)}}}
	if err := writeMessage(&buf, "agent@example.invalid", "example.invalid", msg); err != nil {
		t.Fatal(err)
	}
	reader, err := mail.CreateReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for _, want := range [][]byte{[]byte(msg.Body), msg.Files[0].Content} {
		p, err := reader.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(p.Body)
		if err != nil || !bytes.Equal(body, want) {
			t.Fatal("body mismatch", err)
		}
	}
}
