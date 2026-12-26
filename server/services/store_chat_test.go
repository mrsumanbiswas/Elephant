package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/commandlinecoding/elephant/server/config"
	"github.com/commandlinecoding/elephant/server/models"
)

// A chat event is saved as a message, and the silent flag with it. (This was
// once a column short, and no message was stored at all.)
func TestStoreChatSavesTheMessageAndItsSilentFlag(t *testing.T) {
	db := pushTestDB(t)
	alice, bob := newTestUser(t), newTestUser(t)

	for _, silent := range []bool{false, true} {
		id := ""
		err := db.QueryRow(context.Background(), `SELECT gen_random_uuid()::text`).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		msg := models.WSMessage{
			SenderID: alice, ReceiverID: bob, MessageID: id,
			Content: fmt.Sprintf("hello, silent=%v", silent), Silent: silent,
		}
		if err := storeChat(context.Background(), msg, 1); err != nil {
			t.Fatalf("storing a message (silent=%v): %v", silent, err)
		}

		var content string
		var gotSilent bool
		err = config.DB.QueryRow(context.Background(),
			`SELECT content, silent FROM messages WHERE id = $1::uuid`, id).Scan(&content, &gotSilent)
		if err != nil {
			t.Fatalf("the message was not stored (silent=%v): %v", silent, err)
		}
		if content != msg.Content || gotSilent != silent {
			t.Errorf("stored %q silent=%v, want %q silent=%v", content, gotSilent, msg.Content, silent)
		}
	}
}

func TestStoreChatWithoutAnIDMakesOne(t *testing.T) {
	db := pushTestDB(t)
	alice, bob := newTestUser(t), newTestUser(t)
	if err := storeChat(context.Background(), models.WSMessage{SenderID: alice, ReceiverID: bob, Content: "no id"}, 1); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(context.Background(),
		`SELECT count(*) FROM messages WHERE sender_id = $1::uuid AND content = 'no id'`, alice).Scan(&n); err != nil || n != 1 {
		t.Fatalf("stored %d messages (err %v), want 1", n, err)
	}
}

// A message that can't be saved is not delivered, and the sender is told.
func TestAnUnsavedMessageIsNotDelivered(t *testing.T) {
	pushTestDB(t)
	alice, bob := newTestUser(t), newTestUser(t)
	a, b := connect(t, alice), connect(t, bob)

	for name, frame := range map[string]map[string]interface{}{
		"a bad message ID":        {"type": "chat", "receiver_id": bob, "message_id": "nope", "content": "x"},
		"two destinations":        {"type": "chat", "receiver_id": bob, "group_id": NewSessionID(), "message_id": NewSessionID(), "content": "x"},
		"a group they are not in": {"type": "chat", "group_id": NewSessionID(), "message_id": NewSessionID(), "content": "x"},
	} {
		a.send(t, frame)
		if got := a.read(t, "error"); got["error_code"] != "send_failed" {
			t.Errorf("%s: %v", name, got)
		}
		if m, ok := b.got("chat", 200*time.Millisecond); ok {
			t.Errorf("%s was delivered: %v", name, m)
		}
	}

	// Sending a stored message again is fine.
	id := NewSessionID()
	msg := models.WSMessage{SenderID: alice, ReceiverID: bob, MessageID: id, Content: "once"}
	for range 2 {
		if err := storeChat(context.Background(), msg, 1); err != nil {
			t.Fatal(err)
		}
	}
	msg.SenderID, msg.ReceiverID = bob, alice
	if err := storeChat(context.Background(), msg, 1); err == nil {
		t.Error("someone else's message ID was accepted")
	}
}
