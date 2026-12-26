package repository

import (
	"context"
	"testing"
	"time"
)

func TestAReplyCannotQuoteAnotherChat(t *testing.T) {
	alice, bob, carol := contactTestUser(t, "r"), contactTestUser(t, "r"), contactTestUser(t, "r")
	ctx := context.Background()
	repo := NewMessageRepository()

	private, err := repo.CreateMessage(ctx, alice, bob, "private", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := repo.CreateMessage(ctx, carol, alice, "quoting", private.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if reply.ReplyToMessageID != nil {
		t.Errorf("a reply kept a message of another chat: %s", *reply.ReplyToMessageID)
	}
	if _, err := repo.GetQuote(ctx, private.ID, carol, alice, ""); err == nil {
		t.Error("a message of another chat was quoted")
	}
	if _, err := repo.GetQuote(ctx, private.ID, bob, alice, ""); err != nil {
		t.Errorf("a message of the same chat: %v", err)
	}
	history, err := repo.GetChatHistory(ctx, carol, 1, alice, time.Now().Add(time.Minute), 10)
	if err != nil || len(history) != 1 || history[0].QuotedMessage != nil {
		t.Errorf("history: %+v %v", history, err)
	}
}
